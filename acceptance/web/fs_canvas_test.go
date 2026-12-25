//go:build acceptance

package web

import (
	"context"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/chromedp/cdproto/emulation"
	"github.com/chromedp/cdproto/input"
	"github.com/chromedp/chromedp"
	"github.com/chromedp/chromedp/kb"
)

func writeImageCanvasFixture(t *testing.T, root string) {
	t.Helper()
	writeImage := func(directory, name string, width, height int) {
		t.Helper()
		file, err := os.Create(filepath.Join(directory, name))
		if err != nil {
			t.Fatal(err)
		}
		source := image.NewNRGBA(image.Rect(0, 0, width, height))
		source.SetNRGBA(0, 0, color.NRGBA{R: 240, A: 255})
		encodeErr := png.Encode(file, source)
		if err := file.Close(); err != nil {
			t.Fatal(err)
		}
		if encodeErr != nil {
			t.Fatal(encodeErr)
		}
	}
	writeImage(root, "wide.png", 1408, 680)
	writeImage(root, "long.png", 1184, 2880)
	for _, version := range []string{"version-a", "version-b"} {
		directory := filepath.Join(root, "designs", version)
		if err := os.MkdirAll(directory, 0o755); err != nil {
			t.Fatal(err)
		}
		writeImage(directory, "same.png", 640, 440)
		for index := range 100 {
			if err := os.WriteFile(filepath.Join(directory, fmt.Sprintf("asset-%03d.txt", index)), nil, 0o600); err != nil {
				t.Fatal(err)
			}
		}
	}
}

func assertImageCanvas(t *testing.T, pageURL string) {
	t.Helper()
	options := append([]chromedp.ExecAllocatorOption{}, chromedp.DefaultExecAllocatorOptions[:]...)
	options = append(options, chromedp.ExecPath(chromeExecutable(t)))
	allocator, stopAllocator := chromedp.NewExecAllocator(context.Background(), options...)
	defer stopAllocator()
	browser, stopBrowser := chromedp.NewContext(allocator)
	defer stopBrowser()
	ctx, cancel := context.WithTimeout(browser, 35*time.Second)
	defer cancel()
	if err := chromedp.Run(ctx); err != nil {
		t.Fatal(err)
	}
	run := func(step string, actions ...chromedp.Action) {
		t.Helper()
		stepContext, stopStep := context.WithTimeout(ctx, 8*time.Second)
		defer stopStep()
		if err := chromedp.Run(stepContext, actions...); err != nil {
			var state string
			_ = chromedp.Run(ctx, chromedp.Evaluate(`JSON.stringify({
				url: location.href,
				active: document.activeElement?.outerHTML.slice(0, 350),
				dialog: document.querySelector('[role="dialog"]')?.innerText,
				canvas: document.querySelector('[aria-label="Image canvas"]')?.innerText,
			})`, &state))
			t.Fatalf("FS image canvas (%s): %v\n%s", step, err, state)
		}
	}
	const wideCard = `[aria-label="Image canvas"] button[data-image-path="wide.png"]`
	const longCard = `[aria-label="Image canvas"] button[data-image-path="long.png"]`
	var initialRequests int
	run("open canvas from the current listing",
		emulation.SetDeviceMetricsOverride(1280, 800, 1, false),
		chromedp.Navigate(pageURL),
		chromedp.WaitVisible(`[aria-label="Files"] [title="long.png"]`, chromedp.ByQuery),
		chromedp.Evaluate(`performance.getEntriesByType('resource').filter(entry => new URL(entry.name).pathname === '/api/directory').length`, &initialRequests),
		chromedp.Click(`button[aria-label="Canvas view"]`, chromedp.ByQuery),
		chromedp.WaitVisible(wideCard+` img`, chromedp.ByQuery),
		chromedp.WaitVisible(longCard+` img`, chromedp.ByQuery),
	)
	var ratio float64
	var subsequentRequests int
	var originalRequested bool
	run("verify shared pixel scale and lazy original loading",
		chromedp.Evaluate(fmt.Sprintf(`document.querySelector('%s').getBoundingClientRect().width / document.querySelector('%s').getBoundingClientRect().width`, wideCard, longCard), &ratio),
		chromedp.Evaluate(`performance.getEntriesByType('resource').filter(entry => new URL(entry.name).pathname === '/api/directory').length`, &subsequentRequests),
		chromedp.Evaluate(`performance.getEntriesByType('resource').some(entry => new URL(entry.name).pathname.startsWith('/files/'))`, &originalRequested),
	)
	if math.Abs(ratio-1408.0/1184.0) > 0.001 || initialRequests != subsequentRequests || originalRequested {
		t.Fatalf("scale ratio %.4f, directory requests %d to %d, original requested=%t", ratio, initialRequests, subsequentRequests, originalRequested)
	}
	run("render the long image at a readable resolution in the overview",
		chromedp.Poll(fmt.Sprintf(`(() => {
			const image = document.querySelector('%s img');
			return image && image.naturalHeight >= image.getBoundingClientRect().height && image.naturalHeight < 2880;
		})()`, longCard), nil),
	)
	var longCenter struct{ X, Y float64 }
	run("find the long image zoom anchor", chromedp.Evaluate(fmt.Sprintf(`(() => {
		const rect = document.querySelector('%s').getBoundingClientRect();
		return {x: rect.x + rect.width / 2, y: rect.y + rect.height / 2};
	})()`, longCard), &longCenter))
	run("show original pixels directly on the canvas when zoomed",
		input.DispatchMouseEvent(input.MouseWheel, longCenter.X, longCenter.Y).WithDeltaY(-1000),
		chromedp.Poll(fmt.Sprintf(`document.querySelector('%s img')?.naturalHeight === 2880`, longCard), nil),
		chromedp.WaitNotPresent(`[role="dialog"]`, chromedp.ByQuery),
		chromedp.Click(`[aria-label="Fit content"]`, chromedp.ByQuery),
	)
	run("open the original by keyboard",
		chromedp.Focus(longCard, chromedp.ByQuery),
		chromedp.KeyEvent(kb.Enter),
		chromedp.WaitVisible(`[role="dialog"] img[src="/files/long.png"]`, chromedp.ByQuery),
	)
	run("open the full-screen original",
		chromedp.Click(`[role="dialog"] [aria-label="Open full screen image preview"]`, chromedp.ByQuery),
		chromedp.WaitVisible(`[aria-label="Close image preview"]`, chromedp.ByQuery),
	)
	run("return from the full-screen original",
		chromedp.Click(`[aria-label="Close image preview"]`, chromedp.ByQuery),
		chromedp.Poll(`(() => {
			const button = document.querySelector('[role="dialog"] [aria-label="Close preview"]');
			if (!button) return false;
			const rect = button.getBoundingClientRect();
			return button.contains(document.elementFromPoint(rect.x + rect.width / 2, rect.y + rect.height / 2));
		})()`, nil),
	)
	run("close the original and restore focus",
		chromedp.Click(`[role="dialog"] [aria-label="Close preview"]`, chromedp.ByQuery),
		chromedp.WaitNotPresent(`[role="dialog"]`, chromedp.ByQuery),
		chromedp.Poll(fmt.Sprintf(`document.activeElement.matches('%s')`, longCard), nil),
	)
	type position struct {
		X, Y, Width, Height float64
	}
	cardPosition := func(selector string, result *position) chromedp.Action {
		return chromedp.Evaluate(fmt.Sprintf(`document.querySelector('%s').getBoundingClientRect().toJSON()`, selector), result)
	}
	var beforeZoom, beforeDrag, afterDrag position
	approximately := func(a, b float64) bool { return math.Abs(a-b) < 1 }
	run("measure a zoom anchor", cardPosition(wideCard, &beforeZoom))
	x, y := beforeZoom.X+beforeZoom.Width/2, beforeZoom.Y+beforeZoom.Height/2
	run("zoom around the pointer",
		input.DispatchMouseEvent(input.MouseWheel, x, y).WithDeltaY(-85),
		chromedp.Poll(fmt.Sprintf(`document.querySelector('%s').getBoundingClientRect().width > %f`, wideCard, beforeZoom.Width+1), nil),
		cardPosition(wideCard, &beforeDrag),
	)
	if !approximately(x, beforeDrag.X+beforeDrag.Width/2) || !approximately(y, beforeDrag.Y+beforeDrag.Height/2) {
		t.Fatalf("pointer anchor moved from (%f, %f) to %+v", x, y, beforeDrag)
	}
	run("drag a card at the new scale",
		input.DispatchMouseEvent(input.MousePressed, x, y).WithButton(input.Left).WithButtons(1).WithClickCount(1),
		input.DispatchMouseEvent(input.MouseMoved, x+46, y+32).WithButtons(1),
		input.DispatchMouseEvent(input.MouseReleased, x+46, y+32).WithButton(input.Left).WithClickCount(1),
		chromedp.Poll(fmt.Sprintf(`document.querySelector('%s').getBoundingClientRect().x > %f`, wideCard, beforeDrag.X+40), nil),
		cardPosition(wideCard, &afterDrag),
	)
	if !approximately(afterDrag.X-beforeDrag.X, 46) || !approximately(afterDrag.Y-beforeDrag.Y, 32) {
		t.Fatalf("dragged card moved from %+v to %+v", beforeDrag, afterDrag)
	}
	run("double-click the moved card",
		chromedp.Click(wideCard, chromedp.ByQuery),
		chromedp.DoubleClick(wideCard, chromedp.ByQuery),
		chromedp.WaitVisible(`[role="dialog"] img[src="/files/wide.png"]`, chromedp.ByQuery),
		chromedp.Click(`[role="dialog"] [aria-label="Close preview"]`, chromedp.ByQuery),
		chromedp.Poll(fmt.Sprintf(`document.activeElement.matches('%s')`, wideCard), nil),
		cardPosition(wideCard, &afterDrag),
	)
	if !approximately(afterDrag.X, beforeDrag.X+46) || !approximately(afterDrag.Width, beforeDrag.Width) {
		t.Fatalf("preview changed the canvas geometry from %+v to %+v", beforeDrag, afterDrag)
	}
	run("fit the matching cards",
		chromedp.SendKeys(`input[aria-label="Search current folder"]`, "wide", chromedp.ByQuery),
		chromedp.WaitNotPresent(longCard, chromedp.ByQuery),
		chromedp.Click(`[aria-label="Fit content"]`, chromedp.ByQuery),
		chromedp.Poll(fmt.Sprintf(`document.querySelector('%s').getBoundingClientRect().width > %f`, wideCard, afterDrag.Width+1), nil),
	)
	run("navigate through a directory with no images",
		chromedp.Click(`.tree-label[title="designs"]`, chromedp.ByQuery),
		chromedp.WaitVisible(`[aria-label="Image canvas"]`, chromedp.ByQuery),
		chromedp.Poll(`document.querySelector('[aria-label="Image canvas"]').textContent.includes('No images in this folder')`, nil),
	)
	for _, version := range []string{"version-a", "version-b"} {
		path := "designs/" + version + "/same.png"
		run("locate "+path,
			chromedp.Click(fmt.Sprintf(`.tree-label[title="%s"]`, version), chromedp.ByQuery),
			chromedp.Click(fmt.Sprintf(`[aria-label="Image canvas"] button[data-image-path="%s"]`, path), chromedp.ByQuery),
			chromedp.Click(`button[aria-label="Locate in list"]`, chromedp.ByQuery),
			chromedp.Poll(fmt.Sprintf(`document.activeElement.matches('[role="option"][aria-selected="true"][data-entry-path="%s"]')`, path), nil),
			chromedp.NavigateBack(),
			chromedp.WaitVisible(fmt.Sprintf(`[aria-label="Image canvas"] button[data-image-path="%s"]`, path), chromedp.ByQuery),
		)
	}
	run("reload the current canvas route",
		chromedp.Reload(),
		chromedp.WaitVisible(`[aria-label="Image canvas"] button[data-image-path="designs/version-b/same.png"]`, chromedp.ByQuery),
	)
	run("show the folder tree on a narrow touch viewport",
		emulation.SetDeviceMetricsOverride(390, 844, 1, true),
		emulation.SetTouchEmulationEnabled(true).WithMaxTouchPoints(2),
		chromedp.Click(`[aria-label="Open folder navigation"]`, chromedp.ByQuery),
		chromedp.Click(`[role="dialog"] .tree-label[title="version-a"]`, chromedp.ByQuery),
		chromedp.WaitVisible(`[aria-label="Image canvas"] button[data-image-path="designs/version-a/same.png"]`, chromedp.ByQuery),
	)
	const mobileCard = `[aria-label="Image canvas"] button[data-image-path="designs/version-a/same.png"]`
	run("measure the touch target", cardPosition(mobileCard, &beforeZoom))
	x, y = beforeZoom.X+beforeZoom.Width/2, beforeZoom.Y+beforeZoom.Height/2
	touch := func(gap float64) []*input.TouchPoint {
		return []*input.TouchPoint{{X: x - gap, Y: y, ID: 1}, {X: x + gap, Y: y, ID: 2}}
	}
	run("pinch to enlarge a canvas image",
		input.DispatchTouchEvent(input.TouchStart, touch(25)),
		input.DispatchTouchEvent(input.TouchMove, touch(55)),
		input.DispatchTouchEvent(input.TouchEnd, nil),
		chromedp.Poll(fmt.Sprintf(`document.querySelector('%s').getBoundingClientRect().width > %f`, mobileCard, beforeZoom.Width*1.5), nil),
	)
}
