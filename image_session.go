package main

import (
	"context"
	"fmt"

	"github.com/chromedp/chromedp"

	"github.com/Wataru-Toriumi/herdr-preview/internal/document"
)

// One headless Chrome tab serves all viewport requests for a document.
type imageSession struct {
	cancel   context.CancelFunc
	done     chan struct{}
	requests chan viewport
}

type imageResult struct {
	session *imageSession
	view    viewport
	frame   frame
	err     error
}

func startImageSession(path string, doc document.Content, deliver func(imageResult)) *imageSession {
	ctx, cancel := context.WithCancel(context.Background())
	s := &imageSession{cancel: cancel, requests: make(chan viewport, 1), done: make(chan struct{})}
	go s.run(ctx, path, doc, deliver)
	return s
}

func (s *imageSession) stop() {
	s.cancel()
	<-s.done
}

// The UI is the only sender. Replace any pending request while Chrome is busy.
func (s *imageSession) request(v viewport) {
	select {
	case <-s.requests:
	default:
	}
	s.requests <- v
}

func (s *imageSession) run(ctx context.Context, path string, doc document.Content, deliver func(imageResult)) {
	defer close(s.done)
	// stop waits on this goroutine from the UI thread, so never wait for
	// the UI to accept a result before releasing Chrome.
	send := func(v viewport, f frame, err error) {
		if ctx.Err() == nil {
			go deliver(imageResult{session: s, view: v, frame: f, err: err})
		}
	}
	browser, stop := chromedp.NewContext(ctx)
	defer stop()
	if err := chromedp.Run(browser); err != nil {
		send(viewport{}, frame{}, fmt.Errorf("Chrome / Chromium を確認してください (%w)", err))
		return
	}
	if err := loadPreview(browser, path, doc); err != nil {
		send(viewport{}, frame{}, err)
		return
	}
	for {
		select {
		case <-ctx.Done():
			return
		case v := <-s.requests:
			result, err := capturePage(browser, v)
			send(v, result, err)
			if err != nil || ctx.Err() != nil {
				return
			}
		}
	}
}
