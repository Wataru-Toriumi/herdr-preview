package main

import (
	"context"
	"fmt"

	"github.com/chromedp/cdproto/target"
	"github.com/chromedp/chromedp"

	"github.com/Wataru-Toriumi/herdr-preview/internal/document"
)

func openWebView(ctx context.Context, path string) error {
	doc, err := document.Read(path)
	if err != nil {
		return err
	}
	browser, stop := newAppBrowser(ctx)
	defer stop()
	if err := chromedp.Run(browser); err != nil {
		return fmt.Errorf("別ウィンドウを開けません。Chrome / Chromium と GUI 環境を確認してください (%w)", err)
	}
	return showWindow(browser, path, doc)
}

// chromedp creates and removes a private profile for this window.
func newAppBrowser(ctx context.Context) (context.Context, context.CancelFunc) {
	opts := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.Flag("headless", false),
		chromedp.Flag("hide-scrollbars", false),
		chromedp.Flag("enable-automation", false),
		chromedp.Flag("disable-popup-blocking", false),
		// about:blank can open a regular tab instead of a standalone window.
		chromedp.Flag("app", "data:text/html,"),
		chromedp.WindowSize(1040, 760),
	)
	allocator, release := chromedp.NewExecAllocator(ctx, opts...)
	browser, stop := chromedp.NewContext(allocator)
	return browser, func() {
		stop()
		release()
	}
}

func showWindow(ctx context.Context, path string, doc document.Content) error {
	window, closed := context.WithCancel(ctx)
	defer closed()
	tab := chromedp.FromContext(ctx).Target
	chromedp.ListenBrowser(window, func(ev any) {
		if e, ok := ev.(*target.EventTargetDestroyed); ok && e.TargetID == tab.TargetID {
			closed()
		}
	})
	if err := loadPreview(window, path, doc); err != nil && window.Err() == nil {
		return fmt.Errorf("プレビューの読み込みに失敗しました (%w)", err)
	}
	<-window.Done()
	return nil
}

// Each plugin instance owns one optional window.
type webViewWindow struct {
	cancel context.CancelFunc
	done   <-chan struct{}
}

func (w *webViewWindow) close() {
	if w.cancel != nil {
		w.cancel()
		<-w.done
		w.cancel = nil
	}
}

func (w *webViewWindow) open(path string, onError func(error)) {
	w.close()
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	w.cancel, w.done = cancel, done
	go func() {
		err := openWebView(ctx, path)
		close(done)
		if err != nil && ctx.Err() == nil {
			onError(err)
		}
	}()
}
