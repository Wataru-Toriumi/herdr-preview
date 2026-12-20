package main

import (
	"bytes"
	"context"
	_ "embed"
	"errors"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
)

//go:embed webview/markdown.css
var markdownCSS string

func markdownPage(path, text string) (*bytes.Buffer, error) {
	var buf bytes.Buffer
	base := url.URL{Scheme: "file", Path: filepath.Dir(path) + "/"}
	fmt.Fprintf(&buf, `<!doctype html><html lang="ja" data-herdr-markdown>
<meta charset="utf-8"><base href="%s"><style>%s</style><body>`, base.String(), markdownCSS)
	md := goldmark.New(goldmark.WithExtensions(extension.GFM))
	if err := md.Convert([]byte(text), &buf); err != nil {
		return nil, err
	}
	buf.WriteString("</body></html>")
	return &buf, nil
}

func openWebView(ctx context.Context, path string) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	dir := filepath.Join(filepath.Dir(exe), "webview")
	python := filepath.Join(dir, ".venv", "bin", "python")
	for _, file := range []string{python, filepath.Join(dir, "preview.py"), filepath.Join(dir, ".venv", "mermaid.min.js")} {
		if _, err := os.Stat(file); err != nil {
			return errors.New("WebView 未設定: python3 -I webview/setup.py")
		}
	}
	doc, err := readDocument(path)
	if err != nil {
		return err
	}
	return withPageSource(path, doc, func(source string) error {
		cmd := exec.CommandContext(ctx, python, "-I", filepath.Join(dir, "preview.py"), source, filepath.Base(path))
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("WebView を開けません。GUI 環境とセットアップを確認してください (%w)", err)
		}
		return nil
	})
}

// Keep the generated page alive until the renderer has finished loading it.
func withPageSource(path string, doc document, use func(string) error) error {
	if isHTML(path) {
		return use(path)
	}
	data, err := markdownPage(path, doc.markdown)
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp("", "herdr-preview-*.html")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	_, err = data.WriteTo(tmp)
	closeErr := tmp.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return use(tmp.Name())
}

// Each plugin instance owns one optional helper. Stop it before replacing
// its document or leaving the TUI so temporary Markdown files are removed.
type webViewWindow struct {
	cancel context.CancelFunc
	done   chan struct{}
}

func (w *webViewWindow) close() {
	if w.cancel != nil {
		w.cancel()
		<-w.done
		w.cancel = nil
	}
}

func (w *webViewWindow) open(path string, onError func(error)) {
	w.close()
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	w.cancel, w.done = cancel, done
	go func() {
		err := openWebView(ctx, path)
		close(done)
		if err != nil && ctx.Err() == nil {
			onError(err)
		}
	}()
}
