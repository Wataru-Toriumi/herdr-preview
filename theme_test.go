package main

import (
	"testing"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
	"github.com/rivo/uniseg"

	"github.com/Wataru-Toriumi/herdr-preview/internal/theme"
)

func TestHTMLHeadingsMatchMarkdownTheme(t *testing.T) {
	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatal(err)
	}
	defer screen.Fini()
	view := tview.NewTextView().SetDynamicColors(true)
	view.SetRect(0, 0, 40, 1)
	md := theme.MarkdownStyle()
	for _, tc := range []struct {
		tag, prefix string
		color       *string
	}{
		{"h1", md.H1.Prefix, md.H1.Color},
		{"h2", md.H2.Prefix, md.H2.Color},
		{"h3", md.H3.Prefix, md.H3.Color},
	} {
		view.SetText(renderTestHTML(t, "<"+tc.tag+">Title</"+tc.tag+">", 40))
		if got := view.GetText(true); got != tc.prefix+"Title" {
			t.Errorf("%s: got %q, want Markdown prefix %q", tc.tag, got, tc.prefix)
		}
		view.Draw(screen)
		_, _, style, _ := screen.GetContent(uniseg.StringWidth(tc.prefix), 0)
		fg, _, _ := style.Decompose()
		if tc.color == nil || fg != tcell.GetColor(*tc.color) {
			t.Errorf("%s: HTML color %v differs from the Markdown theme", tc.tag, fg)
		}
	}
}
