package main

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"

	"github.com/Wataru-Toriumi/herdr-preview/internal/kitty"
)

// Only the terminal size and output stream are needed by the image overlay.
type previewTTY struct {
	tcell.Tty
	size   tcell.WindowSize
	output bytes.Buffer
}

func (tty *previewTTY) WindowSize() (tcell.WindowSize, error) { return tty.size, nil }
func (tty *previewTTY) Write(b []byte) (int, error)           { return tty.output.Write(b) }

type previewScreen struct {
	tcell.Screen
	tty *previewTTY
}

func (s previewScreen) Tty() (tcell.Tty, bool) { return s.tty, true }

func TestChromeInlinePreview(t *testing.T) {
	if os.Getenv("HERDR_PREVIEW_TEST_CHROME") != "1" {
		t.Skip("set HERDR_PREVIEW_TEST_CHROME=1 to run with local Chrome")
	}
	root := t.TempDir()
	path := filepath.Join(root, "scroll.html")
	if err := os.WriteFile(path, []byte(`<!doctype html><body style="margin:0;height:2000px;background:linear-gradient(red,blue)">`), 0600); err != nil {
		t.Fatal(err)
	}
	view := newDocumentView()
	view.load(root, path)
	tty := &previewTTY{}
	app := tview.NewApplication().SetScreen(tcell.NewSimulationScreen("UTF-8")).SetRoot(view, true)
	p := inlinePreview{enabled: true}
	defer p.reset()
	frames := 0
	app.SetAfterDrawFunc(func(screen tcell.Screen) {
		p.draw(previewScreen{Screen: screen, tty: tty}, view, app, func(err error) {
			if err != nil {
				t.Error(err)
				app.Stop()
				return
			}
			frames++
			if frames == 1 {
				p.scroll(100)
				return
			}
			app.Stop()
		})
	})
	timeout := time.AfterFunc(20*time.Second, app.Stop)
	defer timeout.Stop()
	if err := app.Run(); err != nil {
		t.Fatal(err)
	}
	if frames != 2 || !p.visible || p.request.offset != 100 {
		t.Fatalf("expected two frames after scrolling, got %d at offset %d", frames, p.request.offset)
	}
	p.reset()
	data := tty.output.Bytes()
	if bytes.Count(data, []byte("\x1b_Ga=T,")) != 2 || bytes.Count(data, []byte("\x1b_Ga=d,")) != 2 {
		t.Fatal("expected each frame to be sent and cleared once")
	}
}

func TestInlineDrawRequests(t *testing.T) {
	screen := previewScreen{tty: &previewTTY{}}
	view := newDocumentView()
	view.doc.Markdown = "# example"
	// Leave the worker idle so the pending request can be inspected.
	requests := make(chan viewport, 1)
	p := inlinePreview{enabled: true, session: &imageSession{requests: requests}}
	draw := func(x, cols, rows int) {
		view.SetRect(x, 0, cols+4, rows+2) // border and horizontal padding
		p.draw(screen, view, nil, nil)
	}
	wantRequest := func(want viewport) {
		t.Helper()
		select {
		case got := <-requests:
			if got != want {
				t.Fatalf("got %+v, want %+v", got, want)
			}
		default:
			t.Fatalf("missing request %+v", want)
		}
	}
	draw(0, 80, 24)
	wantRequest(viewport{800, 480, 0})
	draw(0, 80, 24)
	if len(requests) != 0 {
		t.Fatal("duplicate request for unchanged viewport")
	}
	p.visible = true
	draw(1, 80, 24)
	wantRequest(viewport{800, 480, 0})
	if p.visible || screen.tty.output.String() != fmt.Sprintf("\x1b_Ga=d,d=I,i=%d,q=2;\x1b\\", os.Getpid()) {
		t.Fatal("moving the pane must remove the old image exactly once")
	}

	screen.tty.size = tcell.WindowSize{Width: 100, Height: 40, PixelWidth: 2000, PixelHeight: 1920}
	draw(1, 80, 24)
	wantRequest(viewport{800, 576, 0})
	p.maxOffset = 1000
	p.scroll(120)
	draw(1, 80, 24)
	p.scroll(80)
	draw(1, 100, 30)
	wantRequest(viewport{1000, 720, 200})
	draw(1, 0, 0)
	if len(requests) != 0 {
		t.Fatal("empty pane queued a request")
	}
	draw(1, 100, 30)
	wantRequest(viewport{1000, 720, 200})
	draw(1, 512, 100)
	wantRequest(viewport{2560, 1200, 200})
	draw(1, 120, 200)
	wantRequest(viewport{400, 1600, 200})
}

func TestInlineApplyIgnoresSupersededFrames(t *testing.T) {
	var tty bytes.Buffer
	view := viewport{800, 480, 200}
	current, old := &imageSession{}, &imageSession{}
	p := inlinePreview{tty: &tty, enabled: true, session: current, request: view}
	p.rect = kitty.Rect{X: 2, Y: 1, Cols: 80, Rows: 24}
	unexpected := func(err error) { t.Fatalf("unexpected status for a stale result: %v", err) }
	p.apply(imageResult{session: old, view: view}, unexpected)
	p.apply(imageResult{session: old, err: io.ErrClosedPipe}, unexpected)
	p.apply(imageResult{session: current, view: viewport{800, 480, 100}}, unexpected)
	if tty.Len() != 0 || p.visible || p.request != view {
		t.Fatal("a stale result changed the pane")
	}

	// Reflow can reduce the last valid scroll position.
	f := frame{png: []byte("current"), maxOffset: 150}
	p.apply(imageResult{session: current, view: view, frame: f}, func(err error) {
		if err != nil {
			t.Error(err)
		}
	})
	want := fmt.Sprintf("\x1b7\x1b[2;3H\x1b_Ga=T,f=100,i=%d,p=1,c=80,r=24,C=1,q=2,m=0;%s\x1b\\\x1b8",
		os.Getpid(), base64.StdEncoding.EncodeToString(f.png))
	if !p.visible || p.request.offset != 150 || p.lastRequest != p.request || tty.String() != want {
		t.Fatal("the current frame or its scroll limit was not applied")
	}
}

func TestInlineSessionErrorAfterResize(t *testing.T) {
	done := make(chan struct{})
	cancelled := false
	s := &imageSession{done: done, cancel: func() {
		cancelled = true
		close(done)
	}}
	p := inlinePreview{enabled: true, session: s, request: viewport{600, 400, 0}}
	var reported error
	p.apply(imageResult{session: s, view: viewport{800, 480, 0}, err: io.ErrUnexpectedEOF}, func(err error) {
		reported = err
	})
	if reported != io.ErrUnexpectedEOF || !cancelled || p.session != nil || p.enabled {
		t.Fatal("failure of the active session must restore text mode even after resizing")
	}
}

func TestInlineScrollAndClear(t *testing.T) {
	var tty bytes.Buffer
	p := inlinePreview{tty: &tty, visible: true, request: viewport{height: 400}, maxOffset: 450}
	for _, step := range []struct {
		key  tcell.Key
		want int
	}{
		{tcell.KeyPgDn, 400}, {tcell.KeyPgDn, 450}, {tcell.KeyUp, 410},
		{tcell.KeyHome, 0}, {tcell.KeyUp, 0}, {tcell.KeyEnd, 450}, {tcell.KeyPgUp, 50},
	} {
		p.handleKey(tcell.NewEventKey(step.key, 0, tcell.ModNone))
		if p.request.offset != step.want {
			t.Fatalf("after %v got offset %d, want %d", step.key, p.request.offset, step.want)
		}
	}
	p.reset()
	p.reset()
	want := fmt.Sprintf("\x1b_Ga=d,d=I,i=%d,q=2;\x1b\\", os.Getpid())
	if tty.String() != want || p.request.offset != 0 || p.visible {
		t.Fatalf("unexpected state after clearing image: %q", tty.String())
	}
}
