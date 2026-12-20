package main

import (
	"bytes"
	"context"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"

	"github.com/chromedp/chromedp"
)

func TestChromePreview(t *testing.T) {
	if os.Getenv("HERDR_PREVIEW_TEST_CHROME") != "1" {
		t.Skip("set HERDR_PREVIEW_TEST_CHROME=1 to run with local Chrome")
	}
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
	ctx, stop := chromedp.NewContext(context.Background())
	defer stop()
	if err := chromedp.Run(ctx); err != nil {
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
