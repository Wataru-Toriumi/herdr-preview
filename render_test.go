package main

import (
	"bytes"
	"context"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/cdproto/css"
	"github.com/chromedp/cdproto/dom"
	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/chromedp"

	"github.com/Wataru-Toriumi/herdr-preview/internal/document"
)

func testBrowser(t *testing.T) context.Context {
	t.Helper()
	if os.Getenv("HERDR_PREVIEW_TEST_CHROME") != "1" {
		t.Skip("set HERDR_PREVIEW_TEST_CHROME=1 to run with local Chrome")
	}
	ctx, stop := chromedp.NewContext(context.Background())
	t.Cleanup(stop)
	if err := chromedp.Run(ctx); err != nil {
		t.Fatal(err)
	}
	return ctx
}

func inspectTab(t *testing.T, ctx context.Context) context.Context {
	t.Helper()
	ctx = cdp.WithExecutor(ctx, chromedp.FromContext(ctx).Target)
	if err := css.Enable().Do(ctx); err != nil {
		t.Fatal(err)
	}
	return ctx
}

func nodes(t *testing.T, ctx context.Context, selector string) []cdp.NodeID {
	t.Helper()
	// Use chromedp's current frame. A document update can invalidate a
	// separately fetched root ID between GetDocument and QuerySelectorAll.
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	var ids []cdp.NodeID
	if err := chromedp.NodeIDs(selector, &ids, chromedp.ByQueryAll, chromedp.AtLeast(0)).Do(ctx); err != nil {
		t.Fatalf("query %q: %v", selector, err)
	}
	return ids
}

func nodeID(t *testing.T, ctx context.Context, selector string) cdp.NodeID {
	t.Helper()
	ids := nodes(t, ctx, selector)
	if len(ids) != 1 {
		t.Fatalf("expected one %s, got %d", selector, len(ids))
	}
	return ids[0]
}

func computed(t *testing.T, ctx context.Context, selector, property string) string {
	t.Helper()
	props, err := css.GetComputedStyleForNode(nodeID(t, ctx, selector)).Do(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range props {
		if p.Name == property {
			return p.Value
		}
	}
	t.Fatalf("missing %s on %s", property, selector)
	return ""
}

func checkWidth(t *testing.T, ctx context.Context, width int) {
	t.Helper()
	if _, err := capturePage(ctx, viewport{width: width, height: 600}); err != nil {
		t.Fatal(err)
	}
	_, _, _, _, _, size, err := page.GetLayoutMetrics().Do(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if size.Width > float64(width) {
		t.Errorf("content %.1fpx exceeds viewport %dpx", size.Width, width)
	}
}

func TestChromeMarkdownLayout(t *testing.T) {
	ctx := testBrowser(t)
	long := strings.Repeat("abcdefgh", 20)
	doc := document.Content{Markdown: "# 見出し\n\n~~~go\n" + long + "\n~~~\n\n" +
		"| 項目 | 値 |\n| --- | ---: |\n| " + long + " | 123 |\n\n> 引用\n\n~~~mermaid\nflowchart LR\nA-->B\n~~~"}
	if err := loadPreview(ctx, filepath.Join(t.TempDir(), "例 #1.md"), doc); err != nil {
		t.Fatal(err)
	}
	tab := inspectTab(t, ctx)
	for _, width := range []int{320, 1200} {
		checkWidth(t, tab, width)
		if got := computed(t, tab, "td:last-child", "text-align"); got != "right" {
			t.Errorf("column alignment: %s", got)
		}
		box, err := dom.GetBoxModel().WithNodeID(nodeID(t, tab, ".herdr-diagram img")).Do(tab)
		if err != nil {
			t.Fatal(err)
		}
		if box.Width < 100 || box.Height < 30 {
			t.Errorf("diagram not rendered: %dx%d", box.Width, box.Height)
		}
	}
}

func TestChromePreview(t *testing.T) {
	ctx := testBrowser(t)
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
	}))
	defer server.Close()
	root := t.TempDir()
	source := filepath.Join(root, "例 #1.html")
	body := `<!doctype html><link rel="stylesheet" href="local.css">
		<body><img src="` + server.URL + `/external.png"></body>`
	if err := os.WriteFile(source, []byte(body), 0600); err != nil {
		t.Fatal(err)
	}
	style := "body { margin:0; height:800px; background:linear-gradient(red 50%, blue 50%); }"
	if err := os.WriteFile(filepath.Join(root, "local.css"), []byte(style), 0600); err != nil {
		t.Fatal(err)
	}
	doc, err := document.Read(source)
	if err != nil {
		t.Fatal(err)
	}
	if err := loadPreview(ctx, source, doc); err != nil {
		t.Fatal(err)
	}
	for _, v := range []viewport{{320, 200, 0}, {480, 240, 500}, {480, 240, 9999}, {320, 200, 0}} {
		frame, err := capturePage(ctx, v)
		if err != nil {
			t.Fatal(err)
		}
		img, err := png.Decode(bytes.NewReader(frame.png))
		if err != nil {
			t.Fatal(err)
		}
		if img.Bounds().Dx() != v.width || img.Bounds().Dy() != v.height || frame.maxOffset != 800-v.height {
			t.Fatalf("unexpected viewport %v, max offset %d", img.Bounds(), frame.maxOffset)
		}
		r, _, b, _ := img.At(100, 100).RGBA()
		if (v.offset == 0 && r <= b) || (v.offset > 0 && b <= r) {
			t.Fatalf("unexpected page color at scroll offset %d", v.offset)
		}
	}
	if requests.Load() != 0 {
		t.Error("preview loaded external resources")
	}
}

func TestChromeHTMLTheme(t *testing.T) {
	ctx := testBrowser(t)
	report, err := filepath.Abs("testdata/report.html")
	if err != nil {
		t.Fatal(err)
	}
	doc, err := document.Read(report)
	if err != nil {
		t.Fatal(err)
	}
	if err := loadPreview(ctx, report, doc); err != nil {
		t.Fatal(err)
	}
	tab := inspectTab(t, ctx)
	for _, width := range []int{320, 1200} {
		checkWidth(t, tab, width)
		if computed(t, tab, "html", "color-scheme") != "dark" || computed(t, tab, "kbd", "border-bottom-width") == "0px" {
			t.Errorf("missing theme at %dpx", width)
		}
	}
}
