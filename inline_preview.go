package main

import (
	"io"
	"math"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"

	"github.com/Wataru-Toriumi/herdr-preview/internal/kitty"
)

// Only the tview event loop updates the pane and writes to the terminal.
type inlinePreview struct {
	enabled     bool
	tty         io.Writer
	rect        kitty.Rect
	visible     bool
	request     viewport
	lastRequest viewport
	maxOffset   int
	session     *imageSession
}

func (p *inlinePreview) clear() {
	if p.visible {
		kitty.DeleteFrame(p.tty)
		p.visible = false
	}
}

func (p *inlinePreview) reset() {
	p.clear()
	if p.session != nil {
		p.session.stop()
		p.session = nil
	}
	p.request = viewport{}
	p.lastRequest = viewport{}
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
func (p *inlinePreview) draw(screen tcell.Screen, view *documentView, app *tview.Application, status func(error)) {
	if !p.enabled || !view.hasDocument() {
		return
	}
	tty, ok := screen.Tty()
	if !ok {
		return
	}
	p.tty = tty
	x, y, cols, rows := view.GetInnerRect()
	rect := kitty.Rect{X: x, Y: y, Cols: cols, Rows: rows}
	if rect != p.rect {
		p.clear()
		p.rect = rect
		p.lastRequest = viewport{}
	}
	if cols <= 0 || rows <= 0 {
		p.request.width = 0
		return
	}
	size, err := tty.WindowSize()
	if err != nil {
		size = tcell.WindowSize{}
	}
	p.request.width, p.request.height = pixelSize(cols, rows, size)
	if p.session == nil {
		p.session = startImageSession(view.path, view.doc, func(result imageResult) {
			app.QueueUpdateDraw(func() { p.apply(result, status) })
		})
	}
	if p.request != p.lastRequest {
		p.lastRequest = p.request
		p.session.request(p.request)
	}
}

// Use the terminal's cell aspect ratio, including on HiDPI displays.
func pixelSize(cols, rows int, size tcell.WindowSize) (int, int) {
	cellHeight := 20
	if size.Width > 0 && size.Height > 0 {
		if w, h := size.CellDimensions(); w > 0 && h > 0 {
			cellHeight = max(10, min(40, 10*h/w))
		}
	}
	// Keep the aspect ratio when limiting very large screenshots.
	width, height := float64(cols*10), float64(rows*cellHeight)
	scale := min(1.0, 2560/width, 1600/height)
	return max(1, int(math.Round(width*scale))), max(1, int(math.Round(height*scale)))
}

func (p *inlinePreview) apply(result imageResult, status func(error)) {
	// A failed session stops serving requests even if its viewport has changed.
	err := result.err
	if result.session != p.session || (err == nil && result.view != p.request) {
		return
	}
	if err == nil {
		p.maxOffset = result.frame.maxOffset
		p.request.offset = min(p.request.offset, p.maxOffset)
		p.lastRequest = p.request
		p.clear()
		err = kitty.WriteFrame(p.tty, p.rect, result.frame.png)
		p.visible = err == nil
	}
	if err != nil {
		p.reset()
		p.enabled = false
	}
	status(err)
}
