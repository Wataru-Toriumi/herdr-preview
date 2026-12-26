package main

import (
	"path/filepath"
	"strings"

	"github.com/charmbracelet/glamour"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"

	"github.com/Wataru-Toriumi/herdr-preview/internal/document"
	"github.com/Wataru-Toriumi/herdr-preview/internal/theme"
)

type documentView struct {
	*tview.TextView
	path          string
	doc           document.Content
	renderedWidth int
}

func newDocumentView() *documentView {
	v := &documentView{TextView: tview.NewTextView().SetDynamicColors(true).SetWordWrap(true)}
	v.SetBorder(true).SetTitle(" プレビュー ").SetBorderColor(theme.PaneBorderColor).SetBorderPadding(0, 0, 1, 1)
	v.SetText("ツリーでファイルを選び、Enter で開きます。")
	return v
}

// Keep the selected path for reload even if the file is empty or unreadable.
func (v *documentView) load(root, path string) {
	if v.path != path {
		v.path = path
		label, _ := filepath.Rel(root, path)
		v.SetTitle(" " + tview.Escape(label) + " ")
	}
	doc, err := document.Read(path)
	v.renderedWidth = 0
	v.doc = document.Content{}
	switch {
	case err != nil:
		v.SetText(tview.Escape(err.Error()))
	case doc.HTML == nil && strings.TrimSpace(doc.Markdown) == "":
		v.SetText("表示する内容がありません。")
	default:
		v.doc = doc
	}
	v.ScrollToBeginning()
}

func (v *documentView) hasDocument() bool {
	return v.doc != (document.Content{})
}

// Render again when a pane resize changes line wrapping.
func (v *documentView) Draw(screen tcell.Screen) {
	_, _, width, _ := v.GetInnerRect()
	if width > 0 && v.renderedWidth != width {
		v.renderedWidth = width
		v.render(width)
	}
	v.TextView.Draw(screen)
}

func (v *documentView) render(width int) {
	if v.doc.HTML != nil {
		v.SetText("\n" + renderHTML(v.doc.HTML, width))
	} else if v.doc.Markdown != "" {
		renderer, err := glamour.NewTermRenderer(glamour.WithStyles(theme.MarkdownStyle()), glamour.WithWordWrap(max(width, 16)))
		if err == nil {
			var rendered string
			rendered, err = renderer.Render(v.doc.Markdown)
			if err == nil {
				v.SetText(tview.TranslateANSI(tview.Escape(rendered)))
			}
		}
		if err != nil {
			v.SetText(tview.Escape(err.Error()))
		}
	}
}
