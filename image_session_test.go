package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/Wataru-Toriumi/herdr-preview/internal/document"
)

// The UI can be inside reset when a frame arrives. Chrome must be able to
// shut down while the callback is still waiting for the UI thread.
func TestChromeSessionStopDuringDelivery(t *testing.T) {
	if os.Getenv("HERDR_PREVIEW_TEST_CHROME") != "1" {
		t.Skip("set HERDR_PREVIEW_TEST_CHROME=1 to run with local Chrome")
	}
	delivered := make(chan imageResult, 1)
	release := make(chan struct{})
	defer close(release)
	path := filepath.Join(t.TempDir(), "example.md")
	s := startImageSession(path, document.Content{Markdown: "# example"}, func(result imageResult) {
		delivered <- result
		<-release
	})
	defer s.cancel()
	view := viewport{320, 240, 0}
	s.request(view)
	select {
	case result := <-delivered:
		if result.err != nil || result.view != view || result.session != s || len(result.frame.png) == 0 {
			t.Fatalf("unexpected frame for %+v: %v", result.view, result.err)
		}
	case <-time.After(20 * time.Second):
		t.Fatal("timed out waiting for the first frame")
	}
	stopped := make(chan struct{})
	go func() { s.stop(); close(stopped) }()
	select {
	case <-stopped:
	case <-time.After(5 * time.Second):
		t.Fatal("stopping the session blocked on frame delivery")
	}
}
