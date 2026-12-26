// Package kitty writes Kitty graphics commands for the preview pane.
package kitty

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"io"
	"os"
)

// Kitty places the image at the cursor. Preserve the cursor position and
// transmit at most 4096 base64 characters per graphics command.
func frame(id int, rect Rect, png []byte) []byte {
	var buf bytes.Buffer
	fmt.Fprintf(&buf, "\x1b7\x1b[%d;%dH\x1b_Ga=T,f=100,i=%d,p=1,c=%d,r=%d,C=1,q=2,",
		rect.Y+1, rect.X+1, id, rect.Cols, rect.Rows)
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

// Rect describes a placement in terminal cells with a zero-based origin.
type Rect struct {
	X, Y, Cols, Rows int
}

// WriteFrame displays a PNG using the process ID as the image ID.
func WriteFrame(tty io.Writer, rect Rect, png []byte) error {
	_, err := tty.Write(frame(os.Getpid(), rect, png))
	return err
}

// DeleteFrame removes this process's image from the terminal.
func DeleteFrame(tty io.Writer) {
	fmt.Fprintf(tty, "\x1b_Ga=d,d=I,i=%d,q=2;\x1b\\", os.Getpid())
}
