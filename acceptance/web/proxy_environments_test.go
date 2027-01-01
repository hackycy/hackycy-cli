//go:build acceptance

package web

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/chromedp/chromedp"
	"github.com/chromedp/chromedp/kb"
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

func assertEnvironments(t *testing.T, ctx context.Context, url, token string) string {
	t.Helper()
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
	ready("本机接入")
	ready("添加远端")
	ready("全局审计")
	if len(scriptEnvironments(t, ctx, url, token)) != 0 {
		t.Fatal("automatically created a local environment")
	}
	run(chromedp.Click("#local"), chromedp.SendKeys("#environmentName", "North"), chromedp.SendKeys("#description", "Local team"), chromedp.Click("#saveEnvironment"))
	ready("已创建环境")
	ready("未绑定")
	list := scriptEnvironments(t, ctx, url, token)
	if len(list) != 1 || list[0].Name != "North" || list[0].Description != "Local team" || list[0].Role != "administrator" || list[0].Bound {
		t.Fatal("browser environment not matched by script")
	}
	run(chromedp.Click("#remote"), chromedp.SendKeys("#environmentName", " NORTH "), chromedp.Click("#saveEnvironment"))
	ready("名称已被使用")
	run(chromedp.Evaluate(`document.querySelector('#environmentName').select()`, nil), chromedp.SendKeys("#environmentName", "South"), chromedp.Click("#saveEnvironment"))
	ready("已创建环境")
	ready("South")
	list = scriptEnvironments(t, ctx, url, token)
	if len(list) != 2 || list[1].Name != "South" || list[1].Bound {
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
	run(chromedp.Reload())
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
	t.Logf("two tabs, refresh, delayed read, rename, stay and discard verified, unbound environments north=%s south=%s", list[0].EnvironmentID, list[1].EnvironmentID)
	return list[0].EnvironmentID
}
