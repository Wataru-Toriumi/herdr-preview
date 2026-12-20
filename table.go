package main

import (
	"strings"

	"github.com/rivo/tview"
	"github.com/rivo/uniseg"
	"golang.org/x/net/html"
)

type tableRow struct {
	cells  []string
	header bool
}

func (r *htmlRenderer) table(n *html.Node) {
	var rows []tableRow
	var widths []int
	stack := false
	for node := range n.Descendants() {
		if node.Type != html.ElementNode || (node.Data != "tr" && node.Data != "caption") || hidden(node) {
			continue
		}
		parent := node.Parent
		if parent != n && !hidden(parent) && (parent.Data == "thead" || parent.Data == "tbody" || parent.Data == "tfoot") {
			parent = parent.Parent
		}
		if parent != n {
			continue
		}
		if node.Data == "caption" {
			r.text(plainText(node), muted)
			r.gap(1)
			continue
		}
		row := tableRow{}
		for c := node.FirstChild; c != nil; c = c.NextSibling {
			if c.Type != html.ElementNode || (c.Data != "td" && c.Data != "th") || hidden(c) {
				continue
			}
			for _, attr := range c.Attr {
				if (attr.Key == "rowspan" || attr.Key == "colspan") && attr.Val != "1" {
					stack = true
				}
			}
			if c.Data == "th" && len(rows) == 0 {
				row.header = true
			}
			cell := strings.Join(strings.Fields(plainText(c)), " ")
			i := len(row.cells)
			if i == len(widths) {
				widths = append(widths, 2)
			}
			widths[i] = max(widths[i], uniseg.StringWidth(cell))
			row.cells = append(row.cells, cell)
		}
		if len(row.cells) > 0 {
			rows = append(rows, row)
		}
	}
	if len(rows) == 0 {
		return
	}

	// Allow for padding and separators. Switch to stacked rows when columns
	// would be too narrow, or spans make a rectangular grid misleading.
	available := min(r.width-r.indent, 120) - 3*len(widths) - 1
	if stack || available < 5*len(widths) {
		for _, row := range rows {
			r.gap(1)
			style := rule + "▏ " + reset
			if row.header {
				style += "[#8ff4e4::b]"
			}
			r.write(style + tview.Escape(strings.Join(row.cells, "  ·  ")) + reset)
		}
		return
	}
	// Cap the longest columns first so small values stay on one line.
	for limit := 120; limit >= 5; limit-- {
		total := 0
		for _, w := range widths {
			total += min(w, limit)
		}
		if total <= available {
			for i, w := range widths {
				widths[i] = min(w, limit)
			}
			break
		}
	}
	border := func(start, join, end string) {
		parts := make([]string, len(widths))
		for i, w := range widths {
			parts[i] = strings.Repeat("─", w+2)
		}
		r.gap(1)
		r.write(rule + start + strings.Join(parts, join) + end + reset)
	}
	border("╭", "┬", "╮")
	for j, row := range rows {
		lines := make([][]string, len(widths))
		height := 1
		for i, cell := range row.cells {
			lines[i] = wrapText(cell, widths[i])
			height = max(height, len(lines[i]))
		}
		style := "[#d0dbe9:#18212d]"
		if row.header {
			style = "[#a4e9e5:#20313e:b]"
		} else if j%2 == 0 {
			style = "[#d0dbe9:#151e29]"
		}
		for y := 0; y < height; y++ {
			r.gap(1)
			r.write(rule + "│")
			for i, w := range widths {
				cell := ""
				if y < len(lines[i]) {
					cell = lines[i][y]
				}
				padding := strings.Repeat(" ", max(0, w+1-uniseg.StringWidth(cell)))
				r.write(style + " " + tview.Escape(cell) + padding + reset + rule + "│")
			}
			r.write(reset)
		}
		if row.header && j+1 < len(rows) {
			border("├", "┼", "┤")
		}
	}
	border("╰", "┴", "╯")
}
