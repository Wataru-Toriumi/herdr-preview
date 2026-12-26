package main

import (
	"slices"
	"strings"
	"testing"

	"github.com/rivo/tview"

	"github.com/Wataru-Toriumi/herdr-preview/internal/document"
	"github.com/Wataru-Toriumi/herdr-preview/internal/theme"
)

func TestHTMLTableWidths(t *testing.T) {
	doc, err := document.Read("testdata/report.html")
	if err != nil {
		t.Fatal(err)
	}
	for w := 25; w <= 100; w++ {
		got := renderHTML(doc.HTML, w)
		var tableWidth int
		for _, line := range strings.Split(got, "\n") {
			if strings.HasPrefix(line, theme.Rule+"╭") {
				tableWidth = tview.TaggedStringWidth(line)
			}
			if tableWidth > 0 {
				if l := tview.TaggedStringWidth(line); l != tableWidth || l > w {
					t.Fatalf("width %d, table %d, line %d: %s", w, tableWidth, l, line)
				}
				if strings.HasPrefix(line, theme.Rule+"╰") {
					break
				}
			}
		}
		if tableWidth == 0 {
			t.Fatalf("no grid at width %d", w)
		}
	}
	for _, got := range []string{renderHTML(doc.HTML, 18), renderTestHTML(t, `<table><tr><td colspan="2">公開済み</td></tr></table>`, 70)} {
		if strings.Contains(got, "╭") || !strings.Contains(got, "公開済み") {
			t.Fatal(got)
		}
	}
}

func TestHTMLTableVisibleRows(t *testing.T) {
	const body = `<table>
		<caption>Summary</caption>
		<thead hidden><tr><th>hidden</th></tr></thead>
		<tbody>
			<tr hidden><td>hidden</td></tr>
			<tr><td hidden colspan="2">hidden</td><th>Key</th><th>Value</th></tr>
			<tr><td>outer<table><tr><td>A</td><td>B</td></tr></table></td><td>ok</td></tr>
		</tbody>
		<tfoot><tr><td>end</td></tr></tfoot>
	</table>`
	got := renderTestHTML(t, body, 60)
	plain := tview.NewTextView().SetDynamicColors(true).SetText(got).GetText(true)
	want := strings.Join([]string{
		"Summary",
		"╭───────────┬───────╮",
		"│ Key       │ Value │",
		"├───────────┼───────┤",
		"│ outer A B │ ok    │",
		"│ end       │       │",
		"╰───────────┴───────╯",
	}, "\n")
	if plain != want {
		t.Fatalf("got:\n%s\nwant:\n%s", plain, want)
	}
}

func TestHTMLTableWithoutRows(t *testing.T) {
	const body = `<table><caption>Summary</caption><tr hidden><td>skip</td></tr></table>`
	got := renderTestHTML(t, body, 60)
	if got != theme.Muted+"Summary"+theme.Reset {
		t.Fatalf("expected only the caption, got %q", got)
	}
}

func TestHTMLTableDisplayMode(t *testing.T) {
	const table = `<table><tr><td rowspan="1">一</td><td>二</td></tr></table>`
	const indented = "<ul><li>" + table + "</li></ul>"
	for _, tc := range []struct {
		body  string
		width int
		grid  bool
	}{
		{table, 16, false}, {table, 17, true},
		{indented, 18, false}, {indented, 19, true},
		{strings.Replace(table, `rowspan="1"`, `rowspan="2"`, 1), 80, false},
	} {
		got := renderTestHTML(t, tc.body, tc.width)
		grid := strings.Contains(got, "╭")
		stacked := strings.Contains(got, "一  ·  二")
		if grid != tc.grid || stacked != !tc.grid {
			t.Errorf("unexpected table at width %d: %q", tc.width, got)
		}
	}
}

func TestTableColumnWidths(t *testing.T) {
	table := htmlTable{rows: []tableRow{
		{cells: []string{"ID", "名前", "備考"}},
		{cells: []string{"1", "日本語", strings.Repeat("x", 150)}},
	}}
	for _, tc := range []struct {
		width int
		want  []int
	}{
		{24, nil},            // Too narrow for three columns.
		{25, []int{2, 6, 7}}, // Short columns leave room for the long one.
		{120, []int{2, 6, 102}},
		{200, []int{2, 6, 102}}, // The grid never exceeds 120 cells.
	} {
		if got := table.columnWidths(tc.width); !slices.Equal(got, tc.want) {
			t.Errorf("width %d: got %v, want %v", tc.width, got, tc.want)
		}
	}
}
