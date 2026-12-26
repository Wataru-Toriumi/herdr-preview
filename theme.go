package main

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
	paneBorderColor = tcell.ColorLightSlateGray
	folderColor     = tcell.ColorLightSkyBlue
)

// Only the renderer emits tview tags. Keep content escaped separately.
const (
	reset      = "[-:-:-]"
	accent     = "[" + colorAccent + "]"
	boldAccent = "[" + colorAccent + "::b]"
	muted      = "[" + colorMuted + "]"
	rule       = "[#50637a]"

	h1Marker     = accent + h1Prefix
	h1Style      = "[" + colorTitle + "::b]"
	h2Marker     = accent + h2Prefix
	h2Style      = boldAccent
	h3Marker     = "[" + colorBlue + "]" + h3Prefix
	h3Style      = "[" + colorBlue + "::b]"
	headingStyle = "[#b9c9df::b]"
	labelStyle   = "[" + colorLabel + "::b]"
	markStyle    = "[#ffe3a3:#503d23:b]"
	keyStyle     = "[#e4eefc:#253244:b]"
	codeStyle    = "[" + colorCode + ":#302b28]"
	linkStyle    = "[#8fc1ff::u]"
	buttonStyle  = "[#d8f4ff:#284761:b]"
	quoteStyle   = "[#bde0e3:#16282f]"
	preStyle     = "[#d6e6fb:" + colorPanel + "]"

	stackedHeaderStyle = "[#8ff4e4::b]"
	tableHeaderStyle   = "[" + colorLabel + ":#20313e:b]"
	tableRowStyle      = "[" + colorBody + ":" + colorPanel + "]"
	tableStripeStyle   = "[" + colorBody + ":#151e29]"
)

// Keep Glamour's list, table and syntax rendering, using the pane's palette.
func markdownStyle() ansi.StyleConfig {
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
