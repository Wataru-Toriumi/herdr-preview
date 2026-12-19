package main

import (
	"fmt"
	"strconv"
	"strings"
	"unicode"

	"github.com/rivo/tview"
	"golang.org/x/net/html"
)

// Only the renderer emits tview tags. No scripts, stylesheets or image URLs
// are evaluated when a file is selected.
const (
	reset  = "[-:-:-]"
	accent = "[#64d9ce]"
	muted  = "[#8a9cb6]"
	rule   = "[#526581]"
)

type htmlRenderer struct {
	out    strings.Builder
	width  int
	breaks int // Defer block margins so adjacent margins collapse.
	space  bool
	indent int
}

func renderHTML(page *html.Node, width int) string {
	r := htmlRenderer{width: max(width, 1)}
	r.visit(page, "")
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
	r.breaks = max(r.breaks, n)
	r.space = false
}

func (r *htmlRenderer) write(tagged string) {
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
	s = clean(s)
	trim := strings.TrimSpace(s)
	if trim == "" {
		r.space = r.space || len(s) > 0
		return
	}
	r.space = r.space || !strings.HasPrefix(s, trim)
	content := tview.Escape(strings.Join(strings.Fields(trim), " "))
	if style != "" {
		content = style + content + reset
	}
	r.write(content)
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
			r.write("[#102234:#64d9ce:b] ◆ " + reset + " ")
			style = "[#8ff4e4::b]"
		case "h2":
			r.write(accent + "▌ " + reset)
			style = "[#90bcff::b]"
		default:
			style = "[#cfb0ff::b]"
		}
		r.children(n, style)
		r.gap(1)
		return
	case "p", "article", "section", "header", "footer", "figure", "dl":
		margin = 2
	case "div", "nav", "main", "aside", "address", "summary", "details", "dd":
		margin = 1
	case "dt":
		margin = 1
		style += "[::b]"
	case "br":
		r.gap(1)
		return
	case "hr":
		r.gap(2)
		r.write(rule + strings.Repeat("─", min(r.width-r.indent, 100)) + reset)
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
		style += "[#201c15:#ffce78:b]"
	case "kbd", "code", "samp":
		style += "[#ffcc8a:#302b30]"
	case "a":
		href, _ := attr(n, "href")
		if href != "" {
			r.children(n, style+"[#81bcff::u]")
			if !strings.HasPrefix(href, "data:") && !strings.HasPrefix(href, "javascript:") && href != plainText(n) {
				r.text(" ("+href+")", muted)
			}
			return
		}
	case "button":
		style += "[#d8f4ff:#284761:b]"
	case "input":
		kind, _ := attr(n, "type")
		if kind == "checkbox" || kind == "radio" {
			_, checked := attr(n, "checked")
			if checked {
				r.write(accent + "☑" + reset)
			} else {
				r.write(muted + "☐" + reset)
			}
		}
		return
	case "img":
		alt, ok := attr(n, "alt")
		if !ok {
			alt = "画像"
		}
		if alt != "" {
			r.text("▧ "+alt, muted)
		}
		return
	case "figcaption", "small":
		style += muted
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
		r.table(n)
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
		r.write(accent + bullet + reset)
		old := r.indent
		r.indent = min(old+2, r.width/3, 16)
		r.children(c, style)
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
		if c.Type == html.ElementNode {
			switch c.Data {
			case "br", "p", "div", "li":
				b.WriteByte('\n')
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

func (r *htmlRenderer) panel(n *html.Node) {
	value := plainText(n)
	bar, style := accent+"▎ ", "[#c0ccdf::i]"
	if n.Data == "pre" {
		bar, style = rule+"│ ", "[#ffcc8a:#202737]"
		value = strings.ReplaceAll(value, "\t", "    ")
	} else {
		value = strings.Join(strings.Fields(value), " ")
	}
	for _, line := range strings.Split(strings.Trim(value, "\n"), "\n") {
		for _, part := range tview.WordWrap(tview.Escape(line), max(2, r.width-r.indent-2)) {
			r.gap(1)
			r.write(bar + style + part + reset)
		}
	}
}
