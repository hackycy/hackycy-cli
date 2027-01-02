//go:build acceptance

package web

import (
	"context"
	"encoding/json"
	"net/http"
	"path/filepath"
	"strings"
	"testing"

	"github.com/chromedp/cdproto/emulation"
	"github.com/chromedp/cdproto/input"
	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/chromedp"
	"github.com/chromedp/chromedp/kb"
	"github.com/ncruces/go-sqlite3"
)

type workspace struct {
	EnvironmentID, Name, Description, Role string
	Bound                                  bool
}

func scriptEnvironments(t *testing.T, ctx context.Context, url, token string) []workspace {
	t.Helper()
	req, err := http.NewRequestWithContext(ctx, "GET", url+"/api/v1/environments", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var result struct{ Environments []workspace }
	if resp.StatusCode != 200 || json.NewDecoder(resp.Body).Decode(&result) != nil {
		t.Fatal("script could not list environments")
	}
	return result.Environments
}

func assertEnvironments(t *testing.T, ctx context.Context, url, token, root string) string {
	ctx, closeWorkspace := chromedp.NewContext(ctx)
	defer closeWorkspace()
	run, ready := proxySteps(t, ctx)
	run(chromedp.EmulateViewport(390, 760), chromedp.Navigate(url))
	ready("本机接入")
	ready("添加远端")
	ready("全局审计")
	if len(scriptEnvironments(t, ctx, url, token)) != 0 {
		t.Fatal("automatically created a local environment")
	}
	run(chromedp.Click("#local"), chromedp.SendKeys("#environmentName", "North"), chromedp.SendKeys("#description", "Local team"), chromedp.Click("#saveEnvironment"))
	ready("已创建环境")
	ready("未绑定")
	var created, updated string
	run(chromedp.Text("[role=status] code", &created, chromedp.ByQuery))
	list := scriptEnvironments(t, ctx, url, token)
	if len(list) != 1 || list[0].Name != "North" || list[0].Description != "Local team" || list[0].Role != "administrator" || list[0].Bound {
		t.Fatal("browser environment not matched by script")
	}
	run(chromedp.Click("#remote"), chromedp.SendKeys("#environmentName", " NORTH "), chromedp.Click("#saveEnvironment"))
	ready("名称已被使用")
	southName := "South" + strings.Repeat("远端", 500)
	run(chromedp.Evaluate(`document.querySelector('#environmentName').select()`, nil), input.InsertText(southName), chromedp.Click("#saveEnvironment"))
	ready("已创建环境")
	ready("South")
	list = scriptEnvironments(t, ctx, url, token)
	if len(list) != 2 || list[1].Name != southName || list[1].Bound {
		t.Fatal("remote choice should still be unbound")
	}
	north := "/environments/" + list[0].EnvironmentID + "/hosts"
	south := "/environments/" + list[1].EnvironmentID + "/hosts"
	run(chromedp.Click(`a[href="`+north+`"]`, chromedp.ByQuery))
	ready("返回总控")
	check := func(tab context.Context, name, path string) {
		t.Helper()
		if _, err := waitForBrowserText(tab, "Hosts"); err != nil {
			t.Fatal(err)
		}
		var header, location string
		var fits bool
		if err := chromedp.Run(tab, chromedp.Text("header", &header, chromedp.ByQuery), chromedp.Location(&location),
			chromedp.Evaluate(`document.documentElement.scrollWidth<=innerWidth&&!document.querySelector('a[href="/users"],a[href="/audit"]')`, &fits)); err != nil {
			t.Fatal(err)
		}
		if !fits || location != url+path || !strings.Contains(header, name) || !strings.Contains(header, "Hosts") {
			t.Fatalf("wrong workspace or menu, expected %s at %s", name, path)
		}
	}
	check(ctx, "North", north)
	other, closeTab := chromedp.NewContext(ctx)
	defer closeTab()
	if err := chromedp.Run(other, chromedp.Navigate(url+south)); err != nil {
		t.Fatal(err)
	}
	check(other, "South", south)
	run(page.BringToFront(), chromedp.Reload())
	check(ctx, "North", north)
	check(other, "South", south)
	// Hold a real pre-edit response at the HTTP boundary until the later
	// post-edit query has rendered. Don't synthesize any workspace contents.
	run(chromedp.Evaluate(`{
 const original = window.fetch;
 window.fetch = async (...args) => {
 const response = await original(...args);
 if (String(args[0]).startsWith('/api/v1/environments/')) {
 window.fetch = original;
 await new Promise(resolve => { window.releaseOldRead = resolve });
 }
 return response;
 };
 window.dispatchEvent(new Event('focus'));
 }`, nil), chromedp.Poll("typeof window.releaseOldRead === 'function'", nil))
	run(chromedp.Click("#editEnvironment"), chromedp.SendKeys("#environmentName", kb.End+"-new"), chromedp.SendKeys("#description", kb.End+" updated"), chromedp.Click("#saveEnvironment"))
	ready("已更新环境")
	ready("North-new")
	run(chromedp.Text("[role=status] code", &updated, chromedp.ByQuery))
	run(chromedp.Evaluate("window.releaseOldRead()", nil), chromedp.Poll(`document.querySelector('header').textContent.includes("North-new")`, nil))
	check(ctx, "North-new", north)
	if got := scriptEnvironments(t, ctx, url, token); len(got) != 2 || got[0].EnvironmentID != list[0].EnvironmentID || got[0].Description != "Local team updated" {
		t.Fatal("rename lost ID or description")
	}
	run(chromedp.Click("#editEnvironment"), chromedp.SendKeys("#description", kb.End+" draft"), chromedp.Click(`a[href="/environments"]`, chromedp.ByQuery))
	ready("留在原页")
	var prompt, draft string
	run(chromedp.Text("dialog", &prompt, chromedp.ByQuery), chromedp.Click("#stay"), chromedp.Value("#description", &draft))
	if !strings.Contains(prompt, "North-new") || !strings.Contains(prompt, "总控") || draft != "Local team updated draft" {
		t.Fatal("missing origin, destination or draft")
	}
	checkAfterDelay := false
	run(chromedp.Evaluate(`document.querySelector('header').textContent.includes("North-new")`, &checkAfterDelay))
	if !checkAfterDelay {
		t.Fatal("late pre-edit reply replaced newer environment")
	}
	run(chromedp.Click(`a[href="/environments"]`, chromedp.ByQuery), chromedp.Click("#discard"))
	ready("环境管理")
	ready("North-new")
	check(other, "South", south)
	if got := scriptEnvironments(t, ctx, url, token); got[0].Description != "Local team updated" {
		t.Fatal("discard saved a draft")
	}
	run(chromedp.Navigate(url + north + "/missing"))
	ready("Host 不存在或无权访问")
	check(ctx, "North-new", north+"/missing")
	db, err := sqlite3.Open(filepath.Join(root, "state", "control", "server.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	audit, _, err := db.Prepare(`SELECT c.generation,e.id FROM global_audit c JOIN environment_audit e ON e.related=c.id AND e.environment_id=c.subject
 JOIN environment_audit u ON u.environment_id=e.environment_id AND u.generation=c.generation
 WHERE c.id=? AND u.id=? AND c.subject=? AND c.source='browser' AND u.source='browser'
 AND c.action='create_environment' AND u.action='update_environment' AND c.outcome='committed' AND u.outcome='committed'`)
	if err != nil {
		t.Fatal(err)
	}
	defer audit.Close()
	if audit.BindText(1, created) != nil || audit.BindText(2, updated) != nil || audit.BindText(3, list[0].EnvironmentID) != nil || !audit.Step() {
		t.Fatal("browser receipts and script environment do not match audit")
	}
	t.Logf("generation=%s browserCreation=%s effect=%s browserUpdate=%s scriptEnvironment=%s", audit.ColumnText(0), created, audit.ColumnText(1), updated, list[0].EnvironmentID)
	if audit.Step() || audit.Err() != nil {
		t.Fatal("duplicate browser audit")
	}
	run(chromedp.Navigate(url + north))
	check(ctx, "North-new", north)
	run(chromedp.Click("#editEnvironment"), chromedp.SendKeys("#description", kb.End+" again"), chromedp.Evaluate(`{
 const original=window.fetch;
 window.realFetch=original;
 window.failReads=true;
 window.fetch=async (...args)=>{
 if(args[1]?.method==='PUT'){
 await original(...args);
 throw new TypeError("lost reply")
 }
 if(window.failReads && String(args[0]).startsWith('/api/v1/environments/')){
 throw new TypeError("lost refresh")
 }
 return original(...args)
 }
 }`, nil), chromedp.Click("#saveEnvironment"))
	ready("无法确认保存结果")
	run(chromedp.Evaluate("window.dispatchEvent(new Event('focus'))", nil))
	ready("无法核实环境权限")
	var paused bool
	run(chromedp.Evaluate(`document.querySelector('#saveEnvironment')?.disabled===true&&document.querySelector('#description')?.value==='Local team updated again'`, &paused))
	if !paused {
		t.Fatal("failed read lost pending edit or left it writable")
	}
	run(chromedp.Evaluate("window.fetch=window.realFetch; window.dispatchEvent(new Event('online'))", nil), chromedp.WaitEnabled("#saveEnvironment"), chromedp.Click("#saveEnvironment"))
	ready("原请求结果")
	ready("Local team updated again")
	assertLongLeavePrompt(t, other)
	t.Logf("two tabs, refresh, delayed read, rename, stay and discard verified, unbound environments north=%s south=%s", list[0].EnvironmentID, list[1].EnvironmentID)
	return list[0].EnvironmentID
}

func assertLongLeavePrompt(t *testing.T, ctx context.Context) {
	run, ready := proxySteps(t, ctx)
	run(page.BringToFront(), chromedp.EmulateViewport(390, 760), chromedp.Click("#editEnvironment"), chromedp.SendKeys("#description", "unsaved"), chromedp.Click(`a[href="/environments"]`, chromedp.ByQuery))
	ready("留在原页")
	check := func() {
		t.Helper()
		var visible bool
		run(chromedp.Evaluate(`(() => {
 const dialog = document.querySelector('dialog[open]');
 const title = dialog.querySelector('h2');
 const action = dialog.querySelector('#discard');
 const body = Array.from(dialog.querySelectorAll('*')).find(e => e.scrollHeight > e.clientHeight && ['auto','scroll'].includes(getComputedStyle(e).overflowY));
 if (!body) return false;
 body.scrollTop = body.scrollHeight;
 const message = dialog.querySelector('p').getBoundingClientRect();
 return title.getBoundingClientRect().top >= 0 && title.getBoundingClientRect().bottom <= body.getBoundingClientRect().top
 && message.bottom <= action.getBoundingClientRect().top && message.bottom > body.getBoundingClientRect().top
 && action.getBoundingClientRect().bottom <= innerHeight && dialog.scrollWidth <= dialog.clientWidth;
})()`, &visible))
		if !visible {
			t.Fatal("long environment name hides the leave prompt title, destination or actions")
		}
	}
	check()
	run(chromedp.EmulateViewport(1366, 900), emulation.SetEmulatedMedia().WithFeatures([]*emulation.MediaFeature{{Name: "prefers-color-scheme", Value: "dark"}}))
	check()
	run(chromedp.Click("#discard"))
	ready("环境管理")
}
