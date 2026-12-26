package main

import (
	"bytes"
	_ "embed"
	"path/filepath"
	"slices"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
	"golang.org/x/net/html"

	"github.com/Wataru-Toriumi/herdr-preview/internal/document"
)

//go:embed webview/document.css
var documentCSS string

// Build a private tree. The TUI may still be reading the original HTML.
func previewTree(doc document.Content) (*html.Node, error) {
	if doc.HTML != nil {
		return copyHTML(doc.HTML), nil
	}
	var buf bytes.Buffer
	buf.WriteString(`<!doctype html><html lang="ja"><head></head><body>`)
	md := goldmark.New(goldmark.WithExtensions(extension.GFM))
	if err := md.Convert([]byte(doc.Markdown), &buf); err != nil {
		return nil, err
	}
	buf.WriteString("</body></html>")
	return html.Parse(&buf)
}

func copyHTML(n *html.Node) *html.Node {
	out := &html.Node{
		Type: n.Type, Data: n.Data, DataAtom: n.DataAtom,
		Namespace: n.Namespace, Attr: slices.Clone(n.Attr),
	}
	for child := range n.ChildNodes() {
		if child.Type == html.ElementNode && (child.Data == "script" || child.Data == "title" && child.Namespace == "") {
			continue
		}
		out.AppendChild(copyHTML(child))
	}
	return out
}

func authorStyle(n *html.Node) bool {
	switch n.Data {
	case "style":
		return true
	case "link":
		rel, _ := attr(n, "rel")
		if slices.Contains(strings.Fields(strings.ToLower(rel)), "stylesheet") {
			return true
		}
	}
	for _, a := range n.Attr {
		if a.Key == "style" || a.Key == "bgcolor" || a.Key == "background" ||
			n.Data == "body" && a.Key == "text" || n.Data == "font" && a.Key == "color" {
			return true
		}
	}
	return false
}

func previewHTML(path string, doc document.Content) ([]byte, error) {
	root, err := previewTree(doc)
	if err != nil {
		return nil, err
	}
	var head *html.Node
	var diagrams []mermaidBlock
	themed := true
	for n := range root.Descendants() {
		if n.Type != html.ElementNode {
			continue
		}
		if themed && doc.HTML != nil && authorStyle(n) {
			themed = false
		}
		switch n.Data {
		case "head":
			head = n
		case "a", "area":
			// Prevent opening another tab even with a modifier or middle click.
			n.Attr = slices.DeleteFunc(n.Attr, func(a html.Attribute) bool { return a.Key == "href" })
		}
		if block, ok := matchMermaid(n); ok {
			diagrams = append(diagrams, block)
		}
	}
	// Author styling anywhere in the document affects both the page and its diagrams.
	if head != nil {
		setPreviewHead(head, path, themed)
	}
	renderMermaid(diagrams, themed)

	var buf bytes.Buffer
	err = html.Render(&buf, root)
	return buf.Bytes(), err
}

func setPreviewHead(head *html.Node, path string, themed bool) {
	title := &html.Node{Type: html.ElementNode, Data: "title"}
	title.AppendChild(&html.Node{Type: html.TextNode, Data: filepath.Base(path) + " — Herdr Preview"})
	head.AppendChild(title)
	if themed {
		style := &html.Node{Type: html.ElementNode, Data: "style"}
		style.AppendChild(&html.Node{Type: html.TextNode, Data: documentCSS})
		head.AppendChild(style)
	}
}
