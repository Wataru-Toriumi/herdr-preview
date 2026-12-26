package main

import (
	"strings"

	"github.com/Wataru-Toriumi/herdr-preview/internal/document"
	"github.com/Wataru-Toriumi/herdr-preview/internal/theme"
)

const (
	imageKey = "i"
	autoKey  = "a"
)

type browserShortcut struct {
	key       string
	label     string
	available func() bool
	run       func()
}

func (s browserShortcut) enabled() bool {
	return s.available == nil || s.available()
}

// Bind once in footer order. Availability follows the current selection.
// Enter and Tab are handled separately by the tree and special-key handler.
func (ui *browserUI) bindShortcuts() {
	hasDocument := ui.preview.hasDocument
	htmlSelected := func() bool { return document.IsHTML(ui.preview.path) }
	ui.shortcuts = []browserShortcut{
		{imageKey, "画像", hasDocument, ui.toggleImages},
		{autoKey, "自動", nil, ui.toggleAutoReload},
		{"Enter", "開く", nil, nil},
		{"Tab", "移動", nil, nil},
		{"f", "拡大/戻す", nil, ui.togglePane},
		{"r", "更新", nil, ui.reload},
		{"q", "終了", nil, ui.quit},
		{"w", "WebView", hasDocument, ui.openWindow},
		{"b", "ブラウザ", htmlSelected, ui.openInBrowser},
	}
}

func (ui *browserUI) showKeys() {
	var help strings.Builder
	for _, shortcut := range ui.shortcuts {
		if !shortcut.enabled() {
			continue
		}
		label := shortcut.label
		switch shortcut.key {
		case autoKey:
			if ui.autoReload {
				label += "ON"
			} else {
				label += "OFF"
			}
		case imageKey:
			if ui.images.enabled {
				label = "テキスト"
				if !ui.images.visible {
					help.WriteString(" 画像を読み込み中… ")
				}
			}
			label += " "
		}
		help.WriteString(" " + theme.BoldAccent + shortcut.key + theme.Reset + " " + label)
	}
	ui.footer.SetText(help.String())
}
