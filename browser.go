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
	"github.com/charmbracelet/glamour/ansi"
	"github.com/charmbracelet/glamour/styles"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// Render again when a pane resize changes line wrapping.
type documentView struct {
	*tview.TextView
	doc           document
	renderedWidth int
}

func (v *documentView) Draw(screen tcell.Screen) {
	_, _, width, _ := v.GetInnerRect()
	if width > 0 && v.renderedWidth != width {
		v.renderedWidth = width
		v.render(width)
	}
	v.TextView.Draw(screen)
}

// Keep Glamour's list, table and syntax rendering, using the pane's palette.
func markdownStyle() ansi.StyleConfig {
	style := styles.DarkStyleConfig
	body, muted, bright := "#d0dbe9", "#a7bbd4", "#f3f7ff"
	mint, blue, gold := "#64d9ce", "#9ac5ff", "#ffd392"
	title := "#a4f4e8"
	margin := uint(1)
	style.Document.Margin = &margin
	style.Document.Color = &body
	style.H1.Prefix, style.H1.Color, style.H1.BackgroundColor = "◆ ", &title, nil
	style.H2.Prefix, style.H2.Color = "▌ ", &mint
	style.H3.Prefix, style.H3.Color = "› ", &blue
	style.Heading.Color, style.H6.Color = &muted, &muted
	style.Strong.Color = &bright
	style.BlockQuote.Color = &muted
	style.Link.Color, style.LinkText.Color = &blue, &mint
	style.Image.Color, style.ImageText.Color = &blue, &muted
	style.Code.Color, style.Code.BackgroundColor = &gold, nil
	style.CodeBlock.Margin = &margin
	return style
}

func (v *documentView) render(width int) {
	if v.doc.page != nil {
		v.SetText("\n" + renderHTML(v.doc.page, width))
	} else if v.doc.markdown != "" {
		renderer, err := glamour.NewTermRenderer(glamour.WithStyles(markdownStyle()), glamour.WithWordWrap(max(width, 16)))
		if err == nil {
			var rendered string
			rendered, err = renderer.Render(v.doc.markdown)
			if err == nil {
				v.SetText(tview.TranslateANSI(tview.Escape(rendered)))
			}
		}
		if err != nil {
			v.SetText(tview.Escape(err.Error()))
		}
	}
}

func (v *documentView) load(path string) {
	doc, err := readDocument(path)
	v.doc = doc
	v.renderedWidth = 0
	if err != nil {
		v.doc = document{}
		v.SetText(tview.Escape(err.Error()))
	} else if doc.page == nil && strings.TrimSpace(doc.markdown) == "" {
		v.doc = document{}
		v.SetText("表示する内容がありません。")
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
	var window webViewWindow
	defer window.close()
	var images inlinePreview
	defer images.reset()
	app, err := newBrowser(root, &window, &images)
	if err != nil {
		return err
	}
	return app.Run()
}

func newBrowser(root string, window *webViewWindow, images *inlinePreview) (*tview.Application, error) {
	children, err := folderChildren(root)
	if err != nil {
		return nil, err
	}
	app := tview.NewApplication()
	top := tview.NewTreeNode(filepath.Base(root)).SetReference(entry{root, true}).SetChildren(children)
	tree := tview.NewTreeView().SetRoot(top).SetCurrentNode(top)
	tree.SetBorder(true).SetTitle(" フォルダ ").SetBorderColor(tcell.ColorLightSlateGray)
	preview := &documentView{TextView: tview.NewTextView().SetDynamicColors(true).SetWordWrap(true)}
	preview.SetBorder(true).SetTitle(" プレビュー ").SetBorderColor(tcell.ColorLightSlateGray).SetBorderPadding(0, 0, 1, 1)
	preview.SetText("ツリーでファイルを選び、Enter で開きます。")
	const keys = " [#64d9ce::b]Enter[-:-:-] 開く [#64d9ce::b]Tab[-:-:-] 移動 [#64d9ce::b]f[-:-:-] 拡大/戻す " +
		"[#64d9ce::b]r[-:-:-] 更新 [#64d9ce::b]q[-:-:-] 終了"
	footer := tview.NewTextView().SetWrap(false).SetDynamicColors(true).SetText(keys)
	columns := tview.NewFlex().AddItem(tree, 0, 1, true).AddItem(preview, 0, 2, false)
	layout := tview.NewFlex().SetDirection(tview.FlexRow).AddItem(columns, 0, 1, true).AddItem(footer, 1, 0, false)

	var selected string
	showKeys := func() {
		help := keys
		if preview.doc != (document{}) {
			if images.enabled {
				help = " [#64d9ce::b]i[-:-:-] テキスト " + help
				if !images.visible {
					help = " 画像を読み込み中… " + help
				}
			} else {
				help = " [#64d9ce::b]i[-:-:-] 画像 " + help
			}
			help += " [#64d9ce::b]w[-:-:-] WebView"
		}
		if isHTML(selected) {
			help += " [#64d9ce::b]b[-:-:-] ブラウザ"
		}
		footer.SetText(help)
	}
	app.SetAfterDrawFunc(func(screen tcell.Screen) {
		images.draw(screen, preview, selected, app, func(err error) {
			if err != nil {
				footer.SetText(tview.Escape("画像を表示できません: " + err.Error()))
				return
			}
			showKeys()
		})
	})
	tree.SetSelectedFunc(func(node *tview.TreeNode) {
		item := node.GetReference().(entry)
		if item.dir {
			if node.IsExpanded() {
				node.Collapse()
				return
			}
			nodes, err := folderChildren(item.path)
			if err != nil {
				footer.SetText(tview.Escape(err.Error()))
				return
			}
			node.SetChildren(nodes).Expand()
			return
		}
		images.reset()
		selected = item.path
		label, _ := filepath.Rel(root, selected)
		preview.SetTitle(" " + tview.Escape(label) + " ")
		preview.load(selected)
		showKeys()
	})
	expanded := false
	togglePane := func() {
		expanded = !expanded
		columns.Clear()
		if expanded {
			columns.AddItem(preview, 0, 1, true)
			app.SetFocus(preview)
		} else {
			columns.AddItem(tree, 0, 1, true).AddItem(preview, 0, 2, false)
			app.SetFocus(tree)
		}
	}
	app.SetMouseCapture(func(event *tcell.EventMouse, action tview.MouseAction) (*tcell.EventMouse, tview.MouseAction) {
		if images.enabled && preview.InRect(event.Position()) {
			switch action {
			case tview.MouseScrollUp:
				images.scroll(-90)
				return nil, action
			case tview.MouseScrollDown:
				images.scroll(90)
				return nil, action
			}
		}
		return event, action
	})
	app.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if images.enabled && preview.HasFocus() && images.handleKey(event) {
			return nil
		}
		switch event.Key() {
		case tcell.KeyEsc:
			window.close()
			return nil
		case tcell.KeyCtrlC:
			images.reset()
		case tcell.KeyTab, tcell.KeyBacktab:
			if expanded {
				togglePane()
			} else if tree.HasFocus() {
				app.SetFocus(preview)
			} else {
				app.SetFocus(tree)
			}
			return nil
		case tcell.KeyRune:
			switch event.Rune() {
			case 'i':
				if preview.doc != (document{}) {
					images.reset()
					images.enabled = !images.enabled
					if images.enabled {
						app.SetFocus(preview)
					}
					showKeys()
				}
			case 'f':
				togglePane()
			case 'q':
				images.reset()
				app.Stop()
			case 'r':
				children, err := folderChildren(root)
				if err != nil {
					footer.SetText(tview.Escape(err.Error()))
				} else {
					top.SetChildren(children).Expand()
					tree.SetCurrentNode(top)
				}
				if selected != "" {
					images.reset()
					preview.load(selected)
					showKeys()
				}
			case 'w':
				if preview.doc != (document{}) {
					showKeys()
					path := selected
					window.open(path, func(err error) {
						app.QueueUpdateDraw(func() {
							if selected == path {
								footer.SetText(tview.Escape(err.Error()))
							}
						})
					})
				}
			case 'b':
				if isHTML(selected) {
					path := selected
					go func() {
						if err := openHTML(path); err != nil {
							app.QueueUpdateDraw(func() { footer.SetText(tview.Escape(err.Error())) })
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
	return app.SetRoot(layout, true).SetFocus(tree).EnableMouse(true), nil
}
