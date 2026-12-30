package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSnapshotMarkdownFiles_Review_ExcludesHiddenFilesAndVendor(t *testing.T) {
	rootDir := t.TempDir()

	files := []string{
		".ignored.md",
		".git/ignored.md",
		"vendor/ignored.md",
		"node_modules/ignored.md",
		"docs/valid.md",
	}
	for _, rel := range files {
		full := filepath.Join(rootDir, rel)
		if err := os.MkdirAll(filepath.Dir(full), 0755); err != nil {
			t.Fatalf("mkdir failed for %s: %v", rel, err)
		}
		if err := os.WriteFile(full, []byte("# doc"), 0644); err != nil {
			t.Fatalf("write failed for %s: %v", rel, err)
		}
	}

	snap := snapshotMarkdownFiles(rootDir)
	expected := filepath.Join(rootDir, "docs", "valid.md")
	if len(snap) != 1 {
		t.Fatalf("len(snap) = %d, want 1; got %v", len(snap), snap)
	}
	if _, ok := snap[expected]; !ok {
		t.Errorf("expected %q in snapshot, got %v", expected, snap)
	}
}
