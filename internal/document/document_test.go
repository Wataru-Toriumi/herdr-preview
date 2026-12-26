package document

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReadFormats(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"a.HTM", "a.html", "a.MD", "a.markdown", "a.mdown", "a.mkd"} {
		path := filepath.Join(dir, name)
		const text = "日本語"
		if err := os.WriteFile(path, []byte("\ufeff"+text), 0600); err != nil {
			t.Fatal(err)
		}
		doc, err := Read(path)
		if err != nil {
			t.Fatal(err)
		}
		wantHTML := name == "a.HTM" || name == "a.html"
		if IsHTML(path) != wantHTML || (doc.HTML != nil) != wantHTML {
			t.Errorf("unexpected format for %s", name)
		}
		if wantHTML && doc.Markdown != "" || !wantHTML && doc.Markdown != text {
			t.Errorf("%s: unexpected Markdown %q", name, doc.Markdown)
		}
	}
}

func TestReadLimits(t *testing.T) {
	dir := t.TempDir()
	const limit = 1 << 20
	for _, tc := range []struct {
		name, data string
		wantErr    bool
	}{
		{"limit.md", strings.Repeat("a", limit), false},
		{"large.html", strings.Repeat("a", limit+1), true},
		{"invalid.md", "\xff", true},
		{"unsupported.txt", "text", true},
	} {
		path := filepath.Join(dir, tc.name)
		if err := os.WriteFile(path, []byte(tc.data), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := Read(path); (err != nil) != tc.wantErr {
			t.Errorf("Read(%s) error = %v, want error = %t", tc.name, err, tc.wantErr)
		}
	}
}
