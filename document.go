package main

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

func isHTML(path string) bool {
	ext := strings.ToLower(filepath.Ext(path))
	return ext == ".html" || ext == ".htm"
}

type document struct {
	markdown string
	page     *html.Node
}

func readDocument(path string) (document, error) {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".html", ".htm", ".md", ".markdown", ".mdown", ".mkd":
	default:
		return document{}, errors.New("HTML または Markdown ファイルを選んでください。")
	}
	info, err := os.Stat(path)
	if err != nil {
		return document{}, err
	}
	if !info.Mode().IsRegular() {
		return document{}, errors.New("通常のファイルを選んでください。")
	}
	f, err := os.Open(path)
	if err != nil {
		return document{}, err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, maxBytes+1))
	if err != nil {
		return document{}, err
	}
	if len(data) > maxBytes {
		return document{}, errors.New("1 MiB を超えるファイルはペインに表示できません。")
	}
	data = bytes.TrimPrefix(data, []byte{0xef, 0xbb, 0xbf})
	if isHTML(path) {
		var reader io.Reader = bytes.NewReader(data)
		if !utf8.Valid(data) {
			reader, err = charset.NewReader(reader, "")
			if err != nil {
				return document{}, err
			}
		}
		page, err := html.Parse(reader)
		return document{page: page}, err
	}
	if !utf8.Valid(data) {
		return document{}, errors.New("Markdown ファイルは UTF-8 で保存してください。")
	}
	return document{markdown: string(data)}, nil
}
