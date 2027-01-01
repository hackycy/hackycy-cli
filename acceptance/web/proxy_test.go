//go:build acceptance

package web

import (
	"context"
	"crypto/rand"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/chromedp/cdproto/network"
	"github.com/chromedp/chromedp"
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

func assertProxyConsole(t *testing.T, pageURL, root string) {
	t.Helper()
	options := append([]chromedp.ExecAllocatorOption{}, chromedp.DefaultExecAllocatorOptions[:]...)
	allocator, stop := chromedp.NewExecAllocator(t.Context(), append(options, chromedp.ExecPath(chromeExecutable(t)))...)
	defer stop()
	browser, closeBrowser := chromedp.NewContext(allocator)
	defer closeBrowser()
	ctx, cancel := context.WithTimeout(browser, browserReadyTimeout)
	defer cancel()

	deepLink := pageURL + "/environments/env_A/hosts/h-42"
	initial, err := os.ReadFile(filepath.Join(root, "state", "initial-admin-password"))
	if err != nil {
		t.Fatal(err)
	}
	password := strings.TrimSpace(string(initial))
	next := rand.Text()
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
	checkWidth()
	run(chromedp.Reload())
	ready("总控管理员")
	// Page loads and synthetic events must not keep an idle browser signed in.
	run(chromedp.Evaluate(`window.dispatchEvent(new KeyboardEvent("keydown"))`, nil))
	if observer.hasSuccessfulResponses(pageURL, nil, []string{"/api/v1/activity"}) {
		t.Fatal("background activity renewed the session")
	}
	run(chromedp.Click("h1", chromedp.ByQuery))
	if err := observer.waitFor(pageURL, nil, []string{"/api/v1/activity"}, browserReadyTimeout); err != nil {
		t.Fatal(err)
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
	for _, path := range []string{"session", "login", "password", "me", "activity", "logout"} {
		if !observer.hasSuccessfulResponses(pageURL, nil, []string{"/api/v1/" + path}) {
			t.Errorf("no successful browser %s response", path)
		}
	}
}
