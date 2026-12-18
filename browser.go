package main

import (
	"errors"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"

	"github.com/charmbracelet/glamour"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// Render again when a pane resize changes line wrapping.
type documentView struct {
	*tview.TextView
	markdown      string
	renderedWidth int
}

func (v *documentView) Draw(screen tcell.Screen) {
	_, _, width, _ := v.GetInnerRect()
	if width > 0 && v.markdown != "" && v.renderedWidth != width {
		v.renderedWidth = width
		renderer, err := glamour.NewTermRenderer(glamour.WithStandardStyle("dark"), glamour.WithWordWrap(max(width, 16)))
		if err == nil {
			var rendered string
			rendered, err = renderer.Render(v.markdown)
			if err == nil {
				v.SetText(tview.TranslateANSI(tview.Escape(rendered)))
			}
		}
		if err != nil {
			v.SetText(tview.Escape(err.Error()))
		}
	}
	v.TextView.Draw(screen)
}

func (v *documentView) load(path string) {
	body, err := readDocument(path)
	v.markdown = strings.TrimSpace(body)
	v.renderedWidth = 0
	switch {
	case err != nil:
		v.markdown = ""
		v.SetText(tview.Escape(err.Error()))
	case v.markdown == "":
		v.SetText("表示する内容がありません。")
	default:
		v.markdown = body
	}
	v.ScrollToBeginning()
}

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
			node.SetText(item.Name() + "/").SetColor(tcell.ColorLightSkyBlue)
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

func openHTML(path string) error {
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return errors.New("通常の HTML ファイルを選んでください。")
	}
	opener := "xdg-open"
	if runtime.GOOS == "darwin" {
		opener = "open"
	}
	target := url.URL{Scheme: "file", Path: path}
	return exec.Command(opener, target.String()).Run()
}

func browse(root string) error {
	children, err := folderChildren(root)
	if err != nil {
		return err
	}
	app := tview.NewApplication()
	top := tview.NewTreeNode(filepath.Base(root)).SetReference(entry{root, true}).SetChildren(children)
	tree := tview.NewTreeView().SetRoot(top).SetCurrentNode(top)
	tree.SetBorder(true).SetTitle(" フォルダ ")
	document := &documentView{TextView: tview.NewTextView().SetDynamicColors(true).SetWordWrap(true)}
	document.SetBorder(true).SetTitle(" プレビュー ")
	document.SetText("ツリーでファイルを選び、Enter で開きます。")
	const keys = " Enter 開く  Tab 移動  r 再読込  q 閉じる"
	footer := tview.NewTextView().SetWrap(false).SetText(keys)
	columns := tview.NewFlex().AddItem(tree, 0, 1, true).AddItem(document, 0, 2, false)
	layout := tview.NewFlex().SetDirection(tview.FlexRow).AddItem(columns, 0, 1, true).AddItem(footer, 1, 0, false)

	var selected string
	tree.SetSelectedFunc(func(node *tview.TreeNode) {
		item := node.GetReference().(entry)
		if item.dir {
			if node.IsExpanded() {
				node.Collapse()
				return
			}
			nodes, err := folderChildren(item.path)
			if err != nil {
				footer.SetText(err.Error())
				return
			}
			node.SetChildren(nodes).Expand()
			return
		}
		selected = item.path
		label, _ := filepath.Rel(root, selected)
		document.SetTitle(" " + tview.Escape(label) + " ")
		document.load(selected)
		footer.SetText(keys)
		if isHTML(selected) {
			footer.SetText(keys + "  b ブラウザ")
		}
	})
	app.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		switch event.Key() {
		case tcell.KeyTab, tcell.KeyBacktab:
			if tree.HasFocus() {
				app.SetFocus(document)
			} else {
				app.SetFocus(tree)
			}
			return nil
		case tcell.KeyRune:
			switch event.Rune() {
			case 'q':
				app.Stop()
			case 'r':
				children, err := folderChildren(root)
				if err != nil {
					footer.SetText(err.Error())
				} else {
					top.SetChildren(children).Expand()
					tree.SetCurrentNode(top)
				}
				if selected != "" {
					document.load(selected)
				}
			case 'b':
				if isHTML(selected) {
					path := selected
					go func() {
						if err := openHTML(path); err != nil {
							app.QueueUpdateDraw(func() { footer.SetText(err.Error()) })
						}
					}()
				}
			default:
				return event
			}
			return nil
		}
		return event
	})
	return app.SetRoot(layout, true).SetFocus(tree).EnableMouse(true).Run()
}
