package theme

import (
	"strings"
	"testing"
)

func TestSharedTextColors(t *testing.T) {
	md := MarkdownStyle()
	for _, tc := range []struct {
		name, tag string
		color     *string
	}{
		{"inline code", CodeStyle, md.Code.Color},
		{"table body", TableRowStyle, md.Document.Color},
		{"striped table row", TableStripeStyle, md.Document.Color},
		{"muted text", Muted, md.BlockQuote.Color},
		{"accent", Accent, md.LinkText.Color},
	} {
		foreground, _, _ := strings.Cut(strings.Trim(tc.tag, "[]"), ":")
		if tc.color == nil || foreground != *tc.color {
			t.Errorf("%s: tview tag %q does not match the Markdown palette", tc.name, tc.tag)
		}
	}
}
