package main

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"io"
	"os"
)

// Kitty places the image at the cursor. Preserve tcell's cursor position and
// transmit at most 4096 base64 characters per graphics command.
func kittyFrame(id int, rect imageRect, png []byte) []byte {
	var buf bytes.Buffer
	fmt.Fprintf(&buf, "\x1b7\x1b[%d;%dH\x1b_Ga=T,f=100,i=%d,p=1,c=%d,r=%d,C=1,q=2,",
		rect.y+1, rect.x+1, id, rect.cols, rect.rows)
	data := base64.StdEncoding.EncodeToString(png)
	for len(data) > 4096 {
		buf.WriteString("m=1;")
		buf.WriteString(data[:4096])
		buf.WriteString("\x1b\\\x1b_Gq=2,")
		data = data[4096:]
	}
	buf.WriteString("m=0;")
	buf.WriteString(data)
	buf.WriteString("\x1b\\\x1b8")
	return buf.Bytes()
}

type imageRect struct {
	x, y, cols, rows int
}

func writeKittyFrame(tty io.Writer, rect imageRect, png []byte) error {
	_, err := tty.Write(kittyFrame(os.Getpid(), rect, png))
	return err
}

func deleteKittyFrame(tty io.Writer) {
	fmt.Fprintf(tty, "\x1b_Ga=d,d=I,i=%d,q=2;\x1b\\", os.Getpid())
}
