package main

import (
	"context"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/MasayukiFukada/PjDoc/internal/features/watch_changes"
)

func TestDefaultHost_Spec(t *testing.T) {
	if defaultHost != "127.0.0.1" {
		t.Fatalf("defaultHost = %q, want %q", defaultHost, "127.0.0.1")
	}
}

func TestNewHTTPServer_Spec(t *testing.T) {
	srv := newHTTPServer("127.0.0.1:18080", http.NewServeMux())
	if srv.Addr != "127.0.0.1:18080" {
		t.Errorf("Addr = %q, want %q", srv.Addr, "127.0.0.1:18080")
	}
	if srv.ReadHeaderTimeout <= 0 {
		t.Errorf("ReadHeaderTimeout = %v, want > 0", srv.ReadHeaderTimeout)
	}
	if srv.WriteTimeout != 0 {
		t.Errorf("WriteTimeout = %v, want 0 (must not kill SSE connections)", srv.WriteTimeout)
	}
}

func TestWatchFileChanges_Spec_DetectsCreateModifyDeleteAndIgnoresExcluded(t *testing.T) {
	rootDir := t.TempDir()
	broadcaster := watch_changes.NewBroadcaster()
	ch := make(chan string, 10)
	broadcaster.Register(ch)
	defer broadcaster.Unregister(ch)

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		watchFileChanges(ctx, rootDir, broadcaster, 20*time.Millisecond)
	}()

	// Let initial snapshot complete
	time.Sleep(50 * time.Millisecond)

	// 1. Excluded directories must not trigger reload
	for _, rel := range []string{".git/ignored.md", "node_modules/ignored.md"} {
		full := filepath.Join(rootDir, rel)
		if err := os.MkdirAll(filepath.Dir(full), 0755); err != nil {
			t.Fatalf("mkdir failed: %v", err)
		}
		if err := os.WriteFile(full, []byte("# ignored"), 0644); err != nil {
			t.Fatalf("write failed: %v", err)
		}
	}

	select {
	case msg := <-ch:
		t.Fatalf("expected no reload for excluded dirs, got %q", msg)
	case <-time.After(100 * time.Millisecond):
	}

	// 2. Creating a markdown file must trigger reload
	newFile := filepath.Join(rootDir, "docs", "new.md")
	if err := os.MkdirAll(filepath.Dir(newFile), 0755); err != nil {
		t.Fatalf("mkdir failed: %v", err)
	}
	if err := os.WriteFile(newFile, []byte("# v1"), 0644); err != nil {
		t.Fatalf("write failed: %v", err)
	}
	waitReload(t, ch, "file create")

	// 3. Modifying a markdown file must trigger reload
	time.Sleep(25 * time.Millisecond)
	if err := os.WriteFile(newFile, []byte("# v2 updated"), 0644); err != nil {
		t.Fatalf("modify failed: %v", err)
	}
	waitReload(t, ch, "file modify")

	// 4. Deleting a markdown file must trigger reload
	if err := os.Remove(newFile); err != nil {
		t.Fatalf("remove failed: %v", err)
	}
	waitReload(t, ch, "file delete")

	// 5. Cancelling context must stop watcher promptly
	cancel()
	select {
	case <-done:
	case <-time.After(500 * time.Millisecond):
		t.Fatal("watchFileChanges did not stop promptly after context cancellation")
	}
}

func waitReload(t *testing.T, ch <-chan string, action string) {
	t.Helper()
	select {
	case msg := <-ch:
		if msg != "reload" {
			t.Fatalf("after %s: got %q, want %q", action, msg, "reload")
		}
	case <-time.After(500 * time.Millisecond):
		t.Fatalf("timed out waiting for reload after %s", action)
	}
}
