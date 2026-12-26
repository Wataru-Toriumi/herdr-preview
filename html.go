package main

import (
	"fmt"
	"strconv"
	"strings"
	"unicode"

	"github.com/rivo/tview"
	"github.com/rivo/uniseg"
	"golang.org/x/net/html"

	"github.com/Wataru-Toriumi/herdr-preview/internal/theme"
)

// No scripts, stylesheets or image URLs are evaluated when a file is selected.
type htmlRenderer struct {
	out     strings.Builder
	pending strings.Builder
	style   string
	width   int
	breaks  int // Defer block margins so adjacent margins collapse.
	space   bool
	indent  int
}

func renderHTML(page *html.Node, width int) string {
	r := htmlRenderer{width: max(width, 1)}
	r.visit(page, "")
	r.flushText()
	if r.out.Len() == 0 {
		return "表示する内容がありません。"
	}
	return r.out.String()
}

func attr(n *html.Node, key string) (string, bool) {
	for _, a := range n.Attr {
		if a.Key == key {
			return a.Val, true
		}
	}
	return "", false
}

func hidden(n *html.Node) bool {
	if n.Type != html.ElementNode {
		return false
	}
	switch n.Data {
	case "head", "style", "script", "template", "noscript", "iframe":
		return true
	}
	_, hide := attr(n, "hidden")
	return hide
}

func clean(s string) string {
	return strings.Map(func(c rune) rune {
		if unicode.IsControl(c) && c != '\n' && c != '\t' && c != '\r' {
			return -1
		}
		return c
	}, s)
}

func (r *htmlRenderer) gap(n int) {
	r.flushText()
	r.breaks = max(r.breaks, n)
	r.space = false
}

func (r *htmlRenderer) write(tagged string) {
	r.flushText()
	r.emit(tagged)
}

func (r *htmlRenderer) emit(tagged string) {
	if r.breaks > 0 && r.out.Len() > 0 {
		r.out.WriteString(strings.Repeat("\n", r.breaks))
		r.out.WriteString(strings.Repeat(" ", r.indent))
	} else if r.space && r.out.Len() > 0 {
		r.out.WriteByte(' ')
	}
	r.space = false
	r.breaks = 0
	r.out.WriteString(tagged)
}

func (r *htmlRenderer) text(s, style string) {
	// Adjacent inline nodes can form a tview tag, e.g. [<span>ERROR</span>].
	// Escape the whole run once its style or block changes.
	if style != r.style {
		r.flushText()
		r.style = style
	}
	r.pending.WriteString(s)
}

func (r *htmlRenderer) flushText() {
	if r.pending.Len() == 0 {
		return
	}
	s := clean(r.pending.String())
	r.pending.Reset()
	trim := strings.TrimSpace(s)
	if trim == "" {
		r.space = r.space || len(s) > 0
		return
	}
	r.space = r.space || !strings.HasPrefix(s, trim)
	content := tview.Escape(strings.Join(strings.Fields(trim), " "))
	if r.style != "" {
		content = r.style + content + theme.Reset
		// tcell tracks underline style separately from the attribute mask.
		// A normal tview reset alone leaves subsequent text underlined.
		if strings.Contains(r.style, "::u]") {
			content += "[::U]"
		}
	}
	r.emit(content)
	r.space = !strings.HasSuffix(s, trim)
}

func (r *htmlRenderer) visit(n *html.Node, style string) {
	if n.Type == html.TextNode {
		r.text(n.Data, style)
		return
	}
	if hidden(n) || (n.Type != html.ElementNode && n.Type != html.DocumentNode) {
		return
	}

	// Bound repeated style tags in deeply nested formatting elements.
	if len(style) > 128 {
		style = ""
	}
	margin := 0
	switch n.Data {
	case "h1", "h2", "h3", "h4", "h5", "h6":
		r.gap(2)
		switch n.Data {
		case "h1":
			r.write(theme.H1Marker + theme.Reset)
			style = theme.H1Style
		case "h2":
			r.write(theme.H2Marker + theme.Reset)
			style = theme.H2Style
		case "h3":
			r.write(theme.H3Marker + theme.Reset)
			style = theme.H3Style
		default:
			style = theme.HeadingStyle
		}
		r.children(n, style)
		r.gap(1)
		return
	case "p", "article", "section", "header", "footer", "figure", "dl":
		margin = 2
	case "div", "nav", "main", "aside", "address", "details", "fieldset":
		margin = 1
	case "dt", "summary", "legend":
		margin = 1
		style += theme.LabelStyle
	case "dd":
		margin = 1
		style += theme.Muted
	case "br":
		r.gap(1)
		return
	case "hr":
		r.gap(2)
		r.write(theme.Rule + strings.Repeat("─", min(r.width-r.indent, 100)) + theme.Reset)
		r.gap(2)
		return
	case "strong", "b":
		style += "[::b]"
	case "em", "i", "cite":
		style += "[::i]"
	case "del", "s":
		style += "[::s]"
	case "u", "ins":
		style += "[::u]"
	case "mark":
		style += theme.MarkStyle
	case "kbd":
		style += theme.KeyStyle
	case "code", "samp", "var":
		style += theme.CodeStyle
	case "a":
		href, _ := attr(n, "href")
		if href != "" {
			r.children(n, style+theme.LinkStyle)
			if !strings.HasPrefix(href, "data:") && !strings.HasPrefix(href, "javascript:") && href != plainText(n) {
				r.text(" ("+href+")", theme.Muted)
			}
			return
		}
	case "button":
		style += theme.ButtonStyle
	case "input":
		kind, _ := attr(n, "type")
		if kind == "checkbox" || kind == "radio" {
			_, checked := attr(n, "checked")
			if checked {
				r.write(theme.Accent + "☑" + theme.Reset)
			} else {
				r.write(theme.Muted + "☐" + theme.Reset)
			}
		}
		return
	case "img":
		alt, ok := attr(n, "alt")
		if !ok {
			alt = "画像"
		}
		if alt != "" {
			r.text("▧ "+alt, theme.Muted)
		}
		return
	case "figcaption":
		margin = 1
		style += theme.Muted
	case "small":
		style += theme.Muted
	case "blockquote", "pre":
		r.gap(2)
		r.panel(n)
		r.gap(2)
		return
	case "ul", "ol":
		r.list(n, style)
		return
	case "table":
		r.gap(2)
		r.table(parseTable(n))
		r.gap(2)
		return
	}
	if margin > 0 {
		r.gap(margin)
	}
	r.children(n, style)
	if margin > 0 {
		r.gap(margin)
	}
}

func (r *htmlRenderer) children(n *html.Node, style string) {
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		r.visit(c, style)
	}
}

func (r *htmlRenderer) list(n *html.Node, style string) {
	margin := 1
	if r.indent == 0 {
		margin = 2
	}
	r.gap(margin)
	start, _ := attr(n, "start")
	num, err := strconv.Atoi(start)
	if err != nil {
		num = 1
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if c.Type != html.ElementNode || hidden(c) {
			continue
		}
		if c.Data != "li" {
			r.visit(c, style)
			continue
		}
		r.gap(1)
		bullet := "• "
		if n.Data == "ol" {
			bullet = fmt.Sprintf("%d. ", num)
			num++
		}
		r.write(theme.Accent + bullet + theme.Reset)
		old := r.indent
		r.indent = min(old+2, r.width/3, 16)
		r.children(c, style)
		r.flushText()
		r.indent = old
	}
	r.gap(margin)
}

// Collect literal text for fixed-width regions without interpreting markup.
func plainText(n *html.Node) string {
	var b strings.Builder
	var walk func(*html.Node)
	walk = func(c *html.Node) {
		if hidden(c) {
			return
		}
		if c.Type == html.TextNode {
			b.WriteString(c.Data)
		}
		if c.Type == html.ElementNode && c != n {
			switch c.Data {
			case "br", "hr":
				b.WriteByte('\n')
			case "p", "div", "li", "ul", "ol", "dl", "dt", "dd", "pre", "blockquote",
				"table", "tr", "td", "th", "caption", "h1", "h2", "h3", "h4", "h5", "h6",
				"section", "article", "header", "footer", "nav", "aside", "main", "figure", "figcaption",
				"address", "details", "summary", "fieldset", "legend":
				b.WriteByte('\n')
				defer b.WriteByte('\n')
			case "img":
				alt, _ := attr(c, "alt")
				b.WriteString(alt)
			}
		}
		for child := c.FirstChild; child != nil; child = child.NextSibling {
			walk(child)
		}
	}
	walk(n)
	return clean(b.String())
}

// Wrap literal text before adding tview escapes. A line break inside an
// escape sequence would turn its extra bracket into visible content.
func wrapText(text string, width int) []string {
	var lines []string
	start, used := 0, 0
	lastBreak, breakWidth := 0, 0
	clusters := uniseg.NewGraphemes(text)
	for clusters.Next() {
		from, to := clusters.Positions()
		if used+clusters.Width() > width {
			if lastBreak <= start || used-breakWidth+clusters.Width() > width {
				lastBreak, breakWidth = from, used
			}
			lines = append(lines, text[start:lastBreak])
			start = lastBreak
			used -= breakWidth
		}
		used += clusters.Width()
		if clusters.LineBreak() == uniseg.LineCanBreak {
			lastBreak, breakWidth = to, used
		}
	}
	return append(lines, text[start:])
}

func (r *htmlRenderer) panel(n *html.Node) {
	value := plainText(n)
	bar, style := theme.Accent+"▎ ", theme.QuoteStyle
	if n.Data == "pre" {
		bar, style = theme.Rule+"│ ", theme.PreStyle
		value = strings.ReplaceAll(value, "\t", "    ")
	} else {
		value = strings.Join(strings.Fields(value), " ")
	}
	for _, line := range strings.Split(strings.Trim(value, "\n"), "\n") {
		for _, part := range wrapText(line, max(2, r.width-r.indent-2)) {
			r.gap(1)
			r.write(bar + style + tview.Escape(part) + theme.Reset)
		}
	}
}
