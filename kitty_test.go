package main

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestKittyFrame(t *testing.T) {
	// The three-byte base64 group at the 4096-character chunk boundary.
	for _, size := range []int{3071, 3072, 3073, 6145} {
		payload := bytes.Repeat([]byte{0xff}, size)
		data := string(kittyFrame(42, imageRect{x: 7, y: 2, cols: 60, rows: 20}, payload))
		const prefix = "\x1b7\x1b[3;8H\x1b_Ga=T,f=100,i=42,p=1,c=60,r=20,C=1,q=2,"
		const end = "\x1b\\\x1b8"
		if !strings.HasPrefix(data, prefix) || !strings.HasSuffix(data, end) {
			t.Fatal("incorrect placement or cursor save/restore")
		}
		chunks := strings.Split(strings.TrimSuffix(strings.TrimPrefix(data, prefix), end), "\x1b\\\x1b_Gq=2,")
		var encoded strings.Builder
		for i, chunk := range chunks {
			flag, body, ok := strings.Cut(chunk, ";")
			last := i == len(chunks)-1
			if !ok || len(body) > 4096 || len(body) == 0 || (last && flag != "m=0") || (!last && flag != "m=1") {
				t.Fatalf("invalid chunk %d of %d: %s, length %d", i, len(chunks), flag, len(body))
			}
			encoded.WriteString(body)
		}
		if encoded.String() != base64.StdEncoding.EncodeToString(payload) {
			t.Fatal("chunking changed image bytes")
		}
	}
}

func TestInlineScrollAndClear(t *testing.T) {
	var tty bytes.Buffer
	p := inlinePreview{tty: &tty, visible: true, request: viewport{height: 400}, maxOffset: 450}
	for _, step := range []struct {
		key  tcell.Key
		want int
	}{
		{tcell.KeyPgDn, 400}, {tcell.KeyPgDn, 450}, {tcell.KeyUp, 410},
		{tcell.KeyHome, 0}, {tcell.KeyUp, 0}, {tcell.KeyEnd, 450}, {tcell.KeyPgUp, 50},
	} {
		p.handleKey(tcell.NewEventKey(step.key, 0, tcell.ModNone))
		if p.request.offset != step.want {
			t.Fatalf("after %v got offset %d, want %d", step.key, p.request.offset, step.want)
		}
	}
	p.reset()
	p.reset()
	want := fmt.Sprintf("\x1b_Ga=d,d=I,i=%d,q=2;\x1b\\", os.Getpid())
	if tty.String() != want || p.request.offset != 0 || p.visible {
		t.Fatalf("unexpected state after clearing image: %q", tty.String())
	}
}
