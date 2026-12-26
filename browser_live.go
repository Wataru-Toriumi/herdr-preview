package main

import (
	"context"

	"github.com/Wataru-Toriumi/herdr-preview/internal/document"
	"github.com/Wataru-Toriumi/herdr-preview/internal/watcher"
)

func (ui *browserUI) stopWatching() {
	if ui.cancelWatch != nil {
		ui.cancelWatch()
		ui.cancelWatch = nil
	}
}

func (ui *browserUI) watchFile(path string) {
	ui.stopWatching()
	if !ui.autoReload || !document.Supported(path) {
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	ui.cancelWatch = cancel
	watcher.Watch(ctx, path, func() {
		ui.app.QueueUpdateDraw(func() {
			// A selection change or toggle may have invalidated a queued save,
			// even if the user has since returned to the same file.
			if ctx.Err() == nil {
				ui.refreshPreview()
			}
		})
	})
}

func (ui *browserUI) toggleAutoReload() {
	ui.autoReload = !ui.autoReload
	ui.watchFile(ui.preview.path)
	if ui.cancelWatch != nil {
		// Catch up with edits made while watching was disabled.
		ui.refreshPreview()
	} else {
		ui.showKeys()
	}
}

// Only refresh the pane. A manual reload also rebuilds the tree and resets
// scrolling. TextView and capturePage clamp offsets to the new document.
func (ui *browserUI) refreshPreview() {
	row, column := ui.preview.GetScrollOffset()
	offset, limit := ui.images.request.offset, ui.images.maxOffset
	ui.images.reset()
	ui.preview.load(ui.root, ui.preview.path)
	if ui.preview.hasDocument() {
		ui.preview.ScrollTo(row, column)
		ui.images.request.offset, ui.images.maxOffset = offset, limit
	}
	ui.showKeys()
}
