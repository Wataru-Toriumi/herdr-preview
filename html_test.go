package main

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
	"golang.org/x/net/html"
)

func renderTestHTML(t *testing.T, body string, width int) string {
	t.Helper()
	page, err := html.Parse(strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	return renderHTML(page, width)
}

func TestHTMLContent(t *testing.T) {
	body := `<head><style>hidden</style></head><script type=text/plain>hidden</script><p hidden>hidden</p>
 <h2>見出し</h2><p>前<strong>強調</strong>後 [red] &amp; <a href="/guide">案内</a></p>
 <ol start="3"><li>最初<ul><li>子</li></ul></li><li>最後</li></ol>
 <img src="missing" alt="説明"><blockquote>注記</blockquote><pre>one
  two</pre>`
	got := renderTestHTML(t, body, 45)
	if strings.Contains(got, "hidden") || strings.Contains(got, "##") || strings.Contains(got, "[red]") {
		t.Fatal(got)
	}
	plain := tview.NewTextView().SetDynamicColors(true).SetText(got).GetText(true)
	for _, want := range []string{"▌ 見出し", "前強調後 [red] & 案内 (/guide)", "3. 最初", "  • 子", "4. 最後", "説明", "▎ 注記", "│ one\n│   two"} {
		if !strings.Contains(plain, want) {
			t.Errorf("missing %q in %q", want, plain)
		}
	}
}

func TestHTMLInlineBrackets(t *testing.T) {
	body := `<p>[<span>ERROR</span>] Failed <strong>[re<span>d]</span></strong> [<em>OK</em>]</p>`
	got := renderTestHTML(t, body, 60)
	plain := tview.NewTextView().SetDynamicColors(true).SetText(got).GetText(true)
	if plain != "[ERROR] Failed [red] [OK]" {
		t.Fatalf("inline text changed: %q", plain)
	}
}

func TestHTMLUnderlineEndsWithLink(t *testing.T) {
	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatal(err)
	}
	defer screen.Fini()
	view := tview.NewTextView().SetDynamicColors(true)
	view.SetRect(0, 0, 40, 3)
	view.SetText(renderTestHTML(t, `<a href="link">link</a> after`, 40))
	view.Draw(screen)
	for _, tc := range []struct {
		x          int
		ch         rune
		underlined bool
	}{{0, 'l', true}, {5, 'a', false}} {
		ch, _, style, _ := screen.GetContent(tc.x, 0)
		underlined := style != style.Underline(false)
		if ch != tc.ch || underlined != tc.underlined {
			t.Errorf("unexpected character or underline at column %d: %q (%v)", tc.x, ch, style)
		}
	}
}

func TestHTMLBlockBoundaries(t *testing.T) {
	body := `<table><tr><td><div>1</div>2</td></tr></table>
		<blockquote>3<p>4</p>5<span>6</span><div hidden>7</div>8</blockquote>`
	got := renderTestHTML(t, body, 60)
	plain := tview.NewTextView().SetDynamicColors(true).SetText(got).GetText(true)
	if !strings.Contains(plain, "│ 1 2 │") || !strings.Contains(plain, "▎ 3 4 568") {
		t.Fatalf("incorrect block or inline boundaries: %q", plain)
	}
}

func TestHTMLWrappedBrackets(t *testing.T) {
	const text = "previousCollection[itemIndex];配列[red][0]"
	for _, body := range []string{
		"<pre>" + text + "</pre>",
		"<table><tr><td>" + text + "</td></tr></table>",
	} {
		for width := 9; width <= 55; width++ {
			got := renderTestHTML(t, body, width)
			plain := tview.NewTextView().SetDynamicColors(true).SetText(got).GetText(true)
			var joined strings.Builder
			for _, line := range strings.Split(plain, "\n") {
				if strings.HasPrefix(line, "│ ") {
					joined.WriteString(strings.TrimRight(strings.TrimPrefix(line, "│ "), " │"))
				}
			}
			if joined.String() != text {
				t.Fatalf("text changed at width %d: %q", width, plain)
			}
		}
	}
}

func TestHTMLTableWidths(t *testing.T) {
	doc, err := readDocument("testdata/report.html")
	if err != nil {
		t.Fatal(err)
	}
	for w := 25; w <= 100; w++ {
		got := renderHTML(doc.page, w)
		var tableWidth int
		for _, line := range strings.Split(got, "\n") {
			if strings.HasPrefix(line, rule+"╭") {
				tableWidth = tview.TaggedStringWidth(line)
			}
			if tableWidth > 0 {
				if l := tview.TaggedStringWidth(line); l != tableWidth || l > w {
					t.Fatalf("width %d, table %d, line %d: %s", w, tableWidth, l, line)
				}
				if strings.HasPrefix(line, rule+"╰") {
					break
				}
			}
		}
		if tableWidth == 0 {
			t.Fatalf("no grid at width %d", w)
		}
	}
	for _, got := range []string{renderHTML(doc.page, 18), renderTestHTML(t, `<table><tr><td colspan="2">公開済み</td></tr></table>`, 70)} {
		if strings.Contains(got, "╭") || !strings.Contains(got, "公開済み") {
			t.Fatal(got)
		}
	}
}

func TestPreviewPane(t *testing.T) {
	app, err := newBrowser("testdata", &webViewWindow{}, &inlinePreview{})
	if err != nil {
		t.Fatal(err)
	}
	screen := tcell.NewSimulationScreen("UTF-8")
	app.SetScreen(screen)
	defer screen.Fini()
	screen.SetSize(90, 32)
	app.ForceDraw()
	tree := app.GetFocus()
	key := func(k tcell.Key, ch rune) {
		e := app.GetInputCapture()(tcell.NewEventKey(k, ch, tcell.ModNone))
		if e != nil {
			app.GetFocus().InputHandler()(e, func(p tview.Primitive) { app.SetFocus(p) })
		}
		app.ForceDraw()
	}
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
