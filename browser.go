package main

import (
	"path/filepath"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

func browse(root string) error {
	var window webViewWindow
	defer window.close()
	var images inlinePreview
	defer images.reset()
	app, err := newBrowser(root, &window, &images)
	if err != nil {
		return err
	}
	return app.Run()
}

// browserUI holds the state shared by tview callbacks on the application thread.
type browserUI struct {
	root     string
	app      *tview.Application
	tree     *tview.TreeView
	preview  *documentView
	columns  *tview.Flex
	footer   *tview.TextView
	expanded bool

	window *webViewWindow
	images *inlinePreview
}

func newBrowser(root string, window *webViewWindow, images *inlinePreview) (*tview.Application, error) {
	children, err := folderChildren(root)
	if err != nil {
		return nil, err
	}
	top := tview.NewTreeNode(filepath.Base(root)).SetReference(entry{root, true}).SetChildren(children)
	ui := &browserUI{
		root:    root,
		app:     tview.NewApplication(),
		tree:    tview.NewTreeView().SetRoot(top).SetCurrentNode(top),
		preview: newDocumentView(),
		columns: tview.NewFlex(),
		footer:  tview.NewTextView().SetWrap(false).SetDynamicColors(true),
		window:  window,
		images:  images,
	}
	ui.tree.SetBorder(true).SetTitle(" フォルダ ").SetBorderColor(tcell.ColorLightSlateGray)
	ui.showKeys()
	ui.splitPanes()
	layout := tview.NewFlex().SetDirection(tview.FlexRow).AddItem(ui.columns, 0, 1, true).AddItem(ui.footer, 1, 0, false)

	ui.tree.SetSelectedFunc(ui.selectNode)
	ui.app.SetAfterDrawFunc(ui.drawImages)
	ui.app.SetMouseCapture(ui.handleMouse)
	ui.app.SetInputCapture(ui.handleKey)
	return ui.app.SetRoot(layout, true).SetFocus(ui.tree).EnableMouse(true), nil
}

func (ui *browserUI) splitPanes() {
	ui.columns.Clear().AddItem(ui.tree, 0, 1, true).AddItem(ui.preview, 0, 2, false)
}

func (ui *browserUI) togglePane() {
	ui.expanded = !ui.expanded
	if ui.expanded {
		ui.columns.Clear().AddItem(ui.preview, 0, 1, true)
		ui.app.SetFocus(ui.preview)
	} else {
		ui.splitPanes()
		ui.app.SetFocus(ui.tree)
	}
}

func (ui *browserUI) showKeys() {
	help := " [#64d9ce::b]Enter[-:-:-] 開く [#64d9ce::b]Tab[-:-:-] 移動 [#64d9ce::b]f[-:-:-] 拡大/戻す " +
		"[#64d9ce::b]r[-:-:-] 更新 [#64d9ce::b]q[-:-:-] 終了"
	if ui.preview.hasDocument() {
		if ui.images.enabled {
			help = " [#64d9ce::b]i[-:-:-] テキスト " + help
			if !ui.images.visible {
				help = " 画像を読み込み中… " + help
			}
		} else {
			help = " [#64d9ce::b]i[-:-:-] 画像 " + help
		}
		help += " [#64d9ce::b]w[-:-:-] WebView"
	}
	if isHTML(ui.preview.path) {
		help += " [#64d9ce::b]b[-:-:-] ブラウザ"
	}
	ui.footer.SetText(help)
}

func (ui *browserUI) drawImages(screen tcell.Screen) {
	ui.images.draw(screen, ui.preview, ui.app, func(err error) {
		if err != nil {
			ui.footer.SetText(tview.Escape("画像を表示できません: " + err.Error()))
			return
		}
		ui.showKeys()
	})
}
