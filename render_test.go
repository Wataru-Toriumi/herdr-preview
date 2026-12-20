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

	"github.com/chromedp/chromedp"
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

func TestChromeMarkdownLayout(t *testing.T) {
	ctx := testBrowser(t)
	long := strings.Repeat("abcdefgh", 20)
	doc := document{markdown: "# 見出し\n\n~~~go\n" + long + "\n~~~\n\n" +
		"| 項目 | 値 |\n| --- | ---: |\n| " + long + " | 123 |\n\n> 引用"}
	err := withPageSource(filepath.Join(t.TempDir(), "例.md"), doc, func(source string) error {
		for i, width := range []int{320, 1200} {
			if _, err := capturePage(ctx, source, viewport{width: width, height: 600}, i == 0); err != nil {
				return err
			}
			var fits bool
			err := chromedp.Run(ctx, chromedp.Evaluate(`
				document.documentElement.scrollWidth <= innerWidth &&
				['pre code', 'table', 'blockquote'].every(selector => {
					const node = document.querySelector(selector);
					return node.scrollWidth <= node.clientWidth;
				}) && getComputedStyle(document.querySelector('td:last-child')).textAlign === 'right'
			`, &fits))
			if err != nil {
				return err
			}
			if !fits {
				t.Errorf("Markdown content overflowed or lost column alignment at width %d", width)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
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
		<body><img src="` + server.URL + `/external.png">
		<script>document.body.style.background = 'black'</script></body>`
	if err := os.WriteFile(source, []byte(body), 0600); err != nil {
		t.Fatal(err)
	}
	css := "body { margin:0; height:800px; background:linear-gradient(red 50%, blue 50%); }"
	if err := os.WriteFile(filepath.Join(root, "local.css"), []byte(css), 0600); err != nil {
		t.Fatal(err)
	}
	for _, v := range []viewport{{320, 200, 0}, {480, 240, 500}} {
		frame, err := capturePage(ctx, source, v, v.offset == 0)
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
	for i, width := range []int{320, 1200} {
		if _, err := capturePage(ctx, report, viewport{width: width, height: 600}, i == 0); err != nil {
			t.Fatal(err)
		}
		var fits bool
		err := chromedp.Run(ctx, chromedp.Evaluate(`
			getComputedStyle(document.documentElement).colorScheme === 'dark' &&
			document.documentElement.scrollWidth <= innerWidth &&
			getComputedStyle(document.querySelector('kbd')).borderBottomWidth !== '0px'
		`, &fits))
		if err != nil {
			t.Fatal(err)
		}
		if !fits {
			t.Errorf("expected themed HTML to fit the %dpx viewport", width)
		}
	}

	for _, body := range []string{
		`<style>body {color: navy}</style>`,
		`<link rel="stylesheet" href="missing.css">`,
		`<p style="color: navy">Text</p>`,
		`<body bgcolor="white">`,
	} {
		path := filepath.Join(t.TempDir(), "styled.html")
		if err := os.WriteFile(path, []byte("<!doctype html>"+body), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := capturePage(ctx, path, viewport{width: 480, height: 300}, true); err != nil {
			t.Fatal(err)
		}
		var themed bool
		if err := chromedp.Run(ctx, chromedp.Evaluate(`document.documentElement.hasAttribute('data-herdr-html')`, &themed)); err != nil {
			t.Fatal(err)
		}
		if themed {
			t.Errorf("overrode page styling for %s", body)
		}
	}
}
