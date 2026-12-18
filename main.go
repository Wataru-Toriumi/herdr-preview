package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
)

func workspaceRoot() (string, error) {
	var context struct {
		Worktree struct {
			CheckoutPath string `json:"checkout_path"`
		} `json:"worktree"`
		PaneCWD      string `json:"focused_pane_cwd"`
		WorkspaceCWD string `json:"workspace_cwd"`
	}
	if raw := os.Getenv("HERDR_PLUGIN_CONTEXT_JSON"); raw != "" {
		if err := json.Unmarshal([]byte(raw), &context); err != nil {
			return "", fmt.Errorf("Herdr のコンテキストを読み込めません: %w", err)
		}
	}
	for _, path := range []string{context.Worktree.CheckoutPath, context.PaneCWD, context.WorkspaceCWD} {
		if info, err := os.Stat(path); err == nil && info.IsDir() {
			return path, nil
		}
	}
	if os.Getenv("HERDR_PLUGIN_ROOT") != "" {
		return "", errors.New("ワークスペースのフォルダを取得できませんでした。")
	}
	return os.Getwd()
}

func run() error {
	flag.Usage = func() { fmt.Fprintln(os.Stderr, "Usage: herdr-preview [directory]") }
	flag.Parse()
	if flag.NArg() > 1 {
		return errors.New("対象フォルダを1つ指定してください。")
	}
	root := flag.Arg(0)
	if root == "" {
		path, err := workspaceRoot()
		if err != nil {
			return err
		}
		root = path
	}
	root, err := filepath.Abs(root)
	if err != nil {
		return err
	}
	return browse(root)
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
