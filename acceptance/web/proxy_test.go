//go:build acceptance

package web

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/chromedp/cdproto/emulation"
	"github.com/chromedp/cdproto/network"
	"github.com/chromedp/chromedp"
	"github.com/chromedp/chromedp/kb"
	"github.com/ncruces/go-sqlite3"
)

func startProxyService(t *testing.T, binary string) (*runningService, string) {
	t.Helper()
	root := t.TempDir()
	port := reserveTCPPort(t)
	service := startService(t, binary, root, environmentWith(map[string]string{
		"HOME": root, "PATH": root,
	}), "proxy", "server", "--port", strconv.Itoa(port), "--state-dir", "state", "--instance-dir", "instances")
	return service, localURL(port)
}

func proxySteps(t *testing.T, ctx context.Context) (func(...chromedp.Action), func(string)) {
	run := func(actions ...chromedp.Action) {
		t.Helper()
		if err := chromedp.Run(ctx, actions...); err != nil {
			t.Fatal(err)
		}
	}
	ready := func(text string) {
		t.Helper()
		if _, err := waitForBrowserText(ctx, text); err != nil {
			t.Fatalf("expected %s: %v", text, err)
		}
	}
	return run, ready
}

func assertProxyConsole(t *testing.T, pageURL, root string) {
	options := append([]chromedp.ExecAllocatorOption{}, chromedp.DefaultExecAllocatorOptions[:]...)
	allocator, stop := chromedp.NewExecAllocator(t.Context(), append(options, chromedp.ExecPath(chromeExecutable(t)))...)
	defer stop()
	browser, closeBrowser := chromedp.NewContext(allocator)
	defer closeBrowser()
	ctx, cancel := context.WithTimeout(browser, 3*browserReadyTimeout)
	defer cancel()

	deepLink := pageURL + "/environments/env_A/hosts/h-42"
	initial, err := os.ReadFile(filepath.Join(root, "state", "initial-admin-password"))
	if err != nil {
		t.Fatal(err)
	}
	password := strings.TrimSpace(string(initial))
	next := rand.Text()
	run, ready := proxySteps(t, ctx)
	login := func(value string) {
		t.Helper()
		ready("登录主控")
		run(chromedp.SendKeys("#username", "admin"), chromedp.SendKeys("#password", value), chromedp.Click("form button[type=submit]", chromedp.ByQuery))
	}
	observer := newBrowserObserver()
	chromedp.ListenTarget(ctx, observer.observe)
	run(network.Enable(), chromedp.EmulateViewport(390, 760), chromedp.Navigate(deepLink))
	checkWidth := func() {
		t.Helper()
		var fits bool
		run(chromedp.Evaluate(`window.innerWidth===390 && document.documentElement.scrollWidth <= window.innerWidth`, &fits))
		if !fits {
			t.Fatal("proxy console overflows narrow viewport")
		}
	}
	ready("登录主控")
	checkWidth()
	login(password)
	ready("首次登录")
	checkWidth()
	run(chromedp.Reload())
	ready("首次登录")
	run(chromedp.SendKeys("#currentPassword", password), chromedp.SendKeys("#newPassword", next),
		chromedp.SendKeys("#confirmPassword", next), chromedp.Click("form button[type=submit]", chromedp.ByQuery))
	ready("请使用新密码登录")
	login(next)
	ready("总控管理员")
	ready("环境不存在或无权访问")
	checkWidth()
	run(chromedp.Reload())
	ready("总控管理员")
	// Wait for a new identity query to finish after the focus event. Count
	// requests, so even a delayed response cannot hide a background renewal.
	count := func(path string) int {
		observer.mu.Lock()
		defer observer.mu.Unlock()
		total := 0
		for _, url := range observer.requests {
			if url == pageURL+"/api/v1/"+path {
				total++
			}
		}
		return total
	}
	var before, after string
	run(chromedp.Text("dl", &before, chromedp.ByQuery))
	focus := newBrowserObserver()
	chromedp.ListenTarget(ctx, focus.observe)
	run(chromedp.Evaluate(`window.dispatchEvent(new KeyboardEvent("keydown")); window.dispatchEvent(new Event("focus"))`, nil))
	if err := focus.waitFor(pageURL, nil, []string{"/api/v1/session", "/api/v1/me"}, browserReadyTimeout); err != nil {
		t.Fatal(err)
	}
	run(chromedp.Text("dl", &after, chromedp.ByQuery))
	if count("activity") != 0 || before != after {
		t.Fatal("background activity renewed the session")
	}
	run(chromedp.Click("h1", chromedp.ByQuery))
	if err := observer.waitFor(pageURL, nil, []string{"/api/v1/activity"}, browserReadyTimeout); err != nil {
		t.Fatal(err)
	}
	if count("activity") != 1 {
		t.Fatal("expected one report after trusted input")
	}
	var current string
	run(chromedp.Location(&current), chromedp.Click("#logout"))
	if current != deepLink {
		t.Fatalf("lost deep link: %s", current)
	}
	ready("已退出当前会话")
	login(next)
	ready("总控管理员")
	run(chromedp.Click("#logoutAll"))
	ready("已退出全部会话")
	login(next)
	ready("总控管理员")
	run(chromedp.Click(`a[href="/users"]`, chromedp.ByQuery))
	ready("新建用户")
	name := strings.Repeat("L", 64)
	run(chromedp.WaitEnabled("#newUsername"), chromedp.SendKeys("#newUsername", name+"X"), chromedp.Click("#createUser"))
	ready("用户名限")
	var focused bool
	run(chromedp.Evaluate(`document.activeElement.id==='newUsername' && document.activeElement.value.length===65`, &focused))
	if !focused {
		t.Fatal("invalid name lost input or focus")
	}
	run(chromedp.SendKeys("#newUsername", kb.End+kb.Backspace), chromedp.Click("#createUser"))
	ready("仅显示一次")
	checkWidth()
	var temporary, createID string
	run(chromedp.Text("#temporaryPassword", &temporary), chromedp.Text("#requestId", &createID))
	if len(temporary) < 20 {
		t.Fatal("missing browser credential")
	}
	// Use an independent script session to verify the account shown by Chrome.
	script := func(path, token string, body map[string]string, want int) string {
		t.Helper()
		method := "POST"
		if body == nil {
			method = "GET"
		}
		data, _ := json.Marshal(body)
		req, err := http.NewRequestWithContext(ctx, method, pageURL+"/api/v1/"+path, bytes.NewReader(data))
		if err != nil {
			t.Fatal(err)
		}
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		req.Header.Set("Content-Type", "application/json")
		if strings.HasPrefix(path, "users/") {
			req.Header.Set("Idempotency-Key", rand.Text())
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		var result struct {
			Token string
			Users []struct {
				Username, UserID string
				Administrator    bool
			}
		}
		if json.NewDecoder(resp.Body).Decode(&result) != nil || resp.StatusCode != want {
			t.Fatalf("unexpected script %s status %d", path, resp.StatusCode)
		}
		if path == "users" {
			for _, u := range result.Users {
				if u.Username == name && !u.Administrator {
					return u.UserID
				}
			}
			t.Fatal("missing ordinary user")
		}
		return result.Token
	}
	token := script("login", "", map[string]string{"username": "admin", "password": next}, 200)
	id := script("users", token, nil, 200)
	limited := script("login", "", map[string]string{"username": name, "password": temporary}, 200)
	leePassword := rand.Text()
	script("password", limited, map[string]string{"currentPassword": temporary, "newPassword": leePassword}, 200)
	run(chromedp.Reload())
	ready(id)
	checkWidth()
	run(chromedp.EmulateViewport(1366, 900), emulation.SetEmulatedMedia().WithFeatures([]*emulation.MediaFeature{{Name: "prefers-color-scheme", Value: "dark"}}))
	var desktop bool
	run(chromedp.Evaluate(`matchMedia('(prefers-color-scheme: dark)').matches && window.innerWidth===1366 && document.documentElement.scrollWidth<=1366`, &desktop))
	if !desktop {
		t.Fatal("dark desktop directory layout")
	}
	run(chromedp.EmulateViewport(390, 760), emulation.SetEmulatedMedia().WithFeatures([]*emulation.MediaFeature{{Name: "prefers-color-scheme", Value: "light"}}))
	var shown bool
	run(chromedp.Evaluate(`Boolean(document.querySelector('#temporaryPassword'))`, &shown))
	if shown {
		t.Fatal("reload displayed a temporary password")
	}
	manage := func(action, notice string) {
		t.Helper()
		button := `[data-user-id="` + id + `"] [data-action="` + action + `"]`
		run(chromedp.WaitEnabled(button, chromedp.ByQuery), chromedp.Click(button, chromedp.ByQuery), chromedp.Click("#confirmAction"))
		ready(notice)
	}
	manage("grant-administrator", "已授予总控权限")
	manage("revoke-administrator", "已撤销总控权限")
	manage("grant-administrator", "已授予总控权限")
	run(chromedp.Navigate(pageURL))
	hidden := assertEnvironments(t, ctx, pageURL, token, root)
	run(chromedp.Navigate(pageURL))
	ready("North-new")
	checkWidth()
	run(chromedp.Click("#logout"))
	loginLee := func() {
		ready("登录主控")
		run(chromedp.SendKeys("#username", name), chromedp.SendKeys("#password", leePassword), chromedp.Click("form button[type=submit]", chromedp.ByQuery))
	}
	loginLee()
	ready("总控管理员")
	run(chromedp.Navigate(pageURL + "/users"))
	ready(id)
	script("users/"+id+"/revoke-administrator", token, map[string]string{}, 200)
	run(chromedp.Evaluate(`window.dispatchEvent(new Event("focus"))`, nil))
	ready("登录主控")
	loginLee()
	ready("此页面仅对总控管理员开放")
	run(chromedp.Evaluate(`Boolean(document.querySelector('#createUser, [data-user-id], #temporaryPassword'))`, &shown))
	if shown {
		t.Fatal("directory still available after loss of access")
	}
	ordinary := script("login", "", map[string]string{"username": name, "password": leePassword}, 200)
	script("environments/"+hidden, ordinary, nil, 404)
	run(chromedp.Navigate(pageURL + "/environments/" + hidden + "/hosts"))
	ready("环境不存在或无权访问")
	run(chromedp.Evaluate(`Boolean(document.querySelector('a[href="/users"],a[href="/audit"],#editEnvironment'))||document.body.innerText.includes("North-new")`, &shown))
	if shown {
		t.Fatal("hidden workspace leaked to ordinary user")
	}
	run(chromedp.Click(`a[href="/environments"]`, chromedp.ByQuery))
	ready("暂无获权环境")
	run(chromedp.Navigate(pageURL + "/users"))
	ready("此页面仅对总控管理员开放")
	run(chromedp.Click("#logout"))
	login(next)
	ready(id)
	// Trusted input can refresh the directory before confirmation. Only
	// interrupt the list read following a successful reset.
	run(chromedp.Evaluate(`{
 const original = window.fetch;
 let reset = false;
 window.fetch = async (...args) => {
   if (reset && args[0] === '/api/v1/users') {
     window.fetch = original;
     throw new TypeError('lost post-reset refresh');
   }
   const response = await original(...args);
   if (String(args[0]).endsWith('/reset-password') && response.ok)
     reset = true;
   return response;
 };
 }`, nil))
	manage("reset-password", "仅显示一次")
	ready("无法核实账号列表")
	var reset string
	run(chromedp.Text("#temporaryPassword", &reset))
	if reset == temporary {
		t.Fatal("password unchanged")
	}
	another := script("login", "", map[string]string{"username": name, "password": reset}, 200)
	run(chromedp.Click("#dismissReceipt"))
	ready(id)
	manage("force-logout", "已强制下线")
	script("me", another, nil, 401)
	manage("disable", "已禁用账号")
	script("login", "", map[string]string{"username": name, "password": reset}, 401)
	manage("enable", "已启用账号")
	manage("delete", "已删除账号")
	run(chromedp.Click(`[data-action="revoke-administrator"]`, chromedp.ByQuery), chromedp.Click("#confirmAction"))
	ready("至少保留一位")
	checkWidth()
	run(chromedp.Navigate(pageURL))
	ready("总控管理员")
	t.Log("verified administrator console and script, long name, validation focus, 390px light and 1366px dark, grants, focus after demotion, reset during failed list refresh, force logout, disable, enable, deletion and last-admin refusal")
	db, err := sqlite3.Open(filepath.Join(root, "state", "control", "server.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	receipt, _, err := db.Prepare(`SELECT c.generation,d.id FROM user_audit c JOIN user_audit d ON d.related=c.id
 WHERE c.action='create_user' AND c.source='browser' AND c.outcome='committed'
 AND d.action='presentation' AND d.outcome='written' AND c.id=? AND c.subject=?`)
	if err != nil {
		t.Fatal(err)
	}
	defer receipt.Close()
	if receipt.BindText(1, createID) != nil || receipt.BindText(2, id) != nil || !receipt.Step() {
		t.Fatal("browser request, script identity and presentation audit do not match")
	}
	t.Logf("generation=%s browserRequest=%s scriptUser=%s deliveryAudit=%s", receipt.ColumnText(0), createID, id, receipt.ColumnText(1))
	if receipt.Step() || receipt.Err() != nil {
		t.Fatal("expected one credential presentation")
	}
	if err = db.Exec(`CREATE TRIGGER pause_logout BEFORE INSERT ON global_audit
 WHEN NEW.action='logout' BEGIN SELECT RAISE(ABORT,'audit paused'); END`); err != nil {
		t.Fatal(err)
	}
	run(chromedp.Click("#logout"))
	ready("当前访问已阻断")
	ready("请联系运维人员")
	ready("请求 ID")
	if err = db.Exec("DROP TRIGGER pause_logout"); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"session", "login", "password", "me", "activity", "logout"} {
		if !observer.hasSuccessfulResponses(pageURL, nil, []string{"/api/v1/" + path}) {
			t.Errorf("no successful browser %s response", path)
		}
	}
}
