package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

func testBrowserPane(t *testing.T, root string, images *inlinePreview) (*tview.Application, tcell.SimulationScreen, func(tcell.Key, rune)) {
	t.Helper()
	window := &webViewWindow{}
	app, err := newBrowser(root, window, images)
	if err != nil {
		t.Fatal(err)
	}
	screen := tcell.NewSimulationScreen("UTF-8")
	app.SetScreen(screen)
	t.Cleanup(screen.Fini)
	t.Cleanup(window.close)
	t.Cleanup(images.reset)
	screen.SetSize(90, 32)
	app.ForceDraw()
	key := func(k tcell.Key, ch rune) {
		e := app.GetInputCapture()(tcell.NewEventKey(k, ch, tcell.ModNone))
		if e != nil {
			app.GetFocus().InputHandler()(e, func(p tview.Primitive) { app.SetFocus(p) })
		}
		app.ForceDraw()
	}
	return app, screen, key
}

func TestPreviewPane(t *testing.T) {
	app, screen, key := testBrowserPane(t, "testdata", &inlinePreview{})
	tree := app.GetFocus()
	key(tcell.KeyDown, 0)
	key(tcell.KeyEnter, 0)
	key(tcell.KeyTab, 0)
	v := app.GetFocus().(*documentView)
	width := v.renderedWidth
	if !strings.Contains(v.GetText(true), "リリースレポート") {
		t.Fatal(v.GetText(true))
	}
	key(tcell.KeyRune, 'f')
	if v.renderedWidth <= width || !v.HasFocus() {
		t.Fatal("preview did not expand")
	}
	screen.SetSize(24, 25)
	app.ForceDraw()
	if strings.Contains(v.GetText(true), "╭") || !strings.Contains(v.GetText(true), "公開済み") {
		t.Fatal("did not reflow on resize")
	}
	screen.SetSize(90, 32)
	key(tcell.KeyRune, 'r')
	key(tcell.KeyRune, 'f')
	if !tree.HasFocus() || v.renderedWidth != width || !strings.Contains(v.GetText(true), "╭") {
		t.Fatal("split view not restored")
	}
}

func TestPreviewSelectionAndReload(t *testing.T) {
	root := t.TempDir()
	write := func(name, text string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(root, name), []byte(text), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write("a.html", "<p>first page</p>")
	write("b.md", "  \n")
	images := &inlinePreview{}
	app, screen, key := testBrowserPane(t, root, images)
	screen.SetSize(160, 32)
	footer := func() string {
		w, h := screen.Size()
		var line strings.Builder
		for x := 0; x < w; {
			r, _, _, width := screen.GetContent(x, h-1)
			line.WriteRune(r)
			x += max(1, width)
		}
		return line.String()
	}
	key(tcell.KeyDown, 0)
	key(tcell.KeyEnter, 0)
	key(tcell.KeyTab, 0)
	view := app.GetFocus().(*documentView)
	check := func(name, text string, canPreview, canBrowse bool) {
		t.Helper()
		if strings.TrimSpace(view.GetTitle()) != name || !strings.Contains(view.GetText(true), text) {
			t.Fatalf("unexpected preview %q: %q", view.GetTitle(), view.GetText(true))
		}
		help := footer()
		if strings.Contains(help, "WebView") != canPreview || strings.Contains(help, "ブラウザ") != canBrowse {
			t.Fatalf("unexpected shortcuts for %s: %q", name, help)
		}
	}
	check("a.html", "first page", true, true)
	key(tcell.KeyRune, 'i')
	if !images.enabled {
		t.Fatal("image mode did not start")
	}
	images.request.offset = 40
	if err := os.Remove(filepath.Join(root, "a.html")); err != nil {
		t.Fatal(err)
	}
	key(tcell.KeyRune, 'r')
	check("a.html", "a.html", false, true)
	if images.request.offset != 0 || !images.enabled {
		t.Fatal("reload must clear scroll position and preserve image mode")
	}
	write("a.html", "<p>updated page</p>")
	key(tcell.KeyRune, 'r')
	check("a.html", "updated page", true, true)
	key(tcell.KeyRune, 'i')
	key(tcell.KeyTab, 0)
	key(tcell.KeyDown, 0)
	key(tcell.KeyDown, 0)
	key(tcell.KeyEnter, 0)
	check("b.md", "表示する内容がありません。", false, false)
	key(tcell.KeyRune, 'i')
	if images.enabled {
		t.Fatal("image mode enabled on an empty file")
	}
	write("b.md", "# restored")
	key(tcell.KeyRune, 'r')
	check("b.md", "restored", true, false)
}
