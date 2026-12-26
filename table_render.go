package main

import (
	"strings"

	"github.com/rivo/tview"
	"github.com/rivo/uniseg"
)

func (r *htmlRenderer) table(table htmlTable) {
	for _, caption := range table.captions {
		r.text(caption, muted)
		r.gap(1)
	}
	if len(table.rows) == 0 {
		return
	}
	widths := table.columnWidths(r.width - r.indent)
	if widths == nil {
		r.stackedTable(table.rows)
		return
	}
	r.tableGrid(table.rows, widths)
}

func (r *htmlRenderer) stackedTable(rows []tableRow) {
	for _, row := range rows {
		r.gap(1)
		style := rule + "▏ " + reset
		if row.header {
			style += "[#8ff4e4::b]"
		}
		r.write(style + tview.Escape(strings.Join(row.cells, "  ·  ")) + reset)
	}
}

func (r *htmlRenderer) tableGrid(rows []tableRow, widths []int) {
	parts := make([]string, len(widths))
	for i, w := range widths {
		parts[i] = strings.Repeat("─", w+2)
	}
	border := func(start, join, end string) {
		r.gap(1)
		r.write(rule + start + strings.Join(parts, join) + end + reset)
	}
	border("╭", "┬", "╮")
	for i, row := range rows {
		style := "[#d0dbe9:#18212d]"
		if row.header {
			style = "[#a4e9e5:#20313e:b]"
		} else if i%2 == 0 {
			style = "[#d0dbe9:#151e29]"
		}
		r.gridRow(row.cells, widths, style)
		if row.header && i+1 < len(rows) {
			border("├", "┼", "┤")
		}
	}
	border("╰", "┴", "╯")
}

func (r *htmlRenderer) gridRow(cells []string, widths []int, style string) {
	lines := make([][]string, len(widths))
	height := 1
	for i, cell := range cells {
		lines[i] = wrapText(cell, widths[i])
		height = max(height, len(lines[i]))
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
}
