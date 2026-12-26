package main

import (
	"errors"
	"net/url"
	"os"
	"os/exec"
	"runtime"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

func (ui *browserUI) handleMouse(event *tcell.EventMouse, action tview.MouseAction) (*tcell.EventMouse, tview.MouseAction) {
	if !ui.images.enabled || !ui.preview.InRect(event.Position()) {
		return event, action
	}
	switch action {
	case tview.MouseScrollUp:
		ui.images.scroll(-90)
	case tview.MouseScrollDown:
		ui.images.scroll(90)
	default:
		return event, action
	}
	return nil, action
}

func (ui *browserUI) handleKey(event *tcell.EventKey) *tcell.EventKey {
	if ui.images.enabled && ui.preview.HasFocus() && ui.images.handleKey(event) {
		return nil
	}
	switch event.Key() {
	case tcell.KeyEsc:
		ui.window.close()
	case tcell.KeyCtrlC:
		ui.stopWatching()
		ui.images.reset()
		return event // Let tview handle the interrupt.
	case tcell.KeyTab, tcell.KeyBacktab:
		if ui.expanded {
			ui.togglePane()
		} else if ui.tree.HasFocus() {
			ui.app.SetFocus(ui.preview)
		} else {
			ui.app.SetFocus(ui.tree)
		}
	case tcell.KeyRune:
		key := string(event.Rune())
		for _, shortcut := range ui.shortcuts {
			if shortcut.run == nil || shortcut.key != key {
				continue
			}
			if shortcut.enabled() {
				shortcut.run()
			}
			return nil // Disabled shortcuts are still reserved by the browser.
		}
		return event
	default:
		return event
	}
	return nil
}

func (ui *browserUI) quit() {
	ui.stopWatching()
	ui.images.reset()
	ui.app.Stop()
}

func (ui *browserUI) toggleImages() {
	ui.images.reset()
	ui.images.enabled = !ui.images.enabled
	if ui.images.enabled {
		ui.app.SetFocus(ui.preview)
	}
	ui.showKeys()
}

func (ui *browserUI) openWindow() {
	ui.showKeys()
	path := ui.preview.path
	ui.window.open(path, func(err error) {
		ui.app.QueueUpdateDraw(func() {
			if ui.preview.path == path {
				ui.footer.SetText(tview.Escape(err.Error()))
			}
		})
	})
}

func (ui *browserUI) openInBrowser() {
	path := ui.preview.path
	go func() {
		if err := openHTML(path); err != nil {
			ui.app.QueueUpdateDraw(func() { ui.footer.SetText(tview.Escape(err.Error())) })
		}
	}()
}

func openHTML(path string) error {
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return errors.New("通常の HTML ファイルを選んでください。")
	}
	opener := "xdg-open"
	if runtime.GOOS == "darwin" {
		opener = "open"
	}
	target := url.URL{Scheme: "file", Path: path}
	return exec.Command(opener, target.String()).Run()
}
