//go:build acceptance

package acceptance

import (
	"crypto/rand"
	"testing"

	"github.com/ncruces/go-sqlite3"
)

func TestProxyEnvironmentRestart(t *testing.T) {
	s := startUserServer(t)
	const path = "environments"
	key := rand.Text()
	body := map[string]string{"name": "North", "description": "Offline team"}
	first := s.call(path, s.admin, key, body, 201)
	s.interrupt(key)
	s.start()
	replay := s.call(path, s.admin, key, body, 201)
	if !replay.Replayed || replay.RequestID != first.RequestID || first.EnvironmentID == "" || replay.EnvironmentID != first.EnvironmentID {
		t.Fatal("lost creation on restart")
	}
	got := s.call(path, s.admin, "", nil, 200)
	if len(got.Environments) != 1 || got.Environments[0].EnvironmentID != first.EnvironmentID || got.Environments[0].Name != "North" || got.Environments[0].Description != "Offline team" || got.Environments[0].Bound {
		t.Fatal("unexpected activation or replacement after restart")
	}
	denied := s.call(path, s.admin, rand.Text(), map[string]string{"name": " north "}, 409)
	s.interrupt(key)
	db := openServer(t, s.database)
	defer db.Close()
	query := func(statement string) string { return scalar(t, db, statement) }
	local := query("SELECT id FROM environment_audit WHERE action='create_environment' AND environment_id=" + sqlite3.Quote(first.EnvironmentID) + " AND related=" + sqlite3.Quote(first.RequestID))
	if local == "" || query("SELECT reason FROM global_audit WHERE id="+sqlite3.Quote(denied.RequestID)) != "environment_name_taken" ||
		query("SELECT count(*) FROM global_audit WHERE action='replay_environment_request' AND related="+sqlite3.Quote(first.RequestID)) != "1" {
		t.Fatal("missing creation, refusal or replay evidence")
	}
	t.Logf("environment=%s creation=%s effect=%s refusal=%s", first.EnvironmentID, first.RequestID, local, denied.RequestID)
}
