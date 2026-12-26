package main

import (
	"strings"

	"github.com/rivo/uniseg"
	"golang.org/x/net/html"
)

type htmlTable struct {
	captions []string
	rows     []tableRow
	hasSpans bool
}

type tableRow struct {
	cells  []string
	header bool
}

// Read only this table and its row groups. Nested tables contribute their
// text to the containing cell.
func parseTable(n *html.Node) htmlTable {
	var table htmlTable
	for child := range n.ChildNodes() {
		if child.Type != html.ElementNode || hidden(child) {
			continue
		}
		switch child.Data {
		case "caption":
			table.captions = append(table.captions, plainText(child))
		case "tr":
			table.addRow(child)
		case "thead", "tbody", "tfoot":
			for row := range child.ChildNodes() {
				if row.Type == html.ElementNode && row.Data == "tr" && !hidden(row) {
					table.addRow(row)
				}
			}
		}
	}
	return table
}

func (table *htmlTable) addRow(node *html.Node) {
	var row tableRow
	for c := range node.ChildNodes() {
		if c.Type != html.ElementNode || (c.Data != "td" && c.Data != "th") || hidden(c) {
			continue
		}
		for _, a := range c.Attr {
			if (a.Key == "rowspan" || a.Key == "colspan") && a.Val != "1" {
				table.hasSpans = true
			}
		}
		if c.Data == "th" && len(table.rows) == 0 {
			row.header = true
		}
		cell := strings.Join(strings.Fields(plainText(c)), " ")
		row.cells = append(row.cells, cell)
	}
	if len(row.cells) > 0 {
		table.rows = append(table.rows, row)
	}
}

// columnWidths returns nil when the table needs stacked rows.
func (table htmlTable) columnWidths(width int) []int {
	const (
		maxWidth        = 120
		minColumnBudget = 5
	)
	if table.hasSpans {
		return nil
	}
	var widths []int
	for _, row := range table.rows {
		for i, cell := range row.cells {
			if i == len(widths) {
				widths = append(widths, 2)
			}
			widths[i] = max(widths[i], uniseg.StringWidth(cell))
		}
	}
	// Reserve two spaces per cell, a separator per column and the left border.
	available := min(width, maxWidth) - 3*len(widths) - 1
	if available < minColumnBudget*len(widths) {
		return nil
	}
	// Cap the longest columns first so small values stay on one line.
	for limit := maxWidth; limit >= minColumnBudget; limit-- {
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
	return widths
}
