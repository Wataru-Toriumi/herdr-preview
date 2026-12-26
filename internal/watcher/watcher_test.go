package watcher

import (
	"context"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

func TestWatch(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "note.md")
	write := func(name, text string) {
		t.Helper()
		if err := os.WriteFile(name, []byte(text), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write(path, "original")
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		var calls atomic.Int32
		Watch(ctx, path, func() { calls.Add(1) })
		synctest.Wait()
		poll := func(want int32) {
			t.Helper()
			time.Sleep(interval)
			synctest.Wait()
			if got := calls.Load(); got != want {
				t.Fatalf("got %d notifications, want %d", got, want)
			}
		}
		write(filepath.Join(dir, "other.md"), "unrelated")
		poll(0)
		poll(0)
		for _, text := range []string{"A", "AB", "ABC"} {
			write(path, text)
			poll(0)
		}
		poll(1)
		poll(1)

		// Replace the file without changing its size or modification time.
		info, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		tmp := filepath.Join(dir, "tmp")
		write(tmp, "DEF")
		if err := os.Chtimes(tmp, info.ModTime(), info.ModTime()); err != nil {
			t.Fatal(err)
		}
		if err := os.Rename(tmp, path); err != nil {
			t.Fatal(err)
		}
		poll(1)
		poll(2)
		write(path, "after replacement")
		poll(2)
		poll(3)
		if err := os.Remove(path); err != nil {
			t.Fatal(err)
		}
		poll(3)
		poll(4)
		poll(4)
		write(path, "restored")
		poll(4)
		poll(5)
		write(path, "pending")
		poll(5)
		cancel()
		poll(5)
	})
}
