//go:build acceptance

package web

import (
	"context"
	"strconv"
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

func assertProxyConsole(t *testing.T, pageURL string) {
	t.Helper()
	options := append([]chromedp.ExecAllocatorOption{}, chromedp.DefaultExecAllocatorOptions[:]...)
	allocator, stop := chromedp.NewExecAllocator(t.Context(), append(options, chromedp.ExecPath(chromeExecutable(t)))...)
	defer stop()
	browser, closeBrowser := chromedp.NewContext(allocator)
	defer closeBrowser()
	ctx, cancel := context.WithTimeout(browser, browserReadyTimeout)
	defer cancel()

	deepLink := pageURL + "/environments/env_A/hosts/h-42"
	response := make(chan *network.Response, 1)
	chromedp.ListenTarget(ctx, func(event any) {
		if received, ok := event.(*network.EventResponseReceived); ok && received.Response.URL == pageURL+"/api/v1/me" {
			select {
			case response <- received.Response:
			default:
			}
		}
	})
	var current string
	if err := chromedp.Run(ctx,
		network.Enable(),
		chromedp.Navigate(deepLink),
		chromedp.WaitVisible("main button", chromedp.ByQuery),
		chromedp.Reload(),
		chromedp.Click("main button", chromedp.ByQuery),
		chromedp.Location(&current),
	); err != nil {
		t.Fatal(err)
	}
	if current != deepLink {
		t.Fatalf("lost deep link: %s", current)
	}
	select {
	case res := <-response:
		if res.Status != 404 || res.MimeType != "application/json" {
			t.Fatalf("unregistered user API returned %d %s", res.Status, res.MimeType)
		}
	case <-ctx.Done():
		t.Fatal("missing same-origin user API response")
	}
	if body, err := waitForBrowserText(ctx, "会话服务暂不可用"); err != nil {
		t.Fatalf("unavailable user API: %v, body %q", err, body)
	}
}
