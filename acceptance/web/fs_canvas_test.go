//go:build acceptance

package web

import (
	"context"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"net/url"
	"os"
	"path/filepath"
	goruntime "runtime"
	"testing"
	"time"

	"github.com/chromedp/cdproto/browser"
	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/cdproto/emulation"
	"github.com/chromedp/cdproto/input"
	"github.com/chromedp/cdproto/runtime"
	"github.com/chromedp/chromedp"
	"github.com/chromedp/chromedp/kb"
)

const (
	canvasPhotoView      = `.PhotoView-Portal[role="dialog"]`
	closeCanvasPhotoView = canvasPhotoView + ` button[aria-label="Close image preview"]`
	revealedImagesLog    = "revealed-images.log"
	nonlocalFSHost       = "fs.example.test"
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

func assertImageCanvas(t *testing.T, pageURL, root string) {
	t.Helper()
	options := append([]chromedp.ExecAllocatorOption{}, chromedp.DefaultExecAllocatorOptions[:]...)
	options = append(options, chromedp.ExecPath(chromeExecutable(t)),
		chromedp.Flag("host-resolver-rules", "MAP "+nonlocalFSHost+" 127.0.0.1"),
		chromedp.Flag("no-proxy-server", true),
	)
	allocator, stopAllocator := chromedp.NewExecAllocator(context.Background(), options...)
	defer stopAllocator()
	browser, stopBrowser := chromedp.NewContext(allocator)
	defer stopBrowser()
	ctx, cancel := context.WithTimeout(browser, 60*time.Second)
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
				menu: document.querySelector('[role="menu"]')?.innerText,
				photo: document.querySelector('.PhotoView-Portal img')?.getAttribute('src'),
				canvas: document.querySelector('[aria-label="Image canvas"]')?.innerText,
				toast: document.querySelector('.toast')?.innerText,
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
	var recursiveRequested bool
	run("verify shared pixel scale and lazy original loading",
		chromedp.Evaluate(fmt.Sprintf(`document.querySelector('%s').getBoundingClientRect().width / document.querySelector('%s').getBoundingClientRect().width`, wideCard, longCard), &ratio),
		chromedp.Evaluate(`performance.getEntriesByType('resource').filter(entry => new URL(entry.name).pathname === '/api/directory').length`, &subsequentRequests),
		chromedp.Evaluate(`performance.getEntriesByType('resource').some(entry => new URL(entry.name).pathname.startsWith('/files/'))`, &originalRequested),
		chromedp.Evaluate(`performance.getEntriesByType('resource').some(entry => new URL(entry.name).pathname === '/api/canvas/images')`, &recursiveRequested),
	)
	if math.Abs(ratio-1408.0/1184.0) > 0.001 || initialRequests != subsequentRequests || originalRequested || recursiveRequested {
		t.Fatalf("scale ratio %.4f, directory requests %d to %d, original requested=%t, recursive requested=%t", ratio, initialRequests, subsequentRequests, originalRequested, recursiveRequested)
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
		chromedp.ActionFunc(func(ctx context.Context) error {
			for range 16 {
				if err := input.DispatchMouseEvent(input.MouseWheel, longCenter.X, longCenter.Y).WithDeltaY(-100).Do(ctx); err != nil {
					return err
				}
			}
			return nil
		}),
		chromedp.Poll(fmt.Sprintf(`document.querySelector('%s img')?.naturalHeight === 2880`, longCard), nil),
		chromedp.WaitNotPresent(`[role="dialog"]`, chromedp.ByQuery),
		chromedp.Click(`[aria-label="Fit content"]`, chromedp.ByQuery),
	)
	run("open the original directly in Photo View by keyboard",
		chromedp.Focus(longCard, chromedp.ByQuery),
		chromedp.KeyEvent(kb.Enter),
		chromedp.WaitVisible(canvasPhotoView+` img[src="/files/long.png"]`, chromedp.ByQuery),
		chromedp.WaitNotPresent(`.preview-sheet`, chromedp.ByQuery),
		chromedp.Poll(`document.activeElement.matches('.PhotoView-Portal button[aria-label="Close image preview"]')`, nil),
	)
	run("press Escape to restore canvas focus",
		chromedp.KeyEvent(kb.Escape),
		chromedp.WaitNotPresent(canvasPhotoView, chromedp.ByQuery),
		chromedp.Poll(`!new URLSearchParams(location.search).has('preview')`, nil),
		chromedp.Poll(fmt.Sprintf(`document.activeElement.matches('%s')`, longCard), nil),
	)
	type position struct {
		X, Y, Width, Height float64
	}
	cardPosition := func(selector string, result *position) chromedp.Action {
		return chromedp.Evaluate(fmt.Sprintf(`document.querySelector('%s').getBoundingClientRect().toJSON()`, selector), result)
	}
	wideCardWidth := func(width float64) chromedp.Action {
		return chromedp.Poll(fmt.Sprintf(`Math.abs(document.querySelector('%s')?.getBoundingClientRect().width - %f) < 0.1`, wideCard, width), nil)
	}
	var beforeZoom, beforeDrag, afterDrag position
	approximately := func(a, b float64) bool { return math.Abs(a-b) < 1 }
	run("measure a zoom anchor", cardPosition(wideCard, &beforeZoom))
	zoomedWidth := beforeZoom.Width * 1.11
	run("use the fixed zoom step in the toolbar and from the keyboard",
		chromedp.Click(`[aria-label="Canvas controls"] [aria-label="Zoom in"]`, chromedp.ByQuery),
		wideCardWidth(zoomedWidth),
		chromedp.Focus(`[aria-label="Canvas viewport"]`, chromedp.ByQuery),
		chromedp.KeyEvent("-"),
		wideCardWidth(beforeZoom.Width),
	)
	x, y := beforeZoom.X+beforeZoom.Width/2, beforeZoom.Y+beforeZoom.Height/2
	run("zoom around the pointer by one fixed step regardless of wheel delta",
		input.DispatchMouseEvent(input.MouseWheel, x, y).WithDeltaY(-85),
		wideCardWidth(zoomedWidth),
		input.DispatchMouseEvent(input.MouseWheel, x, y).WithDeltaY(240),
		wideCardWidth(beforeZoom.Width),
		input.DispatchMouseEvent(input.MouseWheel, x, y).WithDeltaY(-4),
		wideCardWidth(zoomedWidth),
		cardPosition(wideCard, &beforeDrag),
	)
	if !approximately(x, beforeDrag.X+beforeDrag.Width/2) || !approximately(y, beforeDrag.Y+beforeDrag.Height/2) {
		t.Fatalf("pointer anchor moved from (%f, %f) to %+v", x, y, beforeDrag)
	}
	spaceKey := func(kind input.KeyType) chromedp.Action {
		return input.DispatchKeyEvent(kind).WithKey(" ").WithCode("Space").WithWindowsVirtualKeyCode(32)
	}
	const panX, panY = 36, 24
	var longBeforePan, longAfterPan, wideAfterPan position
	run("pan both images from a card while holding Space with toolbar focus",
		cardPosition(longCard, &longBeforePan),
		chromedp.Focus(`[aria-label="Canvas controls"] [aria-label="Zoom in"]`, chromedp.ByQuery),
		spaceKey(input.KeyRawDown),
		input.DispatchMouseEvent(input.MousePressed, x, y).WithButton(input.Left).WithButtons(1).WithClickCount(1),
		input.DispatchMouseEvent(input.MouseMoved, x+panX/2, y+panY/2).WithButtons(1),
		spaceKey(input.KeyUp),
		input.DispatchMouseEvent(input.MouseMoved, x+panX, y+panY).WithButtons(1),
		input.DispatchMouseEvent(input.MouseReleased, x+panX, y+panY).WithButton(input.Left).WithClickCount(1),
		chromedp.Poll(fmt.Sprintf(`document.querySelector('%s').getBoundingClientRect().x > %f`, wideCard, beforeDrag.X+panX-1), nil),
		cardPosition(wideCard, &wideAfterPan),
		cardPosition(longCard, &longAfterPan),
	)
	if !approximately(wideAfterPan.X-beforeDrag.X, panX) || !approximately(wideAfterPan.Y-beforeDrag.Y, panY) || !approximately(wideAfterPan.Width, beforeDrag.Width) ||
		!approximately(longAfterPan.X-longBeforePan.X, panX) || !approximately(longAfterPan.Y-longBeforePan.Y, panY) || !approximately(longAfterPan.Width, longBeforePan.Width) {
		t.Fatalf("Space pan moved wide image from %+v to %+v and long image from %+v to %+v", beforeDrag, wideAfterPan, longBeforePan, longAfterPan)
	}
	beforeDrag = wideAfterPan
	x, y = beforeDrag.X+beforeDrag.Width/2, beforeDrag.Y+beforeDrag.Height/2
	longSelected := chromedp.Poll(fmt.Sprintf(`document.querySelector('%s').getAttribute('aria-pressed') === 'true' &&
		document.querySelector('%s').getAttribute('aria-pressed') === 'false' && !new URLSearchParams(location.search).has('preview')`, longCard, wideCard), nil)
	run("keep the selection and preview unchanged on Space clicks",
		chromedp.Focus(wideCard, chromedp.ByQuery),
		spaceKey(input.KeyRawDown),
		chromedp.MouseClickXY(x, y),
		longSelected,
		chromedp.MouseClickXY(x, y, chromedp.ClickCount(2)),
		spaceKey(input.KeyUp),
		longSelected,
	)
	var longAfterDrag position
	run("drag just one card after releasing Space",
		input.DispatchMouseEvent(input.MousePressed, x, y).WithButton(input.Left).WithButtons(1).WithClickCount(1),
		input.DispatchMouseEvent(input.MouseMoved, x+46, y+32).WithButtons(1),
		input.DispatchMouseEvent(input.MouseReleased, x+46, y+32).WithButton(input.Left).WithClickCount(1),
		chromedp.Poll(fmt.Sprintf(`document.querySelector('%s').getBoundingClientRect().x > %f`, wideCard, beforeDrag.X+40), nil),
		cardPosition(wideCard, &afterDrag),
		cardPosition(longCard, &longAfterDrag),
	)
	if !approximately(afterDrag.X-beforeDrag.X, 46) || !approximately(afterDrag.Y-beforeDrag.Y, 32) {
		t.Fatalf("dragged card moved from %+v to %+v", beforeDrag, afterDrag)
	}
	if longAfterDrag != longAfterPan {
		t.Fatalf("dragging a single card also moved the long image from %+v to %+v", longAfterPan, longAfterDrag)
	}
	run("double-click the moved card",
		chromedp.Click(wideCard, chromedp.ByQuery),
		chromedp.DoubleClick(wideCard, chromedp.ByQuery),
		chromedp.WaitVisible(canvasPhotoView+` img[src="/files/wide.png"]`, chromedp.ByQuery),
		chromedp.WaitNotPresent(`.preview-sheet`, chromedp.ByQuery),
		chromedp.Click(closeCanvasPhotoView, chromedp.ByQuery),
		chromedp.WaitNotPresent(canvasPhotoView, chromedp.ByQuery),
		chromedp.Poll(fmt.Sprintf(`document.activeElement.matches('%s')`, wideCard), nil),
		cardPosition(wideCard, &afterDrag),
	)
	if !approximately(afterDrag.X, beforeDrag.X+46) || !approximately(afterDrag.Width, beforeDrag.Width) {
		t.Fatalf("preview changed the canvas geometry from %+v to %+v", beforeDrag, afterDrag)
	}
	run("restore ordinary selection after the window loses focus before Space keyup",
		spaceKey(input.KeyRawDown),
		chromedp.Evaluate(`window.dispatchEvent(new Event('blur'))`, nil),
		chromedp.Click(longCard, chromedp.ByQuery),
		spaceKey(input.KeyUp),
		longSelected,
	)
	run("fit the matching cards",
		chromedp.SendKeys(`input[aria-label="Search current folder"]`, "wide ", chromedp.ByQuery),
		chromedp.Poll(`document.querySelector('input[aria-label="Search current folder"]').value === 'wide '`, nil),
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
	assertRecursiveImageCanvas(run, pageURL)
	assertCanvasContextMenu(t, run, pageURL, root)
}

func assertCanvasContextMenu(t *testing.T, run func(string, ...chromedp.Action), pageURL, root string) {
	t.Helper()
	const (
		firstPath  = "designs/version-a/same.png"
		secondPath = "designs/version-b/same.png"
		firstCard  = `button[data-image-path="` + firstPath + `"]`
		secondCard = `button[data-image-path="` + secondPath + `"]`
		firstMenu  = `[role="menu"][aria-label="Actions for ` + firstPath + `"]`
		secondMenu = `[role="menu"][aria-label="Actions for ` + secondPath + `"]`
		anyMenu    = `[role="menu"]`
		viewport   = `[aria-label="Canvas viewport"]`
		folderItem = `//*[@role="menuitem" and normalize-space()="Open in folder"]`
	)
	type bounds struct{ X, Y, Width, Height float64 }
	var first, second, surface, beforePreview, afterPreview bounds
	measure := func(selector string, result *bounds) chromedp.Action {
		return chromedp.Evaluate(fmt.Sprintf(`document.querySelector(%q).getBoundingClientRect().toJSON()`, selector), result)
	}
	rightClick := func(x, y float64) chromedp.Action {
		return chromedp.MouseClickXY(x, y, chromedp.ButtonType(input.Right))
	}
	menuItem := func(label string) chromedp.Action {
		return chromedp.Click(fmt.Sprintf(`//*[@role="menuitem" and normalize-space()=%q]`, label), chromedp.BySearch)
	}
	clipboardEquals := func(want string) chromedp.Action {
		return chromedp.ActionFunc(func(ctx context.Context) error {
			var got string
			err := chromedp.Evaluate(`navigator.clipboard.readText()`, &got, func(params *runtime.EvaluateParams) *runtime.EvaluateParams {
				return params.WithAwaitPromise(true)
			}).Do(ctx)
			if err != nil {
				return err
			}
			if got != want {
				return fmt.Errorf("clipboard = %q, want %q", got, want)
			}
			return nil
		})
	}
	copied := func() chromedp.Action {
		return chromedp.Poll(`document.querySelector('.toast span')?.textContent === 'Copied to clipboard'`, nil)
	}
	run("prepare the recursive Canvas for context menu actions",
		emulation.SetTouchEmulationEnabled(false),
		emulation.SetDeviceMetricsOverride(1280, 800, 1, false),
		chromedp.ActionFunc(func(ctx context.Context) error {
			executor := cdp.WithExecutor(ctx, chromedp.FromContext(ctx).Browser)
			for _, name := range []string{"clipboard-read", "clipboard-write"} {
				if err := browser.SetPermission(&browser.PermissionDescriptor{Name: name}, browser.PermissionSettingGranted).WithOrigin(pageURL).Do(executor); err != nil {
					return err
				}
			}
			return nil
		}),
		chromedp.Navigate(pageURL+"/browse/designs?view=canvas&recursive=1"),
		chromedp.WaitVisible(firstCard+` img`, chromedp.ByQuery),
		chromedp.WaitVisible(secondCard+` img`, chromedp.ByQuery),
		measure(firstCard, &first),
		measure(secondCard, &second),
		measure(viewport, &surface),
	)
	blankX, blankY := surface.X+8, surface.Y+8
	firstX, firstY := first.X+first.Width/2, first.Y+first.Height/2
	secondX, secondY := second.X+second.Width/2, second.Y+second.Height/2
	run("leave the image menu closed on blank canvas",
		rightClick(blankX, blankY),
		chromedp.WaitNotPresent(anyMenu, chromedp.ByQuery),
	)
	run("dismiss a card context menu with Escape",
		rightClick(firstX, firstY),
		chromedp.WaitVisible(firstMenu, chromedp.ByQuery),
		chromedp.KeyEvent(kb.Escape),
		chromedp.WaitNotPresent(anyMenu, chromedp.ByQuery),
		chromedp.Poll(fmt.Sprintf(`document.activeElement.matches(%q)`, firstCard), nil),
	)
	run("copy the first nested image's filename",
		rightClick(firstX, firstY),
		chromedp.WaitVisible(firstMenu, chromedp.ByQuery),
		chromedp.WaitNotPresent(`//*[@role="menuitem" and normalize-space()="Copy absolute path"]`, chromedp.BySearch),
		menuItem("Copy filename"),
		chromedp.WaitNotPresent(anyMenu, chromedp.ByQuery),
		copied(),
		clipboardEquals("same.png"),
	)
	run("select the first image in the file manager",
		rightClick(firstX, firstY),
		chromedp.WaitVisible(firstMenu, chromedp.ByQuery),
		chromedp.Click(folderItem, chromedp.BySearch),
		chromedp.WaitNotPresent(anyMenu, chromedp.ByQuery),
		waitForCanvasReveal(1),
		chromedp.WaitNotPresent(canvasPhotoView, chromedp.ByQuery),
	)
	run("open the second nested image from its canvas outline",
		input.DispatchMouseEvent(input.MouseMoved, blankX, blankY),
		chromedp.ActionFunc(func(ctx context.Context) error {
			for range 40 {
				if err := input.DispatchMouseEvent(input.MouseWheel, secondX, secondY).WithDeltaY(100).Do(ctx); err != nil {
					return err
				}
			}
			return nil
		}),
		chromedp.WaitNotPresent(secondCard, chromedp.ByQuery),
		rightClick(secondX, secondY),
		chromedp.WaitVisible(secondMenu, chromedp.ByQuery),
		chromedp.WaitVisible(secondCard+`.canvas-card-tiny`, chromedp.ByQuery),
		measure(secondCard, &beforePreview),
		menuItem("Open"),
		chromedp.WaitVisible(canvasPhotoView+` img[src="/files/`+secondPath+`"]`, chromedp.ByQuery),
		chromedp.WaitNotPresent(`.preview-sheet`, chromedp.ByQuery),
		chromedp.Click(closeCanvasPhotoView, chromedp.ByQuery),
		chromedp.WaitNotPresent(canvasPhotoView, chromedp.ByQuery),
		chromedp.Poll(fmt.Sprintf(`document.activeElement.matches(%q)`, secondCard), nil),
		measure(secondCard, &afterPreview),
	)
	if beforePreview != afterPreview {
		t.Fatalf("right-click preview changed image geometry from %+v to %+v", beforePreview, afterPreview)
	}
	run("select the second image in the file manager",
		rightClick(secondX, secondY),
		chromedp.WaitVisible(secondMenu, chromedp.ByQuery),
		chromedp.Click(folderItem, chromedp.BySearch),
		chromedp.WaitNotPresent(anyMenu, chromedp.ByQuery),
		waitForCanvasReveal(2),
		chromedp.WaitNotPresent(canvasPhotoView, chromedp.ByQuery),
	)
	revealed, err := os.ReadFile(filepath.Join(filepath.Dir(root), revealedImagesLog))
	if err != nil {
		t.Fatal(err)
	}
	resolvedRoot, err := filepath.EvalSymlinks(root)
	if err != nil {
		t.Fatal(err)
	}
	var wantRevealed string
	for _, path := range []string{firstPath, secondPath} {
		target := filepath.Join(resolvedRoot, filepath.FromSlash(path))
		if goruntime.GOOS == "linux" {
			uri := url.URL{Scheme: "file", Path: target}
			target = fmt.Sprintf("[%q]", uri.String())
		}
		wantRevealed += target + "\n"
	}
	if string(revealed) != wantRevealed {
		t.Fatalf("revealed images = %q, want %q", revealed, wantRevealed)
	}
	run("copy the second image's root-relative path without the Clipboard API",
		chromedp.Evaluate(`Object.defineProperty(navigator, 'clipboard', { configurable: true, value: undefined })`, nil),
		rightClick(secondX, secondY),
		chromedp.WaitVisible(secondMenu, chromedp.ByQuery),
		menuItem("Copy relative path"),
		chromedp.WaitNotPresent(anyMenu, chromedp.ByQuery),
		copied(),
		chromedp.Evaluate(`delete navigator.clipboard`, nil),
		clipboardEquals(secondPath),
	)
	run("show a message when copying fails",
		chromedp.Evaluate(`Object.defineProperty(navigator, 'clipboard', { configurable: true, value: undefined }); document.execCommand = () => false`, nil),
		rightClick(secondX, secondY),
		chromedp.WaitVisible(secondMenu, chromedp.ByQuery),
		menuItem("Copy filename"),
		chromedp.WaitNotPresent(anyMenu, chromedp.ByQuery),
		chromedp.Poll(`document.querySelector('.toast span')?.textContent === 'Could not copy to clipboard'`, nil),
	)
	if err := os.Remove(filepath.Join(root, filepath.FromSlash(secondPath))); err != nil {
		t.Fatal(err)
	}
	run("show a message when the image is gone before selecting it in the file manager",
		rightClick(secondX, secondY),
		chromedp.WaitVisible(secondMenu, chromedp.ByQuery),
		chromedp.Click(folderItem, chromedp.BySearch),
		chromedp.Poll(`document.querySelector('.toast span')?.textContent === 'Path does not exist'`, nil),
	)
	nonlocalURL, err := url.Parse(pageURL)
	if err != nil {
		t.Fatal(err)
	}
	nonlocalURL.Host = nonlocalFSHost + ":" + nonlocalURL.Port()
	nonlocalURL.Path = "/browse/designs"
	nonlocalURL.RawQuery = "view=canvas&recursive=1"
	run("hide the folder action on a nonlocal page",
		chromedp.Navigate(nonlocalURL.String()),
		chromedp.WaitVisible(firstCard+` img`, chromedp.ByQuery),
		measure(firstCard, &first),
	)
	run("use the ordinary image actions on a nonlocal page",
		rightClick(first.X+first.Width/2, first.Y+first.Height/2),
		chromedp.WaitVisible(firstMenu, chromedp.ByQuery),
		chromedp.WaitNotPresent(folderItem, chromedp.BySearch),
		menuItem("Open"),
		chromedp.WaitVisible(canvasPhotoView+` img[src="/files/`+firstPath+`"]`, chromedp.ByQuery),
	)
}

func waitForCanvasReveal(count int) chromedp.Action {
	return chromedp.Poll(fmt.Sprintf(`performance.getEntriesByType('resource').filter(entry =>
		new URL(entry.name).pathname === '/api/open-containing-folder' && entry.responseStatus === 204
	).length === %d`, count), nil)
}

func assertRecursiveImageCanvas(run func(string, ...chromedp.Action), pageURL string) {
	const (
		canvas     = `[aria-label="Image canvas"]`
		scope      = `button[aria-label="Include subfolders"]`
		scopeOff   = scope + `[aria-pressed="false"]`
		scopeOn    = scope + `[aria-pressed="true"]`
		tooltip    = `[role="tooltip"]`
		firstCard  = canvas + ` button[data-image-path="designs/version-a/same.png"]`
		secondCard = canvas + ` button[data-image-path="designs/version-b/same.png"]`
		search     = `input[aria-label="Search folder and subfolders"]`
	)
	var scopeCenter struct{ X, Y float64 }
	run("offer recursive Canvas from an empty folder",
		emulation.SetTouchEmulationEnabled(false),
		emulation.SetDeviceMetricsOverride(1280, 800, 1, false),
		chromedp.Navigate(pageURL+"/browse/designs?view=canvas"),
		chromedp.WaitVisible(scopeOff, chromedp.ByQuery),
		chromedp.Evaluate(fmt.Sprintf(`(() => {
			const rect = document.querySelector('%s').getBoundingClientRect();
			return {x: rect.x + rect.width / 2, y: rect.y + rect.height / 2};
		})()`, scope), &scopeCenter),
		chromedp.Poll(fmt.Sprintf(`document.querySelector('%s').textContent.trim() === ''`, scope), nil),
		chromedp.Poll(`document.querySelector('[aria-label="Image canvas"]')?.textContent.trim() === 'No images in this folder'`, nil),
		chromedp.Evaluate(`(() => {
			const fetch = window.fetch.bind(window);
			const scan = window.canvasScanTest = { requests: 0, aborted: false };
			window.fetch = (url, options) => {
				if (new URL(url, location.href).pathname !== '/api/canvas/images') return fetch(url, options);
				scan.requests++;
				if (scan.requests === 1) {
					options.signal.addEventListener('abort', () => { scan.aborted = true; }, { once: true });
					return new Promise(resolve => {
						scan.release = () => resolve(new Response(JSON.stringify({ version: 1, path: 'designs', entries: [], skippedDirectories: 17 })));
					});
				}
				if (scan.requests === 2) {
					return Promise.resolve(new Response(JSON.stringify({ error: { message: 'Test scan unavailable' } }), { status: 503 }));
				}
				return fetch(url, options);
			};
		})()`, nil),
	)
	scopeTooltip := chromedp.Poll(fmt.Sprintf(`(() => {
		const description = document.querySelector('%s').getAttribute('aria-describedby');
		const tooltip = document.getElementById(description);
		return tooltip?.matches('%s') && tooltip.textContent === 'Include subfolders';
	})()`, scope, tooltip), nil)
	run("show the Include subfolders tooltip on hover",
		input.DispatchMouseEvent(input.MouseMoved, scopeCenter.X, scopeCenter.Y),
		scopeTooltip,
		chromedp.KeyEvent(kb.Escape),
		chromedp.WaitNotPresent(tooltip, chromedp.ByQuery),
	)
	run("show the Include subfolders tooltip on focus",
		chromedp.Focus(scopeOff, chromedp.ByQuery),
		scopeTooltip,
	)
	run("cancel a pending scan when the toggle is turned off",
		chromedp.Focus(scopeOff, chromedp.ByQuery),
		chromedp.KeyEvent(" "),
		chromedp.WaitVisible(scopeOn, chromedp.ByQuery),
		chromedp.Poll(`window.canvasScanTest.requests === 1 && document.querySelector('[aria-label="Image canvas"]')?.textContent.includes('Scanning subfolders')`, nil),
		chromedp.Click(scopeOn, chromedp.ByQuery),
		chromedp.WaitVisible(scopeOff, chromedp.ByQuery),
		chromedp.Poll(`window.canvasScanTest.aborted`, nil),
	)
	run("retry a failed scan and ignore a late result from the previous scope",
		chromedp.Click(scopeOff, chromedp.ByQuery),
		chromedp.Poll(`document.querySelector('[aria-label="Image canvas"] [role="alert"]')?.textContent === 'Test scan unavailable'`, nil),
		chromedp.Evaluate(`window.canvasScanTest.release()`, nil),
		chromedp.Click(canvas+` button`, chromedp.ByQuery),
		chromedp.WaitVisible(firstCard+` img`, chromedp.ByQuery),
		chromedp.WaitVisible(secondCard+` img`, chromedp.ByQuery),
		chromedp.Poll(`new URLSearchParams(location.search).get('recursive') === '1'`, nil),
	)
	run("identify same-name cards and match only filenames in search",
		chromedp.Poll(fmt.Sprintf(`document.querySelector('%s').getAttribute('aria-label') === 'same.png in version-a' && document.querySelector('%s').getAttribute('aria-label') === 'same.png in version-b'`, firstCard, secondCard), nil),
		chromedp.SendKeys(search, "version-a", chromedp.ByQuery),
		chromedp.Poll(`document.querySelector('[aria-label="Image canvas"]')?.textContent.includes('No images match your search')`, nil),
		chromedp.Click(`button[aria-label="Clear search"]`, chromedp.ByQuery),
		chromedp.SendKeys(search, "same", chromedp.ByQuery),
		chromedp.WaitVisible(firstCard, chromedp.ByQuery),
		chromedp.WaitVisible(secondCard, chromedp.ByQuery),
	)
	for _, version := range []string{"version-a", "version-b"} {
		directory := "designs/" + version
		path := directory + "/same.png"
		card := fmt.Sprintf(`%s button[data-image-path="%s"]`, canvas, path)
		run("open and locate nested "+path,
			chromedp.Focus(card, chromedp.ByQuery),
			chromedp.KeyEvent(kb.Enter),
			chromedp.WaitVisible(fmt.Sprintf(`%s img[src="/files/%s"]`, canvasPhotoView, path), chromedp.ByQuery),
			chromedp.WaitNotPresent(`.preview-sheet`, chromedp.ByQuery),
			chromedp.Poll(fmt.Sprintf(`location.pathname === '/browse/designs' && new URLSearchParams(location.search).get('preview') === '%s'`, path), nil),
			chromedp.Click(closeCanvasPhotoView, chromedp.ByQuery),
			chromedp.Poll(fmt.Sprintf(`document.activeElement.matches('%s')`, card), nil),
			chromedp.Click(`button[aria-label="Locate in list"]`, chromedp.ByQuery),
			chromedp.Poll(fmt.Sprintf(`location.pathname === '/browse/%s' && location.search === '?view=list' && document.activeElement.matches('[role="option"][aria-selected="true"][data-entry-path="%s"]')`, directory, path), nil),
			chromedp.Poll(`document.querySelector('input[aria-label="Search current folder"]').value === ''`, nil),
			chromedp.NavigateBack(),
			chromedp.WaitVisible(scopeOn, chromedp.ByQuery),
			chromedp.WaitVisible(card, chromedp.ByQuery),
		)
	}
	run("restore recursive scope with browser history and when changing folders",
		chromedp.NavigateForward(),
		chromedp.Poll(`location.pathname === '/browse/designs/version-b' && location.search === '?view=list'`, nil),
		chromedp.NavigateBack(),
		chromedp.WaitVisible(scopeOn, chromedp.ByQuery),
		chromedp.Click(`.tree-label[title="version-a"]`, chromedp.ByQuery),
		chromedp.Poll(`location.pathname === '/browse/designs/version-a' && new URLSearchParams(location.search).get('recursive') === '1'`, nil),
		chromedp.WaitVisible(firstCard, chromedp.ByQuery),
		chromedp.WaitNotPresent(secondCard, chromedp.ByQuery),
	)
	const original = canvasPhotoView + ` img[src="/files/designs/version-b/same.png"]`
	run("open and reload a direct recursive preview link",
		chromedp.Navigate(pageURL+"/browse/designs?view=canvas&recursive=1&preview=designs%2Fversion-b%2Fsame.png"),
		chromedp.WaitVisible(original, chromedp.ByQuery),
		chromedp.Reload(),
		chromedp.WaitVisible(original, chromedp.ByQuery),
		chromedp.WaitNotPresent(`.preview-sheet`, chromedp.ByQuery),
		chromedp.Click(closeCanvasPhotoView, chromedp.ByQuery),
		chromedp.WaitNotPresent(`[role="dialog"]`, chromedp.ByQuery),
	)
	run("switch off recursive scope with Space while a canvas is mounted",
		chromedp.Focus(scopeOn, chromedp.ByQuery),
		chromedp.KeyEvent(" "),
		chromedp.WaitVisible(scopeOff, chromedp.ByQuery),
		chromedp.Poll(`location.search === '?view=canvas' && document.querySelector('[aria-label="Image canvas"]')?.textContent.trim() === 'No images in this folder'`, nil),
		chromedp.KeyEvent(" "),
		chromedp.WaitVisible(scopeOn, chromedp.ByQuery),
		chromedp.WaitVisible(firstCard, chromedp.ByQuery),
	)
	run("change scope on a narrow touch viewport",
		emulation.SetDeviceMetricsOverride(390, 844, 1, true),
		emulation.SetTouchEmulationEnabled(true).WithMaxTouchPoints(2),
		chromedp.Click(scopeOn, chromedp.ByQuery),
		chromedp.WaitVisible(scopeOff, chromedp.ByQuery),
		chromedp.Poll(`location.search === '?view=canvas' && document.querySelector('[aria-label="Image canvas"]')?.textContent.trim() === 'No images in this folder'`, nil),
		chromedp.Click(scopeOff, chromedp.ByQuery),
		chromedp.WaitVisible(scopeOn, chromedp.ByQuery),
		chromedp.WaitVisible(firstCard, chromedp.ByQuery),
		chromedp.WaitVisible(secondCard, chromedp.ByQuery),
	)
	const viewOriginal = `button[aria-label="View original"]`
	run("open a nested original from the canvas toolbar on mobile",
		chromedp.Click(secondCard, chromedp.ByQuery),
		chromedp.Click(viewOriginal, chromedp.ByQuery),
		chromedp.WaitVisible(original, chromedp.ByQuery),
		chromedp.WaitNotPresent(`.preview-sheet`, chromedp.ByQuery),
		chromedp.Click(closeCanvasPhotoView, chromedp.ByQuery),
		chromedp.Poll(fmt.Sprintf(`document.activeElement.matches('%s')`, viewOriginal), nil),
	)
}
