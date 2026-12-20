package main

import (
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestHTMLPreview(t *testing.T) {
	path := filepath.Join(t.TempDir(), "日本 語.HTM")
	html := "<head><title>hidden</title></head><h1>見出し</h1><script>hidden</script><table><tr><th>項目</th></tr><tr><td>値</td></tr></table>"
	if err := os.WriteFile(path, []byte(html), 0600); err != nil {
		t.Fatal(err)
	}
	file, err := readDocument(path)
	if err != nil {
		t.Fatal(err)
	}
	doc := renderHTML(file.page, 60)
	if strings.Contains(doc, "hidden") || !strings.Contains(doc, "見出し") || !strings.Contains(doc, "項目") || !strings.Contains(doc, "値") {
		t.Fatalf("unexpected preview: %q", doc)
	}
}

func TestBrowserOpensOriginalFileURL(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "日本 語 #1.html")
	if err := os.WriteFile(path, nil, 0600); err != nil {
		t.Fatal(err)
	}
	opener := "xdg-open"
	if runtime.GOOS == "darwin" {
		opener = "open"
	}
	args := filepath.Join(dir, "args")
	t.Setenv("CAPTURED_ARGS", args)
	t.Setenv("PATH", dir)
	if err := os.WriteFile(filepath.Join(dir, opener), []byte("#!/bin/sh\ntest \"$#\" = 1 && printf %s \"$1\" > \"$CAPTURED_ARGS\"\n"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := openHTML(path); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(args)
	if err != nil {
		t.Fatal(err)
	}
	got, err := url.Parse(string(data))
	if err != nil || got.Scheme != "file" || got.Path != path || got.Fragment != "" {
		t.Fatalf("unexpected browser URL %q", data)
	}
}
