package main

import (
	"bytes"
	"encoding/base64"
	"strings"
	"testing"

	"golang.org/x/net/html"

	"github.com/Wataru-Toriumi/herdr-preview/internal/document"
)

func TestMarkdownDiagrams(t *testing.T) {
	doc := document.Content{Markdown: "# 例\n\n~~~mermaid\nflowchart LR\nA[選択]-->B[表示]\n~~~\n\n" +
		"~~~mermaid\nunknownDiagram\nA-->B\n~~~\n\n" +
		"~~~mermaid\nsequenceDiagram\nAlice->>Bob: こんにちは\n~~~\n\n" +
		"~~~text\nflowchart LR\nA-->B\n~~~\n\n![写真](photo.png)"}
	data, err := previewHTML("/tmp/a #1/日本語 & 例.md", doc)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"日本語 &amp; 例.md — Herdr Preview", `src="photo.png"`, "<style>" + documentCSS + "</style>",
		"<code class=\"language-mermaid\">unknownDiagram\nA--&gt;B", "<code class=\"language-text\">flowchart LR",
	} {
		if !bytes.Contains(data, []byte(want)) {
			t.Errorf("missing %q", want)
		}
	}
	root, err := html.Parse(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	var diagrams []string
	for n := range root.Descendants() {
		if n.Type != html.ElementNode || n.Data != "img" {
			continue
		}
		src, _ := attr(n, "src")
		if raw, ok := strings.CutPrefix(src, "data:image/svg+xml;base64,"); ok {
			svg, err := base64.StdEncoding.DecodeString(raw)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.HasPrefix(svg, []byte("<svg ")) || bytes.Contains(svg, []byte("<script")) {
				t.Fatal("expected a static SVG")
			}
			diagrams = append(diagrams, string(svg))
		}
	}
	if len(diagrams) != 2 || !strings.Contains(diagrams[0], "選択") || !strings.Contains(diagrams[1], "こんにちは") {
		t.Fatalf("expected a Japanese flowchart and sequence diagram, got %d diagrams", len(diagrams))
	}
}

func TestHTMLDiagrams(t *testing.T) {
	input := `<title>Original</title><a href="next.html">link</a>
	<pre class="example mermaid">graph TD
	A--&gt;B</pre>
	<div class="mermaid">flowchart LR
	B--&gt;C</div>
	<pre><code class="language-mermaid">flowchart LR
	C--&gt;D</code></pre>
	<pre class="mermaid">unknownDiagram</pre>
	<pre class="not-mermaid">graph TD
	D--&gt;E</pre>`
	root, err := html.Parse(strings.NewReader(input))
	if err != nil {
		t.Fatal(err)
	}
	doc := document.Content{HTML: root}
	for range 2 {
		data, err := previewHTML("example.html", doc)
		if err != nil {
			t.Fatal(err)
		}
		if count := bytes.Count(data, []byte("data:image/svg+xml;base64,")); count != 3 {
			t.Fatalf("expected 3 diagrams, got %d", count)
		}
		if bytes.Contains(data, []byte("next.html")) || bytes.Contains(data, []byte("Original")) {
			t.Fatal("unexpected active link or stale title")
		}
		if !bytes.Contains(data, []byte(`<pre class="mermaid">unknownDiagram</pre>`)) || !bytes.Contains(data, []byte("D--&gt;E")) {
			t.Fatal("lost source text")
		}
	}
	var original bytes.Buffer
	if err := html.Render(&original, root); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(original.String(), "next.html") || !strings.Contains(original.String(), "Original") || strings.Contains(original.String(), "herdr-diagram") {
		t.Fatal("preview modified the text view's document")
	}
}

func TestMermaidBlockBoundaries(t *testing.T) {
	const code = `<code class="language-mermaid">graph TD
A--&gt;B</code>`
	for _, tc := range []struct {
		name, input string
		converted   bool
	}{
		{"replace entire pre using only code as source", "<pre>before" + code + "after</pre>", true},
		{"keep inline code", "<p>" + code + "</p>", false},
		{"keep invalid outer block even when inner code is valid", `<pre class="mermaid">unknownDiagram
` + code + "</pre>", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root, err := html.Parse(strings.NewReader(tc.input))
			if err != nil {
				t.Fatal(err)
			}
			data, err := previewHTML("example.html", document.Content{HTML: root})
			if err != nil {
				t.Fatal(err)
			}
			if tc.converted {
				if bytes.Count(data, []byte("data:image/svg+xml;base64,")) != 1 || bytes.Contains(data, []byte("<pre>")) {
					t.Fatal("expected a single image in place of the pre element")
				}
			} else if !bytes.Contains(data, []byte(tc.input)) {
				t.Fatal("expected the original markup to be preserved")
			}
		})
	}
}

func TestPreserveAuthorStyle(t *testing.T) {
	for _, body := range []string{
		`<style>body {color: navy}</style>`,
		`<link rel="alternate StyleSheet" href="missing.css">`,
		`<p style="color: navy">Text</p>`,
		`<body bgcolor="white">`,
		`<body text="black">`,
		`<font color="green">Text</font>`,
	} {
		root, err := html.Parse(strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		data, err := previewHTML("styled.html", document.Content{HTML: root})
		if err != nil {
			t.Fatal(err)
		}
		if bytes.Contains(data, []byte(documentCSS)) {
			t.Errorf("overrode styling for %s", body)
		}
	}
}
