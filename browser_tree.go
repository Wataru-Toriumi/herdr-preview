package main

import (
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/rivo/tview"

	"github.com/Wataru-Toriumi/herdr-preview/internal/theme"
)

type entry struct {
	path string
	dir  bool
}

func folderChildren(path string) ([]*tview.TreeNode, error) {
	items, err := os.ReadDir(path)
	if err != nil {
		return nil, err
	}
	children := make([]*tview.TreeNode, 0, len(items))
	for _, item := range items {
		child := entry{path: filepath.Join(path, item.Name()), dir: item.IsDir()}
		if item.Type()&os.ModeSymlink != 0 {
			info, err := os.Stat(child.path)
			child.dir = err == nil && info.IsDir()
		}
		node := tview.NewTreeNode(item.Name()).SetReference(child).SetExpanded(false)
		if child.dir {
			node.SetText(item.Name() + "/").SetColor(theme.FolderColor)
		}
		children = append(children, node)
	}
	sort.SliceStable(children, func(i, j int) bool {
		left, right := children[i], children[j]
		if a, b := left.GetReference().(entry), right.GetReference().(entry); a.dir != b.dir {
			return a.dir
		}
		return strings.ToLower(left.GetText()) < strings.ToLower(right.GetText())
	})
	return children, nil
}

func (ui *browserUI) selectNode(node *tview.TreeNode) {
	item := node.GetReference().(entry)
	if !item.dir {
		ui.loadFile(item.path)
		return
	}
	if node.IsExpanded() {
		node.Collapse()
		return
	}
	children, err := folderChildren(item.path)
	if err != nil {
		ui.footer.SetText(tview.Escape(err.Error()))
		return
	}
	node.SetChildren(children).Expand()
}

func (ui *browserUI) reload() {
	children, err := folderChildren(ui.root)
	if err != nil {
		ui.footer.SetText(tview.Escape(err.Error()))
	} else {
		top := ui.tree.GetRoot()
		top.SetChildren(children).Expand()
		ui.tree.SetCurrentNode(top)
	}
	if ui.preview.path != "" {
		ui.loadFile(ui.preview.path)
	}
}

func (ui *browserUI) loadFile(path string) {
	ui.watchFile(path)
	ui.images.reset()
	ui.preview.load(ui.root, path)
	ui.showKeys()
}
