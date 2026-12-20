package main

import (
	"strings"
	"testing"
)

func TestMarkdownPage(t *testing.T) {
	body := "# 例\n\n```mermaid\nflowchart LR\nA-->B\n```\n\n<script>alert(1)</script>\n\n![写真](photo.png)"
	page, err := markdownPage("/tmp/a #1/日本語.md", body)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`<base href="file:///tmp/a%20%231/">`, `<code class="language-mermaid">`, "A--&gt;B", `src="photo.png"`,
		"data-herdr-markdown", "<style>" + documentCSS + "</style>",
	} {
		if !strings.Contains(page.String(), want) {
			t.Errorf("missing %s", want)
		}
	}
	if strings.Contains(page.String(), "<script>") {
		t.Fatal("raw script in Markdown")
	}
}
