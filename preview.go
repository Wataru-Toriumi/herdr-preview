package main

import (
	"bytes"
	_ "embed"
	"encoding/base64"
	"path/filepath"
	"slices"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
	"github.com/zkrebbekx/go-mermaid"
	"golang.org/x/net/html"
)

//go:embed webview/document.css
var documentCSS string

// Build a private tree. The TUI may still be reading the original HTML.
func previewTree(doc document) (*html.Node, error) {
	if doc.page != nil {
		return copyHTML(doc.page), nil
	}
	var buf bytes.Buffer
	buf.WriteString(`<!doctype html><html lang="ja"><head></head><body>`)
	md := goldmark.New(goldmark.WithExtensions(extension.GFM))
	if err := md.Convert([]byte(doc.markdown), &buf); err != nil {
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

func previewHTML(path string, doc document) ([]byte, error) {
	root, err := previewTree(doc)
	if err != nil {
		return nil, err
	}
	var head *html.Node
	var diagrams []*html.Node
	themed := true
	for n := range root.Descendants() {
		if n.Type != html.ElementNode {
			continue
		}
		if doc.page != nil && authorStyle(n) {
			themed = false
		}
		switch n.Data {
		case "head":
			head = n
		case "a", "area":
			// Prevent opening another tab even with a modifier or middle click.
			n.Attr = slices.DeleteFunc(n.Attr, func(a html.Attribute) bool { return a.Key == "href" })
		case "div", "pre":
			if hasClass(n, "mermaid") {
				diagrams = append(diagrams, n)
			}
		case "code":
			if n.Parent.Data == "pre" && !hasClass(n.Parent, "mermaid") && hasClass(n, "language-mermaid") {
				diagrams = append(diagrams, n)
			}
		}
	}
	if head != nil {
		title := &html.Node{Type: html.ElementNode, Data: "title"}
		title.AppendChild(&html.Node{Type: html.TextNode, Data: filepath.Base(path) + " — Herdr Preview"})
		head.AppendChild(title)
		if themed {
			style := &html.Node{Type: html.ElementNode, Data: "style"}
			style.AppendChild(&html.Node{Type: html.TextNode, Data: documentCSS})
			head.AppendChild(style)
		}
	}
	for _, n := range diagrams {
		renderDiagram(n, themed)
	}
	var buf bytes.Buffer
	err = html.Render(&buf, root)
	return buf.Bytes(), err
}

func hasClass(n *html.Node, name string) bool {
	class, _ := attr(n, "class")
	return slices.Contains(strings.Fields(class), name)
}

func renderDiagram(n *html.Node, themed bool) {
	var src strings.Builder
	for c := range n.Descendants() {
		if c.Type == html.TextNode {
			src.WriteString(c.Data)
		}
	}
	opts := []mermaid.Option{mermaid.WithFont("system-ui, sans-serif", 16), mermaid.WithCurvedEdges(true)}
	if themed {
		opts = append(opts, mermaid.WithTransparentBackground(), mermaid.WithCustomTheme("preview", mermaid.Palette{
			Background: "#18212d", NodeFill: "#163b40", NodeStroke: "#52caba", Text: "#e0fff9", Edge: "#96b9e4",
		}))
	}
	svg, err := mermaid.Render(strings.TrimSpace(src.String()), opts...)
	if err != nil {
		return // Keep the source readable for invalid or unsupported diagrams.
	}
	// An image keeps SVG styles and IDs isolated from the surrounding HTML.
	figure := &html.Node{Type: html.ElementNode, Data: "div", Attr: []html.Attribute{{Key: "class", Val: "herdr-diagram"}}}
	figure.AppendChild(&html.Node{Type: html.ElementNode, Data: "img", Attr: []html.Attribute{
		{Key: "alt", Val: src.String()},
		{Key: "src", Val: "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString(svg)},
	}})
	if n.Data == "code" {
		n = n.Parent
	}
	if n.Parent != nil {
		n.Parent.InsertBefore(figure, n)
		n.Parent.RemoveChild(n)
	}
}
