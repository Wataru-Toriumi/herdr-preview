// Package theme defines the terminal palette used by the browser and document views.
package theme

import (
	"github.com/charmbracelet/glamour/ansi"
	"github.com/charmbracelet/glamour/styles"
	"github.com/gdamore/tcell/v2"
)

// Shared terminal colors and heading markers.
const (
	colorBody   = "#d0dbe9"
	colorMuted  = "#a7bbd4"
	colorTitle  = "#a4f4e8"
	colorAccent = "#64d9ce"
	colorBlue   = "#9ac5ff"
	colorCode   = "#ffd392"
	colorLabel  = "#a4e9e5"
	colorPanel  = "#18212d"

	h1Prefix = "◆ "
	h2Prefix = "▌ "
	h3Prefix = "› "
)

const (
	PaneBorderColor = tcell.ColorLightSlateGray
	FolderColor     = tcell.ColorLightSkyBlue
)

// Only the renderer emits tview tags. Keep content escaped separately.
const (
	Reset      = "[-:-:-]"
	Accent     = "[" + colorAccent + "]"
	BoldAccent = "[" + colorAccent + "::b]"
	Muted      = "[" + colorMuted + "]"
	Rule       = "[#50637a]"

	H1Marker     = Accent + h1Prefix
	H1Style      = "[" + colorTitle + "::b]"
	H2Marker     = Accent + h2Prefix
	H2Style      = BoldAccent
	H3Marker     = "[" + colorBlue + "]" + h3Prefix
	H3Style      = "[" + colorBlue + "::b]"
	HeadingStyle = "[#b9c9df::b]"
	LabelStyle   = "[" + colorLabel + "::b]"
	MarkStyle    = "[#ffe3a3:#503d23:b]"
	KeyStyle     = "[#e4eefc:#253244:b]"
	CodeStyle    = "[" + colorCode + ":#302b28]"
	LinkStyle    = "[#8fc1ff::u]"
	ButtonStyle  = "[#d8f4ff:#284761:b]"
	QuoteStyle   = "[#bde0e3:#16282f]"
	PreStyle     = "[#d6e6fb:" + colorPanel + "]"

	StackedHeaderStyle = "[#8ff4e4::b]"
	TableHeaderStyle   = "[" + colorLabel + ":#20313e:b]"
	TableRowStyle      = "[" + colorBody + ":" + colorPanel + "]"
	TableStripeStyle   = "[" + colorBody + ":#151e29]"
)

// MarkdownStyle applies the terminal palette to Glamour's dark style.
func MarkdownStyle() ansi.StyleConfig {
	style := styles.DarkStyleConfig
	style.Document.Margin = new(uint(1))
	style.Document.Color = new(colorBody)
	style.H1.Prefix, style.H1.Color, style.H1.BackgroundColor = h1Prefix, new(colorTitle), nil
	style.H2.Prefix, style.H2.Color = h2Prefix, new(colorAccent)
	style.H3.Prefix, style.H3.Color = h3Prefix, new(colorBlue)
	style.Heading.Color, style.H6.Color = new(colorMuted), new(colorMuted)
	style.Strong.Color = new("#f3f7ff")
	style.BlockQuote.Color = new(colorMuted)
	style.Link.Color, style.LinkText.Color = new(colorBlue), new(colorAccent)
	style.Image.Color, style.ImageText.Color = new(colorBlue), new(colorMuted)
	style.Code.Color, style.Code.BackgroundColor = new(colorCode), nil
	style.CodeBlock.Margin = new(uint(1))
	return style
}
