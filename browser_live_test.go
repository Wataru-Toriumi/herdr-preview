package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/gdamore/tcell/v2"
)

func TestLivePreview(t *testing.T) {
	root := t.TempDir()
	write := func(name, body string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(root, name), []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	long := strings.Repeat("<div>line</div>", 100)
	write("a.html", long+"initial")
	write("b.md", "# Other")
	synctest.Test(t, func(t *testing.T) {
		ui, err := newBrowser(root, &webViewWindow{}, &inlinePreview{})
		if err != nil {
			t.Fatal(err)
		}
		ui.app.SetScreen(tcell.NewSimulationScreen("UTF-8"))
		done := make(chan error, 1)
		go func() { done <- ui.app.Run() }()
		synctest.Wait()
		defer func() {
			ui.stopWatching()
			ui.app.Stop()
			if err := <-done; err != nil {
				t.Error(err)
			}
		}()
		key := func(k tcell.Key, ch rune) {
			ui.app.QueueEvent(tcell.NewEventKey(k, ch, tcell.ModNone))
			synctest.Wait()
		}
		check := func(want string) {
			t.Helper()
			time.Sleep(time.Second) // Virtual time includes detection and the quiet poll.
			synctest.Wait()
			if got := ui.preview.GetText(true); !strings.Contains(got, want) {
				t.Fatalf("want %q in preview, got %q", want, got)
			}
		}
		key(tcell.KeyDown, 0)
		key(tcell.KeyEnter, 0)
		selected := ui.tree.GetCurrentNode()
		ui.app.QueueUpdateDraw(func() { ui.preview.ScrollTo(40, 0) })
		write("a.html", long+"updated text")
		check("updated text")
		if row, _ := ui.preview.GetScrollOffset(); row != 40 || ui.tree.GetCurrentNode() != selected || !ui.tree.HasFocus() {
			t.Fatalf("save changed focus, selection or scroll position (row %d)", row)
		}
		write("a.html", "<div>short</div>")
		check("short")
		if row, _ := ui.preview.GetScrollOffset(); row != 0 {
			t.Errorf("short document still scrolled to %d", row)
		}

		write("a.html", "pending edit")
		key(tcell.KeyDown, 0)
		key(tcell.KeyEnter, 0)
		if err := os.Remove(filepath.Join(root, "a.html")); err != nil {
			t.Fatal(err)
		}
		check("Other")
		// Hold the event loop until the save has queued a refresh, then
		// disable live preview before that refresh can run.
		write("b.md", "# Pending")
		ui.app.QueueUpdateDraw(func() {
			time.Sleep(time.Second)
			ui.handleKey(tcell.NewEventKey(tcell.KeyRune, 'a', tcell.ModNone))
		})
		check("Other")
		write("b.md", "# Manual")
		check("Other")
		key(tcell.KeyRune, 'r')
		check("Manual")
		write("b.md", "# While paused")
		key(tcell.KeyRune, 'a')
		check("While paused")
		write("b.md", "# Live again")
		check("Live again")
		write("b.md", "")
		check("表示する内容がありません")
		write("b.md", "# Recovered")
		check("Recovered")
	})
}

func TestChromeLivePreview(t *testing.T) {
	if os.Getenv("HERDR_PREVIEW_TEST_CHROME") != "1" {
		t.Skip("set HERDR_PREVIEW_TEST_CHROME=1 to run with local Chrome")
	}
	root := t.TempDir()
	path := filepath.Join(root, "live.html")
	write := func(height string) error {
		html := "<body style='margin:0;height:" + height + "px'>preview</body>"
		return os.WriteFile(path, []byte(html), 0600)
	}
	if err := write("2200"); err != nil {
		t.Fatal(err)
	}
	images := &inlinePreview{enabled: true}
	ui, err := newBrowser(root, &webViewWindow{}, images)
	if err != nil {
		t.Fatal(err)
	}
	defer images.reset()
	defer ui.stopWatching()
	ui.app.SetScreen(tcell.NewSimulationScreen("UTF-8"))
	ui.loadFile(path)
	tty := &previewTTY{}
	frames := 0
	ui.app.SetAfterDrawFunc(func(screen tcell.Screen) {
		images.draw(previewScreen{Screen: screen, tty: tty}, ui.preview, ui.app, func(err error) {
			if err != nil {
				t.Error(err)
				ui.app.Stop()
				return
			}
			frames++
			switch frames {
			case 1:
				images.scroll(300)
			case 2:
				if images.request.offset != 300 {
					t.Error("initial scroll failed")
				}
				err = write("2600")
			case 3:
				if images.request.offset != 300 || images.maxOffset != 2600-images.request.height {
					t.Errorf("expected a new page at the same offset, got %+v, limit %d", images.request, images.maxOffset)
				}
				err = write("100")
			case 4:
				if images.request.offset != 0 || images.maxOffset != 0 {
					t.Error("short page did not clamp scroll position")
				}
				ui.app.Stop()
			}
			if err != nil {
				t.Error(err)
				ui.app.Stop()
			}
		})
	})
	timeout := time.AfterFunc(30*time.Second, ui.app.Stop)
	defer timeout.Stop()
	if err := ui.app.Run(); err != nil {
		t.Fatal(err)
	}
	if frames != 4 || !images.visible {
		t.Fatalf("expected four rendered frames, got %d", frames)
	}
}
