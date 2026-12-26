// Package document reads local HTML and Markdown files for preview.
package document

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"golang.org/x/net/html"
	"golang.org/x/net/html/charset"
)

const maxBytes = 1 << 20

// IsHTML reports whether path has a supported HTML extension.
func IsHTML(path string) bool {
	ext := strings.ToLower(filepath.Ext(path))
	return ext == ".html" || ext == ".htm"
}

// Supported reports whether the preview can read this file extension.
func Supported(path string) bool {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".md", ".markdown", ".mdown", ".mkd":
		return true
	}
	return IsHTML(path)
}

// Content holds either an HTML tree or Markdown source. The tree is shared
// by the text and image previews and must be treated as read-only.
type Content struct {
	Markdown string
	HTML     *html.Node
}

// Read loads a regular file of at most 1 MiB.
func Read(path string) (Content, error) {
	if !Supported(path) {
		return Content{}, errors.New("HTML または Markdown ファイルを選んでください。")
	}
	info, err := os.Stat(path)
	if err != nil {
		return Content{}, err
	}
	if !info.Mode().IsRegular() {
		return Content{}, errors.New("通常のファイルを選んでください。")
	}
	f, err := os.Open(path)
	if err != nil {
		return Content{}, err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, maxBytes+1))
	if err != nil {
		return Content{}, err
	}
	if len(data) > maxBytes {
		return Content{}, errors.New("1 MiB を超えるファイルはペインに表示できません。")
	}
	data = bytes.TrimPrefix(data, []byte{0xef, 0xbb, 0xbf})
	if IsHTML(path) {
		var reader io.Reader = bytes.NewReader(data)
		if !utf8.Valid(data) {
			reader, err = charset.NewReader(reader, "")
			if err != nil {
				return Content{}, err
			}
		}
		page, err := html.Parse(reader)
		return Content{HTML: page}, err
	}
	if !utf8.Valid(data) {
		return Content{}, errors.New("Markdown ファイルは UTF-8 で保存してください。")
	}
	return Content{Markdown: string(data)}, nil
}
