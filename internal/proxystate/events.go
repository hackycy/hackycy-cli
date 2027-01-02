package proxystate

import (
	"context"
	"crypto/rand"
	"database/sql"
	"errors"
	"slices"
	"sync"
	"time"
)

// Notifications carry only event type, event ID and stable identifiers the
// subscriber is allowed to see. Never include usernames, environment names,
// session values or request content; clients requery authoritative state.
const (
	EventSession     = "session"
	EventEnvironment = "environment"
	EventMembers     = "members"
)

type Event struct {
	EventID       string `json:"eventId"`
	Type          string `json:"type"`
	EnvironmentID string `json:"environmentId,omitempty"`
	RelatedID     string `json:"relatedId,omitempty"`
}

func newEvent(kind, environmentID, relatedID string) Event {
	return Event{EventID: rand.Text(), Type: kind, EnvironmentID: environmentID, RelatedID: relatedID}
}

type announcement struct {
	event         Event
	users         []string
	environmentID string
	audience      []string
}

type eventHub struct {
	mu     sync.Mutex
	subs   map[*Subscription]struct{}
	closed bool
}

func newEventHub() *eventHub { return &eventHub{subs: map[*Subscription]struct{}{}} }

func (hub *eventHub) add(sub *Subscription) bool {
	hub.mu.Lock()
	defer hub.mu.Unlock()
	if hub.closed {
		return false
	}
	hub.subs[sub] = struct{}{}
	return true
}

func (hub *eventHub) remove(sub *Subscription) {
	hub.mu.Lock()
	delete(hub.subs, sub)
	hub.mu.Unlock()
}

func (hub *eventHub) list() []*Subscription {
	hub.mu.Lock()
	defer hub.mu.Unlock()
	subs := make([]*Subscription, 0, len(hub.subs))
	for sub := range hub.subs {
		subs = append(subs, sub)
	}
	return subs
}

func (hub *eventHub) close() {
	hub.mu.Lock()
	subs := make([]*Subscription, 0, len(hub.subs))
	for sub := range hub.subs {
		subs = append(subs, sub)
	}
	hub.subs = map[*Subscription]struct{}{}
	hub.closed = true
	hub.mu.Unlock()
	for _, sub := range subs {
		sub.end(nil)
	}
}

// Subscription is one authenticated SSE stream. It never writes to the
// session activity column: subscribing and reconnecting do not renew limits.
type Subscription struct {
	state         *State
	req           Request
	userID        string
	environmentID string
	mu            sync.Mutex
	queue         []Event
	ended         bool
	wake          chan struct{}
	expiresAt     time.Time
}

// Subscribe authorizes the stream against the current session and, for an
// environment stream, the current visible role. Denials are audited like any
// other protected request; successful browsing is not recorded per request.
func (s *State) Subscribe(req Request, environmentID, action string) (*Subscription, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return nil, errDatabase
	}
	defer tx.Rollback()
	var user Session
	if environmentID == "" {
		user, err = s.authorize(tx, req, action)
	} else {
		user, _, err = s.authorizeEnvironment(tx, req, action, environmentID, RoleViewer)
	}
	if err != nil {
		return nil, err
	}
	sub := &Subscription{state: s, req: req, userID: user.UserID, environmentID: environmentID, wake: make(chan struct{}, 1), expiresAt: user.ExpiresAt}
	if !s.hub.add(sub) {
		return nil, errDatabase
	}
	return sub, nil
}

// Next waits for the next notification. It returns false after the
// subscription ends or the request context is cancelled.
func (sub *Subscription) Next(ctx context.Context) (Event, bool) {
	for {
		sub.mu.Lock()
		if len(sub.queue) > 0 {
			event := sub.queue[0]
			sub.queue[0] = Event{}
			sub.queue = sub.queue[1:]
			sub.mu.Unlock()
			return event, true
		}
		if sub.ended {
			sub.mu.Unlock()
			return Event{}, false
		}
		expires := sub.expiresAt
		sub.mu.Unlock()

		var timer *time.Timer
		var expired <-chan time.Time
		if !expires.IsZero() {
			wait := expires.Sub(sub.state.now())
			if wait < 0 {
				wait = 0
			}
			timer = time.NewTimer(wait)
			expired = timer.C
		}
		select {
		case <-sub.wake:
			if timer != nil {
				timer.Stop()
			}
		case <-expired:
			sub.revalidate()
		case <-ctx.Done():
			if timer != nil {
				timer.Stop()
			}
			return Event{}, false
		}
	}
}

// Close unsubscribes the stream. It is safe to call more than once.
func (sub *Subscription) Close() {
	sub.end(nil)
}

func (sub *Subscription) enqueue(event Event) {
	sub.mu.Lock()
	if sub.ended {
		sub.mu.Unlock()
		return
	}
	sub.queue = append(sub.queue, event)
	sub.mu.Unlock()
	sub.signal()
}

func (sub *Subscription) end(terminal *Event) {
	sub.mu.Lock()
	if sub.ended {
		sub.mu.Unlock()
		return
	}
	sub.queue = nil
	if terminal != nil {
		sub.queue = append(sub.queue, *terminal)
	}
	sub.ended = true
	sub.mu.Unlock()
	sub.state.hub.remove(sub)
	sub.signal()
}

func (sub *Subscription) signal() {
	select {
	case sub.wake <- struct{}{}:
	default:
	}
}

// revalidate silently rechecks the session and, for environment streams,
// current visibility. Expired or revoked sessions and lost access end the
// stream without writing a new audit refusal for each connection.
func (sub *Subscription) revalidate() {
	tx, err := sub.state.db.Begin()
	if err != nil {
		sub.mu.Lock()
		sub.expiresAt = sub.state.now().Add(time.Second)
		sub.mu.Unlock()
		return
	}
	defer tx.Rollback()
	user, err := sub.state.lookup(tx, sub.req)
	if err == nil && user.ChangeRequired {
		err = ErrChangeRequired
	}
	if err != nil {
		if !errors.Is(err, ErrUnauthorized) && !errors.Is(err, ErrChangeRequired) {
			sub.mu.Lock()
			sub.expiresAt = sub.state.now().Add(time.Second)
			sub.mu.Unlock()
			return
		}
		if sub.environmentID == "" {
			terminal := newEvent(EventSession, "", "")
			sub.end(&terminal)
		} else {
			sub.end(nil)
		}
		return
	}
	if sub.environmentID != "" && !sub.state.seesEnvironment(tx, user, sub.environmentID) {
		sub.end(nil)
		return
	}
	sub.mu.Lock()
	sub.expiresAt = user.ExpiresAt
	sub.mu.Unlock()
}

func (s *State) seesEnvironment(tx *sql.Tx, user Session, environmentID string) bool {
	var visible bool
	err := tx.QueryRow(`SELECT EXISTS(SELECT 1 FROM environments e
 LEFT JOIN environment_roles r ON r.environment_id=e.id AND r.user_id=?2
 WHERE e.id=?3 AND (?1 OR r.role IN ('viewer','editor','administrator')))`, user.Administrator, user.UserID, environmentID).Scan(&visible)
	return err == nil && visible
}

// announce revalidates every subscription and then delivers each event to
// the addressed global users and environment subscribers.
func (s *State) announce(items ...announcement) {
	s.revalidateSubscriptions()
	if len(items) == 0 {
		return
	}
	for _, sub := range s.hub.list() {
		for _, item := range items {
			if sub.environmentID == "" {
				if slices.Contains(item.users, sub.userID) {
					sub.enqueue(item.event)
				}
			} else if item.environmentID != "" && sub.environmentID == item.environmentID && slices.Contains(item.audience, sub.userID) {
				sub.enqueue(item.event)
			}
		}
	}
}

// revalidateSubscriptions ends streams whose sessions were revoked or expired
// without sending a new change notification.
func (s *State) revalidateSubscriptions() {
	for _, sub := range s.hub.list() {
		sub.revalidate()
	}
}

// visibleTo reports whether the user may currently see the environment. It is
// used to omit identifiers the target may no longer be allowed to receive.
func (s *State) visibleTo(userID, environmentID string) bool {
	var visible bool
	err := s.db.QueryRow(`SELECT EXISTS(SELECT 1 FROM users u
 LEFT JOIN environment_roles r ON r.environment_id=?2 AND r.user_id=u.id
 WHERE u.id=?1 AND (u.administrator=1 OR r.role IN ('viewer','editor','administrator')))`, userID, environmentID).Scan(&visible)
	return err == nil && visible
}

// environmentAudience lists enabled users who can currently see the
// environment: control plane administrators and explicit members.
func (s *State) environmentAudience(environmentID string) []string {
	rows, err := s.db.Query(`SELECT u.id FROM users u WHERE u.enabled=1 AND (u.administrator=1
 OR EXISTS(SELECT 1 FROM environment_roles r WHERE r.environment_id=? AND r.user_id=u.id))`, environmentID)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var users []string
	for rows.Next() {
		var id string
		if rows.Scan(&id) == nil {
			users = append(users, id)
		}
	}
	return users
}

// environmentAdministrators lists enabled control-plane administrators and
// explicit environment administrators; member events are limited to them.
func (s *State) environmentAdministrators(environmentID string) []string {
	rows, err := s.db.Query(`SELECT u.id FROM users u WHERE u.enabled=1 AND (u.administrator=1
 OR EXISTS(SELECT 1 FROM environment_roles r WHERE r.environment_id=? AND r.user_id=u.id AND r.role='administrator'))`, environmentID)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var users []string
	for rows.Next() {
		var id string
		if rows.Scan(&id) == nil {
			users = append(users, id)
		}
	}
	return users
}

// environmentEffects reads the environment audit rows written with the user
// change so subscribers learn which environments were affected.
func (s *State) environmentEffects(requestID string) []string {
	rows, err := s.db.Query(`SELECT DISTINCT environment_id FROM environment_audit WHERE related=?
 AND action IN ('access_disabled','access_enabled','authorization_revoked','administrator_granted','administrator_revoked')`, requestID)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var environments []string
	for rows.Next() {
		var id string
		if rows.Scan(&id) == nil {
			environments = append(environments, id)
		}
	}
	return environments
}
