package main

import (
	"encoding/base64"
	"slices"
	"strings"

	"github.com/zkrebbekx/go-mermaid"
	"golang.org/x/net/html"
)

// A fenced code block supplies its text from <code> but replaces the whole <pre>.
type mermaidBlock struct {
	source *html.Node
	target *html.Node
}

func matchMermaid(n *html.Node) (mermaidBlock, bool) {
	switch n.Data {
	case "div", "pre":
		if hasClass(n, "mermaid") {
			return mermaidBlock{source: n, target: n}, true
		}
	case "code":
		parent := n.Parent
		if parent != nil && parent.Data == "pre" && !hasClass(parent, "mermaid") && hasClass(n, "language-mermaid") {
			return mermaidBlock{source: n, target: parent}, true
		}
	}
	return mermaidBlock{}, false
}

func hasClass(n *html.Node, name string) bool {
	class, _ := attr(n, "class")
	return slices.Contains(strings.Fields(class), name)
}

func renderMermaid(blocks []mermaidBlock, themed bool) {
	if len(blocks) == 0 {
		return
	}
	opts := []mermaid.Option{mermaid.WithFont("system-ui, sans-serif", 16), mermaid.WithCurvedEdges(true)}
	if themed {
		opts = append(opts, mermaid.WithTransparentBackground(), mermaid.WithCustomTheme("preview", mermaid.Palette{
			Background: "#18212d", NodeFill: "#163b40", NodeStroke: "#52caba", Text: "#e0fff9", Edge: "#96b9e4",
		}))
	}
	for _, block := range blocks {
		block.render(opts)
	}
}

func (block mermaidBlock) render(opts []mermaid.Option) {
	var src strings.Builder
	for c := range block.source.Descendants() {
		if c.Type == html.TextNode {
			src.WriteString(c.Data)
		}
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
	if parent := block.target.Parent; parent != nil {
		parent.InsertBefore(figure, block.target)
		parent.RemoveChild(block.target)
	}
}
