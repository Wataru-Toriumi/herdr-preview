// Package watcher monitors a single preview path across file replacements.
package watcher

import (
	"context"
	"os"
	"time"
)

const interval = 150 * time.Millisecond

// Watch takes a snapshot before returning so saves during the initial read
// aren't missed. It calls notify on a background goroutine after a quiet poll.
func Watch(ctx context.Context, path string, notify func()) {
	previous, _ := os.Stat(path)
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		pending := false
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				current, _ := os.Stat(path)
				if !sameFile(previous, current) {
					previous = current
					pending = true
				} else if pending && ctx.Err() == nil {
					pending = false
					notify()
				}
			}
		}
	}()
}

// A missing file is a stable state too. Keep checking the path so a later
// creation or an editor's rename over the original file is detected.
func sameFile(a, b os.FileInfo) bool {
	if a == nil || b == nil {
		return a == b
	}
	return os.SameFile(a, b) && a.Size() == b.Size() && a.ModTime().Equal(b.ModTime()) && a.Mode() == b.Mode()
}
