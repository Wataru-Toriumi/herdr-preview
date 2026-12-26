package main

import (
	"bytes"
	"encoding/base64"
	"strings"
	"testing"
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
