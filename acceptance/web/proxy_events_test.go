//go:build acceptance

package web

import (
	"context"
	"crypto/rand"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/chromedp/cdproto/network"
	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/chromedp"
)

func startProxyEventsFixture(t *testing.T) (service *runningService, pageURL, adminToken, leePassword string) {
	t.Helper()
	binary := buildStandaloneBinary(t)
	service, pageURL = startProxyService(t, binary)
	stopped := false
	t.Cleanup(func() {
		if !stopped {
			_ = service.stop()
		}
	})
	waitForHTTPService(t, service, pageURL)
	initial, err := os.ReadFile(filepath.Join(service.command.Dir, "state", "initial-admin-password"))
	if err != nil {
		t.Fatal(err)
	}
	initialPassword := strings.TrimSpace(string(initial))
	adminPassword := rand.Text()
	limited := proxyAPICall(t, t.Context(), pageURL, "POST", "login", "", "", map[string]string{"username": "admin", "password": initialPassword}, 200)["token"].(string)
	proxyAPICall(t, t.Context(), pageURL, "POST", "password", limited, "", map[string]string{"currentPassword": initialPassword, "newPassword": adminPassword}, 200)
	adminToken = proxyAPICall(t, t.Context(), pageURL, "POST", "login", "", "", map[string]string{"username": "admin", "password": adminPassword}, 200)["token"].(string)
	leePassword = rand.Text()
	proxyTestUser(t, t.Context(), pageURL, adminToken, "lee", leePassword)
	return service, pageURL, adminToken, leePassword
}

func (observer *browserObserver) requestCount(path string) int {
	observer.mu.Lock()
	defer observer.mu.Unlock()
	count := 0
	for _, raw := range observer.requests {
		if parsed, err := url.Parse(raw); err == nil && parsed.Path == path {
			count++
		}
	}
	return count
}

func TestBrowserProxyEventsLive(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("acceptance-web records native Linux browser lifecycle evidence")
	}
	_, pageURL, adminToken, leePassword := startProxyEventsFixture(t)

	alpha := proxyAPICall(t, t.Context(), pageURL, "POST", "environments", adminToken, rand.Text(), map[string]any{"name": "Alpha"}, 201)["environmentId"].(string)
	beta := proxyAPICall(t, t.Context(), pageURL, "POST", "environments", adminToken, rand.Text(), map[string]any{"name": "Beta"}, 201)["environmentId"].(string)
	proxyAPICall(t, t.Context(), pageURL, "PUT", "environments/"+alpha+"/members", adminToken, rand.Text(), map[string]string{"username": "lee", "role": "administrator"}, 200)
	proxyAPICall(t, t.Context(), pageURL, "PUT", "environments/"+beta+"/members", adminToken, rand.Text(), map[string]string{"username": "lee", "role": "viewer"}, 200)

	options := append([]chromedp.ExecAllocatorOption{}, chromedp.DefaultExecAllocatorOptions[:]...)
	allocator, stop := chromedp.NewExecAllocator(t.Context(), append(options, chromedp.ExecPath(chromeExecutable(t)))...)
	defer stop()
	browser, closeBrowser := chromedp.NewContext(allocator)
	defer closeBrowser()
	ctx, cancel := context.WithTimeout(browser, 3*browserReadyTimeout)
	defer cancel()
	run, ready := proxySteps(t, ctx)
	observer := newBrowserObserver()
	chromedp.ListenTarget(ctx, observer.observe)
	waitMember := func(username, role string) {
		t.Helper()
		run(chromedp.WaitVisible(`[data-member-username="`+username+`"][data-member-role="`+role+`"]`, chromedp.ByQuery))
	}

	run(network.Enable(), chromedp.Navigate(pageURL+"/environments/"+alpha+"/members"))
	ready("登录主控")
	run(chromedp.SendKeys("#username", "lee"), chromedp.SendKeys("#password", leePassword), chromedp.Click("form button[type=submit]", chromedp.ByQuery))
	waitMember("lee", "administrator")
	if err := observer.waitFor(pageURL, nil, []string{"/api/v1/me/events", "/api/v1/environments/" + alpha + "/events"}, browserReadyTimeout); err != nil {
		t.Fatal(err)
	}

	// A downgrade arrives through the subscriptions and removes member data,
	// pending confirmations and controls without a focus event, a refused write
	// or further member-list reads.
	run(chromedp.Click(`[data-member-username="lee"] [data-action="remove-member"]`, chromedp.ByQuery))
	run(chromedp.WaitVisible("#confirmMemberRemove", chromedp.ByQuery))
	memberReads := observer.requestCount("/api/v1/environments/" + alpha + "/members")
	proxyAPICall(t, t.Context(), pageURL, "PUT", "environments/"+alpha+"/members", adminToken, rand.Text(), map[string]string{"username": "lee", "role": "editor"}, 200)
	ready("仅环境管理员可查看和变更本环境成员。")
	var cleared bool
	run(chromedp.Evaluate(`!document.querySelector('[data-member-username], #confirmMemberRemove, #saveMember, a[href$="/members"]')`, &cleared))
	if !cleared {
		t.Fatal("downgraded administrator retained member data, confirmation or controls")
	}
	if after := observer.requestCount("/api/v1/environments/" + alpha + "/members"); after != memberReads {
		t.Fatalf("demoted editor kept reading environment members: %d -> %d", memberReads, after)
	}

	// Restoring the role brings the data back live.
	proxyAPICall(t, t.Context(), pageURL, "PUT", "environments/"+alpha+"/members", adminToken, rand.Text(), map[string]string{"username": "lee", "role": "administrator"}, 200)
	waitMember("lee", "administrator")

	// Hold a response produced under the administrator role, downgrade to
	// viewer, then release it: the stale reply must not backfill the page.
	run(chromedp.Evaluate(`{
 const original = window.fetch;
 window.releaseOldRead = undefined;
 window.fetch = async (...args) => {
   const response = await original(...args);
   if (String(args[0]) === '/api/v1/environments/`+alpha+`') {
     window.fetch = original;
     await new Promise(resolve => { window.releaseOldRead = resolve });
   }
   return response;
 };
 }`, nil))
	run(chromedp.Evaluate(`window.dispatchEvent(new Event('focus'))`, nil), chromedp.Poll("typeof window.releaseOldRead === 'function'", nil))
	proxyAPICall(t, t.Context(), pageURL, "PUT", "environments/"+alpha+"/members", adminToken, rand.Text(), map[string]string{"username": "lee", "role": "viewer"}, 200)
	ready("仅环境管理员可查看和变更本环境成员。")
	run(chromedp.Evaluate(`window.releaseOldRead()`, nil))
	time.Sleep(300 * time.Millisecond)
	var stale bool
	run(chromedp.Evaluate(`Boolean(document.querySelector('[data-member-username], #saveMember, a[href$="/members"]')) || !document.body.innerText.includes("仅环境管理员可查看和变更本环境成员。")`, &stale))
	if stale {
		t.Fatal("stale administrator response backfilled a demoted page")
	}

	// Another tab keeps its own environment and stays subscribed.
	other, closeTab := chromedp.NewContext(ctx)
	defer closeTab()
	if err := chromedp.Run(other, chromedp.Navigate(pageURL+"/environments/"+beta+"/hosts")); err != nil {
		t.Fatal(err)
	}
	for _, text := range []string{"Hosts", "Beta", "只读者"} {
		if _, err := waitForBrowserText(other, text); err != nil {
			t.Fatalf("other tab missing %s: %v", text, err)
		}
	}

	// Complete loss clears the alpha page and stops its subscription while
	// beta remains live and usable.
	proxyAPICall(t, t.Context(), pageURL, "DELETE", "environments/"+alpha+"/members", adminToken, rand.Text(), map[string]string{"username": "lee"}, 200)
	ready("环境不存在或无权访问。请选择获权环境。")
	run(chromedp.Evaluate(`document.body.innerText.includes("Alpha") || Boolean(document.querySelector('[data-member-username], a[href$="/members"]'))`, &stale))
	if stale {
		t.Fatal("lost environment data remained after access loss")
	}
	proxyAPICall(t, t.Context(), pageURL, "PUT", "environments/"+beta, adminToken, rand.Text(), map[string]string{"name": "Beta live", "description": ""}, 200)
	if _, err := waitForBrowserText(other, "Beta live"); err != nil {
		t.Fatalf("other environment did not update live: %v", err)
	}
	alphaRequests := observer.requestCount("/api/v1/environments/" + alpha + "/events")
	time.Sleep(400 * time.Millisecond)
	if after := observer.requestCount("/api/v1/environments/" + alpha + "/events"); after != alphaRequests {
		t.Fatalf("lost environment subscription reconnected: %d -> %d", alphaRequests, after)
	}
	run(chromedp.Click(`a[href="/environments"]`, chromedp.ByQuery))
	ready("环境管理")
	ready("Beta live")
	var hidden bool
	run(chromedp.Evaluate(`!document.body.innerText.includes("Alpha")`, &hidden))
	if !hidden {
		t.Fatal("lost environment appeared in the directory")
	}
	t.Log("verified live global and environment subscriptions, immediate downgrade, stale response isolation, complete access loss and other environment continuity")
}

const fakeEventSourceScript = `(() => {
  window.__sources = [];
  window.EventSource = class {
    constructor(url) {
      this.url = String(url);
      this.readyState = 0;
      this.listeners = {};
      this.onopen = null;
      this.onerror = null;
      this.onmessage = null;
      this.closed = false;
      window.__sources.push(this);
    }
    addEventListener(type, listener) { this.listeners[type] = listener; }
    close() { this.closed = true; this.readyState = 2; }
  };
  window.__emit = (part, type, payload) => {
    for (const source of window.__sources) {
      if (source.closed || !source.url.includes(part)) continue;
      source.readyState = 1;
      const event = { data: JSON.stringify(payload) };
      if (type === 'message') source.onmessage?.(event);
      else source.listeners[type]?.(event);
    }
  };
  window.__open = (part) => {
    for (const source of window.__sources) {
      if (source.closed || !source.url.includes(part)) continue;
      source.readyState = 1;
      source.onopen?.();
    }
  };
  window.__fail = (part, state) => {
    for (const source of window.__sources) {
      if (source.closed || !source.url.includes(part)) continue;
      source.readyState = state;
      source.onerror?.();
    }
  };
})()`

func TestBrowserProxyEventsSimulated(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("acceptance-web records native Linux browser lifecycle evidence")
	}
	_, pageURL, adminToken, leePassword := startProxyEventsFixture(t)
	alpha := proxyAPICall(t, t.Context(), pageURL, "POST", "environments", adminToken, rand.Text(), map[string]any{"name": "HiddenAlpha"}, 201)["environmentId"].(string)
	beta := proxyAPICall(t, t.Context(), pageURL, "POST", "environments", adminToken, rand.Text(), map[string]any{"name": "Beta"}, 201)["environmentId"].(string)
	proxyAPICall(t, t.Context(), pageURL, "PUT", "environments/"+beta+"/members", adminToken, rand.Text(), map[string]string{"username": "lee", "role": "administrator"}, 200)

	options := append([]chromedp.ExecAllocatorOption{}, chromedp.DefaultExecAllocatorOptions[:]...)
	allocator, stop := chromedp.NewExecAllocator(t.Context(), append(options, chromedp.ExecPath(chromeExecutable(t)))...)
	defer stop()
	browser, closeBrowser := chromedp.NewContext(allocator)
	defer closeBrowser()
	ctx, cancel := context.WithTimeout(browser, 4*browserReadyTimeout)
	defer cancel()
	run, ready := proxySteps(t, ctx)
	observer := newBrowserObserver()
	chromedp.ListenTarget(ctx, observer.observe)
	var mu sync.Mutex
	var posts []string
	chromedp.ListenTarget(ctx, func(event any) {
		if request, ok := event.(*network.EventRequestWillBeSent); ok && request.Request != nil && request.Request.Method == "POST" {
			mu.Lock()
			posts = append(posts, request.Request.URL)
			mu.Unlock()
		}
	})
	if err := chromedp.Run(ctx, chromedp.ActionFunc(func(ctx context.Context) error {
		_, err := page.AddScriptToEvaluateOnNewDocument(fakeEventSourceScript).Do(ctx)
		return err
	})); err != nil {
		t.Fatal(err)
	}
	run(network.Enable(), chromedp.Navigate(pageURL+"/environments/"+beta+"/members"))
	ready("登录主控")
	run(chromedp.SendKeys("#username", "lee"), chromedp.SendKeys("#password", leePassword), chromedp.Click("form button[type=submit]", chromedp.ByQuery))
	run(chromedp.WaitVisible(`[data-member-username="lee"][data-member-role="administrator"]`, chromedp.ByQuery), chromedp.Poll("window.__sources.length === 2", nil))

	// Duplicate notifications with the same event ID cause one requery and no
	// submission of any kind.
	envPath := "/api/v1/environments/" + beta
	before := observer.requestCount(envPath)
	mu.Lock()
	posts = nil
	mu.Unlock()
	run(chromedp.Evaluate(`(() => {
 const payload = { eventId: 'dup-1', type: 'environment', environmentId: `+jsonString(beta)+` };
 window.__emit('/me/events', 'environment', payload);
 window.__emit('/me/events', 'environment', payload);
 })()`, nil))
	time.Sleep(500 * time.Millisecond)
	if after := observer.requestCount(envPath); after != before+1 {
		t.Fatalf("duplicate notification triggered %d environment reads", after-before)
	}
	mu.Lock()
	if len(posts) != 0 {
		t.Fatalf("notifications submitted writes: %v", posts)
	}
	mu.Unlock()

	// A lost notification leaves stale state until focus requeries.
	proxyAPICall(t, t.Context(), pageURL, "PUT", "environments/"+beta+"/members", adminToken, rand.Text(), map[string]string{"username": "lee", "role": "editor"}, 200)
	time.Sleep(200 * time.Millisecond)
	var stale bool
	run(chromedp.Evaluate(`Boolean(document.querySelector('[data-member-username="lee"][data-member-role="administrator"]'))`, &stale))
	if !stale {
		t.Fatal("simulated lost notification should not have updated the page")
	}
	run(chromedp.Evaluate(`window.dispatchEvent(new Event('focus'))`, nil))
	ready("仅环境管理员可查看和变更本环境成员。")

	// A delayed notification requeries the current server state rather than
	// applying old content.
	proxyAPICall(t, t.Context(), pageURL, "PUT", "environments/"+beta+"/members", adminToken, rand.Text(), map[string]string{"username": "lee", "role": "administrator"}, 200)
	time.Sleep(200 * time.Millisecond)
	run(chromedp.Evaluate(`window.__emit('/me/events', 'environment', { eventId: 'delayed-1', type: 'environment', environmentId: `+jsonString(beta)+` })`, nil))
	run(chromedp.WaitVisible(`[data-member-username="lee"][data-member-role="administrator"]`, chromedp.ByQuery))

	// Verify a disconnect pauses interaction; a change made while
	// disconnected is picked up after recovery.
	run(chromedp.Evaluate(`window.__fail('/me/events', 0)`, nil))
	ready("无法核实环境权限，已暂停编辑。请检查连接。")
	var paused bool
	run(chromedp.Evaluate(`document.querySelector('#saveMember')?.disabled === true && document.querySelector('#memberUsername')?.readOnly === true`, &paused))
	if !paused {
		t.Fatal("disconnect did not pause member editing")
	}
	proxyAPICall(t, t.Context(), pageURL, "PUT", "environments/"+beta+"/members", adminToken, rand.Text(), map[string]string{"username": "lee", "role": "editor"}, 200)
	time.Sleep(200 * time.Millisecond)
	run(chromedp.Evaluate(`window.dispatchEvent(new Event('online'))`, nil))
	ready("仅环境管理员可查看和变更本环境成员。")
	run(chromedp.Evaluate(`!document.body.innerText.includes("无法核实环境权限")`, &paused))
	if !paused {
		t.Fatal("recovery left the page paused")
	}

	// A reconnected stream also requeries permissions and state.
	proxyAPICall(t, t.Context(), pageURL, "PUT", "environments/"+beta, adminToken, rand.Text(), map[string]string{"name": "Beta reconnected", "description": ""}, 200)
	time.Sleep(200 * time.Millisecond)
	run(chromedp.Evaluate(`window.__open('/me/events')`, nil))
	ready("Beta reconnected")

	// Complete access loss closes the environment subscription; a late event
	// on that closed source is ignored and an invisible environment never
	// appears in the page.
	proxyAPICall(t, t.Context(), pageURL, "DELETE", "environments/"+beta+"/members", adminToken, rand.Text(), map[string]string{"username": "lee"}, 200)
	run(chromedp.Evaluate(`window.__emit('/me/events', 'environment', { eventId: 'revoked', type: 'environment' })`, nil))
	ready("环境不存在或无权访问。请选择获权环境。")
	run(chromedp.Poll(`window.__sources.some(s => s.closed && s.url.includes('/environments/`+beta+`/events')) && window.__sources.some(s => !s.closed && s.url.includes('/me/events'))`, nil))
	lateBefore := observer.requestCount(envPath)
	run(chromedp.Evaluate(`(() => {
 const closed = window.__sources.find(s => s.closed && s.url.includes('/environments/`+beta+`/events'));
 closed.listeners.environment?.({ data: JSON.stringify({ eventId: 'late-1', type: 'environment', environmentId: `+jsonString(beta)+` }) });
 })()`, nil))
	time.Sleep(300 * time.Millisecond)
	if after := observer.requestCount(envPath); after != lateBefore {
		t.Fatalf("late notification after close triggered a request: %d -> %d", lateBefore, after)
	}
	run(chromedp.Evaluate(`window.__emit('/me/events', 'environment', { eventId: 'late-hidden', type: 'environment', environmentId: `+jsonString(alpha)+` })`, nil))
	time.Sleep(300 * time.Millisecond)
	var leaked bool
	run(chromedp.Evaluate(`document.body.innerText.includes("HiddenAlpha")`, &leaked))
	if leaked {
		t.Fatal("late notification disclosed an invisible environment")
	}
	t.Log("verified duplicate notification dedupe without submissions, lost notification focus requery, disconnect pause and recovery, reconnect requery, subscription stop and late notification isolation")
}
