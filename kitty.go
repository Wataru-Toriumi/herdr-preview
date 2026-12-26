package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"fmt"
	"io"
	"math"
	"os"

	"github.com/chromedp/chromedp"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// Kitty places the image at the cursor. Preserve tcell's cursor position and
// transmit at most 4096 base64 characters per graphics command.
func kittyFrame(id int, rect imageRect, png []byte) []byte {
	var buf bytes.Buffer
	fmt.Fprintf(&buf, "\x1b7\x1b[%d;%dH\x1b_Ga=T,f=100,i=%d,p=1,c=%d,r=%d,C=1,q=2,",
		rect.y+1, rect.x+1, id, rect.cols, rect.rows)
	data := base64.StdEncoding.EncodeToString(png)
	for len(data) > 4096 {
		buf.WriteString("m=1;")
		buf.WriteString(data[:4096])
		buf.WriteString("\x1b\\\x1b_Gq=2,")
		data = data[4096:]
	}
	buf.WriteString("m=0;")
	buf.WriteString(data)
	buf.WriteString("\x1b\\\x1b8")
	return buf.Bytes()
}

type imageRect struct {
	x, y, cols, rows int
}

type inlinePreview struct {
	enabled   bool
	tty       io.Writer
	rect      imageRect
	visible   bool
	request   viewport
	maxOffset int
	session   *imageSession
}

func (p *inlinePreview) clear() {
	if p.visible {
		fmt.Fprintf(p.tty, "\x1b_Ga=d,d=I,i=%d,q=2;\x1b\\", os.Getpid())
		p.visible = false
	}
}

func (p *inlinePreview) reset() {
	p.clear()
	if p.session != nil {
		p.session.cancel()
		<-p.session.done
		p.session = nil
	}
	p.request = viewport{}
	p.maxOffset = 0
}

func (p *inlinePreview) scroll(delta int) {
	p.request.offset = max(0, min(p.maxOffset, p.request.offset+delta))
}

func (p *inlinePreview) handleKey(event *tcell.EventKey) bool {
	switch event.Key() {
	case tcell.KeyUp:
		p.scroll(-40)
	case tcell.KeyDown:
		p.scroll(40)
	case tcell.KeyPgUp:
		p.scroll(-p.request.height)
	case tcell.KeyPgDn:
		p.scroll(p.request.height)
	case tcell.KeyHome:
		p.request.offset = 0
	case tcell.KeyEnd:
		p.request.offset = p.maxOffset
	default:
		return false
	}
	return true
}

// Called on the tview thread after layout. Keep the text underneath so the
// document stays readable on hosts that ignore Kitty graphics commands.
func (p *inlinePreview) draw(screen tcell.Screen, view *documentView, path string, app *tview.Application, status func(error)) {
	if !p.enabled || view.doc == (document{}) {
		return
	}
	tty, ok := screen.Tty()
	if !ok {
		return
	}
	p.tty = tty
	x, y, cols, rows := view.GetInnerRect()
	rect := imageRect{x, y, cols, rows}
	if rect != p.rect {
		p.clear()
		p.rect = rect
		if p.session != nil {
			p.session.last = viewport{}
		}
	}
	if cols <= 0 || rows <= 0 {
		p.request.width = 0
		return
	}
	// Use the terminal's cell aspect ratio, including on HiDPI displays.
	cellHeight := 20
	if size, err := tty.WindowSize(); err == nil && size.Width > 0 && size.Height > 0 {
		if w, h := size.CellDimensions(); w > 0 && h > 0 {
			cellHeight = max(10, min(40, 10*h/w))
		}
	}
	// Keep the aspect ratio when limiting very large screenshots.
	scale := min(1.0, 2560.0/float64(cols*10), 1600.0/float64(rows*cellHeight))
	p.request.width = max(1, int(math.Round(float64(cols*10)*scale)))
	p.request.height = max(1, int(math.Round(float64(rows*cellHeight)*scale)))
	if p.session == nil {
		p.start(path, view.doc, app, status)
	}
	s := p.session
	if p.request == s.last {
		return
	}
	s.last = p.request
	// Discard queued intermediate sizes/scroll positions while Chrome is busy.
	select {
	case <-s.requests:
	default:
	}
	s.requests <- p.request
}

func (p *inlinePreview) start(path string, doc document, app *tview.Application, status func(error)) {
	ctx, cancel := context.WithCancel(context.Background())
	s := &imageSession{cancel: cancel, requests: make(chan viewport, 1), done: make(chan struct{})}
	p.session = s
	go s.run(ctx, path, doc, func(v viewport, result frame, err error) {
		app.QueueUpdateDraw(func() {
			// A different file or a newer viewport may already be selected.
			if p.session != s || (err == nil && p.request != v) {
				return
			}
			if err == nil {
				p.maxOffset = result.maxOffset
				p.request.offset = min(p.request.offset, p.maxOffset)
				s.last = p.request
				p.clear()
				_, err = p.tty.Write(kittyFrame(os.Getpid(), p.rect, result.png))
				p.visible = err == nil
			}
			if err != nil {
				p.reset()
				p.enabled = false
			}
			status(err)
		})
	})
}

type imageSession struct {
	cancel   context.CancelFunc
	done     chan struct{}
	requests chan viewport
	last     viewport
}

func (s *imageSession) run(ctx context.Context, path string, doc document, deliver func(viewport, frame, error)) {
	defer close(s.done)
	browser, stop := chromedp.NewContext(ctx)
	defer stop()
	if err := chromedp.Run(browser); err != nil {
		if ctx.Err() == nil {
			go deliver(viewport{}, frame{}, fmt.Errorf("Chrome / Chromium を確認してください (%w)", err))
		}
		return
	}
	if err := loadPreview(browser, path, doc); err != nil {
		if ctx.Err() == nil {
			go deliver(viewport{}, frame{}, err)
		}
		return
	}
	for {
		select {
		case <-ctx.Done():
			return
		case v := <-s.requests:
			result, err := capturePage(browser, v)
			if ctx.Err() != nil {
				return
			}
			// Never block browser cleanup on the tview event loop.
			go deliver(v, result, err)
			if err != nil {
				return
			}
		}
	}
}
