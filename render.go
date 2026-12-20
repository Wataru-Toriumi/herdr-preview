package main

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/chromedp/cdproto/emulation"
	"github.com/chromedp/cdproto/network"
	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/cdproto/runtime"
	"github.com/chromedp/chromedp"
)

//go:embed webview/prepare.js
var prepareDocument string

//go:embed webview/mermaid.js
var drawDiagrams string

func mermaidBundle() ([]byte, error) {
	exe, err := os.Executable()
	if err != nil {
		return nil, err
	}
	dir := filepath.Join(filepath.Dir(exe), "webview")
	for _, name := range []string{"node_modules/mermaid/dist/mermaid.min.js", ".venv/mermaid.min.js"} {
		data, err := os.ReadFile(filepath.Join(dir, name))
		if err == nil {
			return data, nil
		}
	}
	return nil, errors.New("Mermaid のセットアップが必要です（README 参照）")
}

func preparePage(ctx context.Context) error {
	var found bool
	err := chromedp.Evaluate(prepareDocument+"("+strconv.Quote(documentCSS)+")", &found).Do(ctx)
	if err != nil || !found {
		return err
	}
	bundle, err := mermaidBundle()
	if err != nil {
		return err
	}
	frame, err := page.GetFrameTree().Do(ctx)
	if err != nil {
		return err
	}
	world, err := page.CreateIsolatedWorld(frame.Frame.ID).Do(ctx)
	if err != nil {
		return err
	}
	return chromedp.Evaluate(string(bundle)+"\n"+drawDiagrams, nil, func(p *runtime.EvaluateParams) *runtime.EvaluateParams {
		return p.WithContextID(world).WithAwaitPromise(true)
	}).Do(ctx)
}

type viewport struct {
	width, height int
	offset        int
}

type frame struct {
	png       []byte
	maxOffset int
}

// Load once per document. Later requests only resize and scroll the viewport,
// keeping memory bounded even for very long documents.
func capturePage(ctx context.Context, source string, v viewport, first bool) (frame, error) {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	actions := chromedp.Tasks{
		emulation.SetDeviceMetricsOverride(int64(v.width), int64(v.height), 1, false),
	}
	if first {
		target := url.URL{Scheme: "file", Path: source}
		actions = append(actions,
			emulation.SetScriptExecutionDisabled(true),
			network.SetBlockedURLs([]string{"http://*", "https://*", "ws://*", "wss://*", "ftp://*"}),
			chromedp.Navigate(target.String()),
			chromedp.ActionFunc(preparePage),
		)
	}
	var result frame
	actions = append(actions,
		chromedp.Evaluate(fmt.Sprintf(`window.scrollTo({top:%d,behavior:"instant"}); Math.max(0, document.scrollingElement.scrollHeight - innerHeight)`, v.offset), &result.maxOffset),
		chromedp.CaptureScreenshot(&result.png),
	)
	err := chromedp.Run(ctx, actions)
	return result, err
}
