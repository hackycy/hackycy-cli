//go:build acceptance

package web

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/chromedp/chromedp"
	"github.com/ncruces/go-sqlite3"
)

func proxyAPICall(t *testing.T, ctx context.Context, url, method, path, token, key string, body any, want int) map[string]any {
	t.Helper()
	var data []byte
	if body != nil {
		var err error
		data, err = json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
	}
	req, err := http.NewRequestWithContext(ctx, method, url+"/api/v1/"+path, bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if key != "" {
		req.Header.Set("Idempotency-Key", key)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	var result map[string]any
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &result); err != nil {
			t.Fatal(err)
		}
	}
	if resp.StatusCode != want {
		t.Fatalf("%s %s: got %d %s, want %d", method, path, resp.StatusCode, raw, want)
	}
	return result
}

func proxyTestUser(t *testing.T, ctx context.Context, url, adminToken, username, password string) string {
	t.Helper()
	created := proxyAPICall(t, ctx, url, "POST", "users", adminToken, rand.Text(), map[string]string{"username": username}, 201)
	temporary := created["temporaryPassword"].(string)
	limited := proxyAPICall(t, ctx, url, "POST", "login", "", "", map[string]string{"username": username, "password": temporary}, 200)
	token := limited["token"].(string)
	proxyAPICall(t, ctx, url, "POST", "password", token, "", map[string]string{"currentPassword": temporary, "newPassword": password}, 200)
	return proxyAPICall(t, ctx, url, "POST", "login", "", "", map[string]string{"username": username, "password": password}, 200)["token"].(string)
}

func TestBrowserProxyMembers(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("acceptance-web records native Linux browser lifecycle evidence")
	}
	binary := buildStandaloneBinary(t)
	service, pageURL := startProxyService(t, binary)
	stopped := false
	t.Cleanup(func() {
		if !stopped {
			_ = service.stop()
		}
	})
	waitForHTTPService(t, service, pageURL)

	options := append([]chromedp.ExecAllocatorOption{}, chromedp.DefaultExecAllocatorOptions[:]...)
	allocator, stop := chromedp.NewExecAllocator(t.Context(), append(options, chromedp.ExecPath(chromeExecutable(t)))...)
	defer stop()
	browser, closeBrowser := chromedp.NewContext(allocator)
	defer closeBrowser()
	ctx, cancel := context.WithTimeout(browser, 3*browserReadyTimeout)
	defer cancel()
	run, ready := proxySteps(t, ctx)

	initial, err := os.ReadFile(filepath.Join(service.command.Dir, "state", "initial-admin-password"))
	if err != nil {
		t.Fatal(err)
	}
	initialPassword := strings.TrimSpace(string(initial))
	adminPassword := rand.Text()
	limitedAdmin := proxyAPICall(t, ctx, pageURL, "POST", "login", "", "", map[string]string{"username": "admin", "password": initialPassword}, 200)["token"].(string)
	proxyAPICall(t, ctx, pageURL, "POST", "password", limitedAdmin, "", map[string]string{"currentPassword": initialPassword, "newPassword": adminPassword}, 200)
	adminToken := proxyAPICall(t, ctx, pageURL, "POST", "login", "", "", map[string]string{"username": "admin", "password": adminPassword}, 200)["token"].(string)
	leePassword, wangPassword := rand.Text(), rand.Text()
	leeToken := proxyTestUser(t, ctx, pageURL, adminToken, "lee", leePassword)
	proxyTestUser(t, ctx, pageURL, adminToken, "wang", wangPassword)
	proxyTestUser(t, ctx, pageURL, adminToken, "ops,team", rand.Text())

	beta := proxyAPICall(t, ctx, pageURL, "POST", "environments", adminToken, "create-beta", map[string]any{"name": "Beta"}, 201)["environmentId"].(string)
	gamma := proxyAPICall(t, ctx, pageURL, "POST", "environments", adminToken, "create-gamma", map[string]any{"name": "Gamma"}, 201)["environmentId"].(string)
	proxyAPICall(t, ctx, pageURL, "PUT", "environments/"+beta+"/members", adminToken, "lee-beta", map[string]string{"username": "lee", "role": "viewer"}, 200)

	login := func(username, password string) {
		t.Helper()
		ready("登录主控")
		run(chromedp.SendKeys("#username", username), chromedp.SendKeys("#password", password), chromedp.Click("form button[type=submit]", chromedp.ByQuery))
	}
	setSelect := func(selector, value string) {
		t.Helper()
		run(chromedp.Evaluate(`document.querySelector(`+jsonString(selector)+`).value=`+jsonString(value), nil))
	}
	waitMember := func(username, role string) {
		t.Helper()
		run(chromedp.WaitVisible(`[data-member-username="`+username+`"][data-member-role="`+role+`"]`, chromedp.ByQuery))
	}
	checkWidth := func() {
		t.Helper()
		var fits bool
		run(chromedp.Evaluate(`window.innerWidth===390 && document.documentElement.scrollWidth <= window.innerWidth`, &fits))
		if !fits {
			t.Fatal("member console overflows narrow viewport")
		}
	}

	run(chromedp.EmulateViewport(390, 760), chromedp.Navigate(pageURL))
	login("admin", adminPassword)
	ready("总控管理员")
	ready("本机接入")
	run(chromedp.Click("#local"), chromedp.SendKeys("#environmentName", "Alpha"), chromedp.SetValue("#administrators", "lee\nops,team"), chromedp.Click("#saveEnvironment"))
	ready("已创建环境")
	alpha := ""
	for _, raw := range proxyAPICall(t, ctx, pageURL, "GET", "environments", adminToken, "", nil, 200)["environments"].([]any) {
		entry := raw.(map[string]any)
		if entry["name"] == "Alpha" {
			alpha = entry["environmentId"].(string)
		}
	}
	if alpha == "" {
		t.Fatal("browser creation with administrator not visible to script")
	}
	members := proxyAPICall(t, ctx, pageURL, "GET", "environments/"+alpha+"/members", adminToken, "", nil, 200)["members"].([]any)
	if len(members) != 2 ||
		members[0].(map[string]any)["username"] != "lee" || members[0].(map[string]any)["role"] != "administrator" ||
		members[1].(map[string]any)["username"] != "ops,team" || members[1].(map[string]any)["role"] != "administrator" {
		t.Fatalf("creation gave creator an explicit role or lost initial administrators: %#v", members)
	}

	run(chromedp.Navigate(pageURL + "/environments/" + alpha + "/hosts"))
	ready("Hosts")
	ready("环境成员")
	run(chromedp.Click(`a[href="/environments/`+alpha+`/members"]`, chromedp.ByQuery))
	waitMember("lee", "administrator")
	checkWidth()
	run(chromedp.SendKeys("#memberUsername", "wang"))
	setSelect("#memberRole", "editor")
	run(chromedp.Click("#saveMember"))
	ready("已设置 wang 的角色为配置编辑者")
	var uiRequest string
	run(chromedp.Text("#memberRequestId", &uiRequest))
	var role string
	run(chromedp.Evaluate(`document.querySelector('[data-member-username="wang"]').dataset.memberRole`, &role))
	if role != "editor" {
		t.Fatalf("browser did not show wang editor, got %q", role)
	}
	if members := proxyAPICall(t, ctx, pageURL, "GET", "environments/"+alpha+"/members", adminToken, "", nil, 200)["members"].([]any); len(members) != 3 {
		t.Fatalf("script and console disagree on members: %#v", members)
	}
	run(chromedp.Reload())
	waitMember("wang", "editor")
	setSelect(`[data-member-username="wang"] select`, "administrator")
	run(chromedp.Click(`[data-member-username="wang"] [data-action="save-member-role"]`))
	ready("已设置 wang 的角色为环境管理员")
	run(chromedp.Evaluate(`document.querySelector('[data-member-username="wang"]').dataset.memberRole`, &role))
	if role != "administrator" {
		t.Fatalf("browser did not update role, got %q", role)
	}

	run(chromedp.Navigate(pageURL + "/environments"))
	ready("退出当前会话")
	run(chromedp.Click("#logout"))
	login("lee", leePassword)
	ready("环境管理")
	ready("Alpha")
	ready("Beta")
	var hidden bool
	run(chromedp.Evaluate(`!document.body.innerText.includes("Gamma")`, &hidden))
	if !hidden {
		t.Fatal("invisible environment appeared in lee's console list")
	}
	run(chromedp.Navigate(pageURL + "/environments/" + alpha + "/members"))
	waitMember("wang", "administrator")
	run(chromedp.Click(`[data-member-username="wang"] [data-action="remove-member"]`), chromedp.Click("#confirmMemberRemove"))
	ready("已撤销 wang 的环境角色")
	if members := proxyAPICall(t, ctx, pageURL, "GET", "environments/"+alpha+"/members", adminToken, "", nil, 200)["members"].([]any); len(members) != 2 || members[0].(map[string]any)["username"] != "lee" || members[1].(map[string]any)["username"] != "ops,team" {
		t.Fatalf("environment administrator removal did not match script: %#v", members)
	}
	proxyAPICall(t, ctx, pageURL, "PUT", "environments/"+alpha+"/members", adminToken, "demote-browser-admin", map[string]string{"username": "lee", "role": "editor"}, 200)
	run(chromedp.Click(`[data-member-username="lee"] [data-action="remove-member"]`), chromedp.Click("#confirmMemberRemove"))
	ready("仅环境管理员可查看和变更本环境成员。")
	var stale bool
	run(chromedp.Evaluate(`Boolean(document.querySelector('[data-member-username], #saveMember, a[href$="/members"]'))`, &stale))
	if stale {
		t.Fatal("revoked administrator retained stale member data or controls")
	}

	run(chromedp.Navigate(pageURL + "/environments/" + beta + "/members"))
	ready("仅环境管理员可查看和变更本环境成员。")
	var leaked bool
	run(chromedp.Evaluate(`Boolean(document.querySelector('[data-member-username], #saveMember, a[href$="/members"]'))`, &leaked))
	if leaked {
		t.Fatal("viewer member deep link exposed member data or controls")
	}
	run(chromedp.Navigate(pageURL + "/environments/" + gamma + "/members"))
	ready("环境不存在或无权访问。请选择获权环境。")
	run(chromedp.Evaluate(`Boolean(document.querySelector('[data-member-username]')) || document.body.innerText.includes("Gamma")`, &leaked))
	if leaked {
		t.Fatal("invisible member deep link leaked environment or members")
	}
	run(chromedp.Navigate(pageURL + "/environments/" + beta + "/hosts"))
	ready("Hosts")
	run(chromedp.Evaluate(`Boolean(document.querySelector('a[href$="/members"]'))`, &leaked))
	if leaked {
		t.Fatal("viewer workspace offered member management")
	}
	run(chromedp.Click(`a[href="/environments"]`, chromedp.ByQuery))
	ready("环境管理")
	run(chromedp.Click("#logout"))
	login("admin", adminPassword)
	ready("总控管理员")

	run(chromedp.Navigate(pageURL + "/environments/" + beta + "/members"))
	waitMember("lee", "viewer")
	setSelect(`[data-member-username="lee"] select`, "administrator")
	run(chromedp.Click(`[data-member-username="lee"] [data-action="save-member-role"]`))
	ready("已设置 lee 的角色为环境管理员")
	waitMember("lee", "administrator")
	run(chromedp.Click(`[data-member-username="lee"] [data-action="remove-member"]`), chromedp.Click("#confirmMemberRemove"))
	ready("已撤销 lee 的环境角色")
	ready("已撤销最后一位显式环境管理员，总控管理员仍负责管理本环境")
	ready("本环境暂无显式成员。")
	if members := proxyAPICall(t, ctx, pageURL, "GET", "environments/"+beta+"/members", adminToken, "", nil, 200)["members"].([]any); len(members) != 0 {
		t.Fatalf("last member removal not reflected in API: %#v", members)
	}
	proxyAPICall(t, ctx, pageURL, "GET", "me", leeToken, "", nil, 200)
	proxyAPICall(t, ctx, pageURL, "GET", "environments/"+beta, leeToken, "", nil, 404)
	proxyAPICall(t, ctx, pageURL, "GET", "environments/"+beta+"/members", adminToken, "", nil, 200)
	if got := proxyAPICall(t, ctx, pageURL, "GET", "environments/"+beta, adminToken, "", nil, 200)["environment"].(map[string]any)["role"]; got != "administrator" {
		t.Fatalf("control plane administrator lost management: %v", got)
	}

	db, err := sqlite3.Open(filepath.Join(service.command.Dir, "state", "control", "server.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	stmt, _, err := db.Prepare(`SELECT count(*) FROM environment_audit
 WHERE id=? AND environment_id=? AND action='set_environment_role' AND actor_name='admin'
 AND subject_name='wang' AND before_role='' AND after_role='editor' AND outcome='committed'`)
	if err != nil {
		t.Fatal(err)
	}
	defer stmt.Close()
	ok := stmt.BindText(1, uiRequest) == nil && stmt.BindText(2, alpha) == nil && stmt.Step() && stmt.ColumnText(0) == "1"
	if !ok || stmt.Err() != nil {
		t.Fatal("browser member receipt does not match committed environment audit")
	}
	t.Logf("generation=%s alpha=%s beta=%s gamma=%s browserMemberRequest=%s", proxyAPICall(t, ctx, pageURL, "GET", "me", adminToken, "", nil, 200)["requestId"], alpha, beta, gamma, uiRequest)
	t.Log("verified browser creation with initial administrator, role grant/change/removal, last explicit administrator notice, viewer and invisible deep links, narrow layout and script parity")
}

func jsonString(value string) string {
	data, _ := json.Marshal(value)
	return string(data)
}
