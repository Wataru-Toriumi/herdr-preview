package main

import (
	"context"
	"encoding/base64"
	"math"
	"net/url"
	"time"

	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/cdproto/emulation"
	"github.com/chromedp/cdproto/fetch"
	"github.com/chromedp/cdproto/network"
	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/chromedp"

	"github.com/Wataru-Toriumi/herdr-preview/internal/document"
)

// Each preview owns a fresh tab. Supply the generated HTML at the original
// URL so relative stylesheets, images and <base> work without temporary files.
func loadPreview(ctx context.Context, path string, doc document.Content) error {
	data, err := previewHTML(path, doc)
	if err != nil {
		return err
	}
	tab := chromedp.FromContext(ctx).Target
	target := url.URL{Scheme: "file", Path: path}
	body := base64.StdEncoding.EncodeToString(data)
	chromedp.ListenTarget(ctx, func(ev any) {
		e, ok := ev.(*fetch.EventRequestPaused)
		if !ok {
			return
		}
		// Reject subsequent navigations, including frames and meta refreshes.
		var action chromedp.Action = fetch.FailRequest(e.RequestID, network.ErrorReasonAborted)
		if body != "" {
			action = fetch.FulfillRequest(e.RequestID, 200).WithBody(body).WithResponseHeaders([]*fetch.HeaderEntry{
				{Name: "Content-Type", Value: "text/html; charset=utf-8"},
				{Name: "Content-Security-Policy", Value: "default-src 'none'; style-src 'unsafe-inline' file: data:; img-src file: data:; font-src file: data:; media-src file: data:; form-action 'none'"},
			})
			body = ""
		}
		// Listeners run synchronously on the target event loop.
		go action.Do(cdp.WithExecutor(ctx, tab))
	})
	load, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	return chromedp.Run(load,
		emulation.SetScriptExecutionDisabled(true),
		network.SetBlockedURLs([]string{"http://*", "https://*", "ws://*", "wss://*", "ftp://*"}),
		fetch.Enable().WithPatterns([]*fetch.RequestPattern{{ResourceType: network.ResourceTypeDocument}}),
		chromedp.Navigate(target.String()),
	)
}

type viewport struct {
	width, height int
	offset        int
}

type frame struct {
	png       []byte
	maxOffset int
}

// Capture only the requested slice, even for a very long document.
func capturePage(ctx context.Context, v viewport) (frame, error) {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	var result frame
	err := chromedp.Run(ctx,
		emulation.SetDeviceMetricsOverride(int64(v.width), int64(v.height), 1, false),
		chromedp.ActionFunc(func(ctx context.Context) error {
			_, _, _, _, _, size, err := page.GetLayoutMetrics().Do(ctx)
			if err != nil {
				return err
			}
			result.maxOffset = max(0, int(math.Ceil(size.Height))-v.height)
			clip := &page.Viewport{
				Y:      float64(max(0, min(v.offset, result.maxOffset))),
				Width:  float64(v.width),
				Height: float64(v.height),
				Scale:  1,
			}
			result.png, err = page.CaptureScreenshot().WithClip(clip).WithCaptureBeyondViewport(true).Do(ctx)
			return err
		}),
	)
	return result, err
}
