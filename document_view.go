package main

import (
	"path/filepath"
	"strings"

	"github.com/charmbracelet/glamour"
	"github.com/charmbracelet/glamour/ansi"
	"github.com/charmbracelet/glamour/styles"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

type documentView struct {
	*tview.TextView
	path          string
	doc           document
	renderedWidth int
}

func newDocumentView() *documentView {
	v := &documentView{TextView: tview.NewTextView().SetDynamicColors(true).SetWordWrap(true)}
	v.SetBorder(true).SetTitle(" プレビュー ").SetBorderColor(tcell.ColorLightSlateGray).SetBorderPadding(0, 0, 1, 1)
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
	doc, err := readDocument(path)
	v.renderedWidth = 0
	v.doc = document{}
	switch {
	case err != nil:
		v.SetText(tview.Escape(err.Error()))
	case doc.page == nil && strings.TrimSpace(doc.markdown) == "":
		v.SetText("表示する内容がありません。")
	default:
		v.doc = doc
	}
	v.ScrollToBeginning()
}

func (v *documentView) hasDocument() bool {
	return v.doc != (document{})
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

// Keep Glamour's list, table and syntax rendering, using the pane's palette.
func markdownStyle() ansi.StyleConfig {
	style := styles.DarkStyleConfig
	body, muted, bright := "#d0dbe9", "#a7bbd4", "#f3f7ff"
	mint, blue, gold := "#64d9ce", "#9ac5ff", "#ffd392"
	title := "#a4f4e8"
	margin := uint(1)
	style.Document.Margin = &margin
	style.Document.Color = &body
	style.H1.Prefix, style.H1.Color, style.H1.BackgroundColor = "◆ ", &title, nil
	style.H2.Prefix, style.H2.Color = "▌ ", &mint
	style.H3.Prefix, style.H3.Color = "› ", &blue
	style.Heading.Color, style.H6.Color = &muted, &muted
	style.Strong.Color = &bright
	style.BlockQuote.Color = &muted
	style.Link.Color, style.LinkText.Color = &blue, &mint
	style.Image.Color, style.ImageText.Color = &blue, &muted
	style.Code.Color, style.Code.BackgroundColor = &gold, nil
	style.CodeBlock.Margin = &margin
	return style
}

func (v *documentView) render(width int) {
	if v.doc.page != nil {
		v.SetText("\n" + renderHTML(v.doc.page, width))
	} else if v.doc.markdown != "" {
		renderer, err := glamour.NewTermRenderer(glamour.WithStyles(markdownStyle()), glamour.WithWordWrap(max(width, 16)))
		if err == nil {
			var rendered string
			rendered, err = renderer.Render(v.doc.markdown)
			if err == nil {
				v.SetText(tview.TranslateANSI(tview.Escape(rendered)))
			}
		}
		if err != nil {
			v.SetText(tview.Escape(err.Error()))
		}
	}
}
