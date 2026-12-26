package main

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/chromedp/cdproto/dom"
	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/cdproto/target"
	"github.com/chromedp/chromedp"
	"github.com/gdamore/tcell/v2"

	"github.com/Wataru-Toriumi/herdr-preview/internal/document"
)

func TestChromeWindow(t *testing.T) {
	var ctx context.Context
	if os.Getenv("HERDR_PREVIEW_TEST_WINDOW") == "1" {
		browser, stop := newAppBrowser(context.Background())
		t.Cleanup(stop)
		if err := chromedp.Run(browser); err != nil {
			t.Fatal(err)
		}
		ctx = browser
	} else {
		ctx = testBrowser(t)
	}

	root := t.TempDir()
	name := "例 #1.html"
	for file, data := range map[string]string{
		"local.css": `body {color: rgb(18, 52, 86)}
			@media (display-mode: standalone) { body { padding-top: 7px } }`,
		"image.svg": `<svg xmlns="http://www.w3.org/2000/svg" width="35" height="10"></svg>`,
		name: `<!doctype html><meta charset="utf-8"><link rel="stylesheet" href="local.css">
			<a href="other.html" target="_blank">link</a><img src="image.svg">
			<pre class="mermaid">not-a-diagram</pre>
			<div class="mermaid">flowchart LR
			A--&gt;B</div>
			<pre><code class="language-mermaid">sequenceDiagram
			Alice-&gt;&gt;Bob: Hello</code></pre>`,
	} {
		if err := os.WriteFile(filepath.Join(root, file), []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	path := filepath.Join(root, name)
	doc, err := document.Read(path)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- showWindow(ctx, path, doc) }()
	tab := inspectTab(t, ctx)
	for {
		select {
		case err := <-done:
			t.Fatalf("window closed before rendering: %v", err)
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		case <-time.After(50 * time.Millisecond):
		}
		info, err := target.GetTargetInfo().Do(tab)
		if err == nil && info.Title == name+" — Herdr Preview" {
			break
		}
	}
	if len(nodes(t, tab, "a[href]")) != 0 || len(nodes(t, tab, ".herdr-diagram img")) != 2 || len(nodes(t, tab, "pre.mermaid")) != 1 {
		t.Fatal("unexpected links or diagrams")
	}
	if got := computed(t, tab, "body", "color"); got != "rgb(18, 52, 86)" {
		t.Errorf("local CSS: %s", got)
	}
	if os.Getenv("HERDR_PREVIEW_TEST_WINDOW") == "1" && computed(t, tab, "body", "padding-top") != "7px" {
		t.Error("expected a standalone Chrome window")
	}
	box, err := dom.GetBoxModel().WithNodeID(nodeID(t, tab, "img[src='image.svg']")).Do(tab)
	if err != nil || box.Width != 35 {
		t.Fatalf("local SVG not loaded: %v, %v", box, err)
	}
	if err := page.Close().Do(tab); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("window did not close")
	}
}

func TestEscapeClosesWindowFromTerminal(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	window := &webViewWindow{cancel: cancel, done: ctx.Done()}
	ui, err := newBrowser("testdata", window, &inlinePreview{})
	if err != nil {
		t.Fatal(err)
	}
	key := tcell.NewEventKey(tcell.KeyEsc, 0, tcell.ModNone)
	if ui.app.GetInputCapture()(key) != nil || ctx.Err() == nil {
		t.Fatal("Escape did not close the window")
	}
}
