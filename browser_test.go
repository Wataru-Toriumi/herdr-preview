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
	ui, err := newBrowser(root, window, images)
	if err != nil {
		t.Fatal(err)
	}
	app := ui.app
	screen := tcell.NewSimulationScreen("UTF-8")
	app.SetScreen(screen)
	t.Cleanup(screen.Fini)
	t.Cleanup(window.close)
	t.Cleanup(images.reset)
	t.Cleanup(ui.stopWatching)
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

func browserFooter(screen tcell.SimulationScreen) string {
	w, h := screen.Size()
	var line strings.Builder
	for x := 0; x < w; {
		r, _, _, width := screen.GetContent(x, h-1)
		line.WriteRune(r)
		x += max(1, width)
	}
	return strings.TrimSpace(line.String())
}

func TestBrowserShortcutHints(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "note.md"), []byte("# Note"), 0600); err != nil {
		t.Fatal(err)
	}
	images := &inlinePreview{}
	app, screen, key := testBrowserPane(t, root, images)
	screen.SetSize(160, 32)
	app.ForceDraw()
	check := func(want string) {
		t.Helper()
		if got := browserFooter(screen); got != want {
			t.Fatalf("footer = %q, want %q", got, want)
		}
	}
	const base = "a 自動ON Enter 開く Tab 移動 f 拡大/戻す r 更新 q 終了"
	check(base)
	key(tcell.KeyRune, 'a')
	check(strings.Replace(base, "自動ON", "自動OFF", 1))
	key(tcell.KeyRune, 'a')
	key(tcell.KeyDown, 0)
	key(tcell.KeyEnter, 0)
	check("i 画像  " + base + " w WebView")
	key(tcell.KeyRune, 'i')
	check("画像を読み込み中…  i テキスト  " + base + " w WebView")
	key(tcell.KeyRune, 'i')
	check("i 画像  " + base + " w WebView")
}

func TestBrowserShortcutAvailability(t *testing.T) {
	ui := &browserUI{preview: newDocumentView(), images: &inlinePreview{}}
	ui.bindShortcuts()
	// Observe dispatch without launching an external browser or a window.
	var invoked string
	for i, shortcut := range ui.shortcuts {
		if shortcut.run != nil {
			ui.shortcuts[i].run = func() { invoked += shortcut.key }
		}
	}
	check := func(want string) {
		t.Helper()
		invoked = ""
		for _, ch := range "iwb" {
			if ui.handleKey(tcell.NewEventKey(tcell.KeyRune, ch, tcell.ModNone)) != nil {
				t.Fatalf("reserved shortcut %q leaked to the tree", ch)
			}
		}
		if invoked != want {
			t.Fatalf("invoked %q, want %q", invoked, want)
		}
	}
	check("")
	ui.preview.load("docs", "docs/mermaid.md")
	check("iw")
	ui.preview.load("testdata", "testdata/report.html")
	check("iwb")
	root := t.TempDir()
	ui.preview.load(root, filepath.Join(root, "missing.html"))
	check("b")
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
	key(tcell.KeyDown, 0)
	key(tcell.KeyEnter, 0)
	key(tcell.KeyTab, 0)
	view := app.GetFocus().(*documentView)
	check := func(name, text string, canPreview, canBrowse bool) {
		t.Helper()
		if strings.TrimSpace(view.GetTitle()) != name || !strings.Contains(view.GetText(true), text) {
			t.Fatalf("unexpected preview %q: %q", view.GetTitle(), view.GetText(true))
		}
		help := browserFooter(screen)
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

func TestBrowserPaneFocus(t *testing.T) {
	app, _, key := testBrowserPane(t, "testdata", &inlinePreview{})
	tree := app.GetFocus()
	key(tcell.KeyBacktab, 0)
	preview := app.GetFocus().(*documentView)
	_, _, splitWidth, _ := preview.GetRect()
	key(tcell.KeyTab, 0)
	if !tree.HasFocus() {
		t.Fatal("Tab did not return focus to the tree")
	}
	for _, k := range []tcell.Key{tcell.KeyTab, tcell.KeyBacktab} {
		key(tcell.KeyRune, 'f')
		if _, _, width, _ := preview.GetRect(); !preview.HasFocus() || width <= splitWidth {
			t.Fatal("expanding from the tree must focus the preview")
		}
		key(k, 0)
		if _, _, width, _ := preview.GetRect(); !tree.HasFocus() || width != splitWidth {
			t.Fatalf("%v did not restore the split view and tree focus", k)
		}
	}
}

func TestBrowserFolderSelection(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "guide")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "note.md"), []byte("# Nested"), 0600); err != nil {
		t.Fatal(err)
	}
	app, _, key := testBrowserPane(t, root, &inlinePreview{})
	tree := app.GetFocus().(*tview.TreeView)
	key(tcell.KeyDown, 0)
	folder := tree.GetCurrentNode()
	key(tcell.KeyEnter, 0)
	if !folder.IsExpanded() || len(folder.GetChildren()) != 1 {
		t.Fatal("Enter did not expand the folder")
	}
	key(tcell.KeyEnter, 0)
	if folder.IsExpanded() {
		t.Fatal("Enter did not collapse the folder")
	}
	key(tcell.KeyEnter, 0)
	key(tcell.KeyDown, 0)
	key(tcell.KeyEnter, 0)
	key(tcell.KeyTab, 0)
	view := app.GetFocus().(*documentView)
	if strings.TrimSpace(view.GetTitle()) != "guide/note.md" || !strings.Contains(view.GetText(true), "Nested") {
		t.Fatal("nested document was not opened with a relative title")
	}
	key(tcell.KeyRune, 'r')
	if tree.GetCurrentNode() != tree.GetRoot() || !view.HasFocus() || !strings.Contains(view.GetText(true), "Nested") {
		t.Fatal("reload did not reset the tree while keeping the selected document")
	}
}

func TestBrowserScrollRouting(t *testing.T) {
	images := &inlinePreview{}
	app, _, key := testBrowserPane(t, "testdata", images)
	key(tcell.KeyDown, 0)
	key(tcell.KeyEnter, 0)
	key(tcell.KeyRune, 'i')
	preview := app.GetFocus().(*documentView)
	x, y, _, _ := preview.GetInnerRect()
	images.maxOffset = 500
	key(tcell.KeyDown, 0)
	if images.request.offset != 40 {
		t.Fatal("focused image did not receive arrow key")
	}
	key(tcell.KeyTab, 0)
	down := tcell.NewEventKey(tcell.KeyDown, 0, tcell.ModNone)
	if app.GetInputCapture()(down) != down || images.request.offset != 40 {
		t.Fatal("arrow key was not passed through to the tree")
	}
	wheel := func(x int, action tview.MouseAction) bool {
		button := tcell.WheelDown
		if action == tview.MouseScrollUp {
			button = tcell.WheelUp
		}
		event := tcell.NewEventMouse(x, y, button, tcell.ModNone)
		got, _ := app.GetMouseCapture()(event, action)
		return got == nil
	}
	if wheel(1, tview.MouseScrollDown) || !wheel(x, tview.MouseScrollDown) || images.request.offset != 130 {
		t.Fatal("wheel must scroll only over the image, even with tree focus")
	}
	if !wheel(x, tview.MouseScrollUp) || images.request.offset != 40 {
		t.Fatal("wheel did not scroll the image back up")
	}
	key(tcell.KeyRune, 'i')
	if wheel(x, tview.MouseScrollDown) {
		t.Fatal("text mode must pass wheel events through")
	}
}

func TestBrowserInputPassthrough(t *testing.T) {
	images := &inlinePreview{}
	app, _, _ := testBrowserPane(t, "testdata", images)
	capture := app.GetInputCapture()
	other := tcell.NewEventKey(tcell.KeyRune, 'x', tcell.ModNone)
	if capture(other) != other {
		t.Fatal("unbound key was consumed")
	}
	images.request.offset = 40
	interrupt := tcell.NewEventKey(tcell.KeyCtrlC, 0, tcell.ModNone)
	if capture(interrupt) != interrupt || images.request.offset != 0 {
		t.Fatal("Ctrl+C must reset the image and reach tview")
	}
}
