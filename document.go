package main

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"

	md "github.com/JohannesKaufmann/html-to-markdown"
	"github.com/JohannesKaufmann/html-to-markdown/plugin"
	"golang.org/x/net/html/charset"
)

const maxBytes = 1 << 20

func isHTML(path string) bool {
	ext := strings.ToLower(filepath.Ext(path))
	return ext == ".html" || ext == ".htm"
}

func readDocument(path string) (string, error) {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".html", ".htm", ".md", ".markdown", ".mdown", ".mkd":
	default:
		return "", errors.New("HTML または Markdown ファイルを選んでください。")
	}
	info, err := os.Stat(path)
	if err != nil {
		return "", err
	}
	if !info.Mode().IsRegular() {
		return "", errors.New("通常のファイルを選んでください。")
	}
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, maxBytes+1))
	if err != nil {
		return "", err
	}
	if len(data) > maxBytes {
		return "", errors.New("1 MiB を超えるファイルはペインに表示できません。")
	}
	data = bytes.TrimPrefix(data, []byte{0xef, 0xbb, 0xbf})
	if isHTML(path) {
		var reader io.Reader = bytes.NewReader(data)
		if !utf8.Valid(data) {
			reader, err = charset.NewReader(reader, "")
			if err != nil {
				return "", err
			}
		}
		converter := md.NewConverter("", true, nil)
		converter.Use(plugin.GitHubFlavored())
		converter.Remove("head", "script", "style", "template", "noscript")
		markdown, err := converter.ConvertReader(reader)
		return markdown.String(), err
	}
	if !utf8.Valid(data) {
		return "", errors.New("Markdown ファイルは UTF-8 で保存してください。")
	}
	return string(data), nil
}
