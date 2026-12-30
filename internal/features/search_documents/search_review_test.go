package search_documents_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/MasayukiFukada/PjDoc/internal/features/search_documents"
)

func TestSearchDocuments_Review_ExcludesHiddenFilesAndSymlinks(t *testing.T) {
	rootDir := t.TempDir()
	outsideDir := t.TempDir()

	writeFile := func(path, content string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatalf("mkdir failed for %s: %v", path, err)
		}
		if err := os.WriteFile(path, []byte(content), 0644); err != nil {
			t.Fatalf("write failed for %s: %v", path, err)
		}
	}

	writeFile(filepath.Join(rootDir, ".secret.md"), "LeakToken hidden dotfile")
	writeFile(filepath.Join(rootDir, ".env"), "LeakToken env secret")
	writeFile(filepath.Join(outsideDir, "outside.md"), "LeakToken outside secret")
	writeFile(filepath.Join(rootDir, "docs", "valid.md"), "LeakToken allowed doc")

	if err := os.Symlink(filepath.Join(rootDir, ".env"), filepath.Join(rootDir, "docs", "env_link.md")); err != nil {
		t.Fatalf("symlink failed: %v", err)
	}
	if err := os.Symlink(filepath.Join(outsideDir, "outside.md"), filepath.Join(rootDir, "docs", "outside_link.md")); err != nil {
		t.Fatalf("symlink failed: %v", err)
	}
	if err := os.Symlink(filepath.Join(rootDir, ".secret.md"), filepath.Join(rootDir, "docs", "secret_link.md")); err != nil {
		t.Fatalf("symlink failed: %v", err)
	}

	results, err := search_documents.SearchDocuments(rootDir, "LeakToken")
	if err != nil {
		t.Fatalf("SearchDocuments failed: %v", err)
	}
	if len(results) != 1 {
		t.Fatalf("len(results) = %d, want 1; got %+v", len(results), results)
	}
	if results[0].Path != "docs/valid.md" {
		t.Errorf("result path = %q, want %q", results[0].Path, "docs/valid.md")
	}
}

func TestSearchDocuments_Review_RootDirDotAndHiddenBasename(t *testing.T) {
	t.Run("relative dot rootDir", func(t *testing.T) {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "readme.md"), []byte("RootDotToken"), 0644); err != nil {
			t.Fatalf("write failed: %v", err)
		}
		prevDir, err := os.Getwd()
		if err != nil {
			t.Fatalf("getwd failed: %v", err)
		}
		if err := os.Chdir(dir); err != nil {
			t.Fatalf("chdir failed: %v", err)
		}
		t.Cleanup(func() {
			_ = os.Chdir(prevDir)
		})

		results, err := search_documents.SearchDocuments(".", "RootDotToken")
		if err != nil {
			t.Fatalf("SearchDocuments('.') failed: %v", err)
		}
		if len(results) != 1 || results[0].Path != "readme.md" {
			t.Fatalf("results = %+v, want single readme.md match", results)
		}
	})

	t.Run("hidden basename rootDir", func(t *testing.T) {
		rootDir := filepath.Join(t.TempDir(), ".docs")
		if err := os.MkdirAll(rootDir, 0755); err != nil {
			t.Fatalf("mkdir failed: %v", err)
		}
		if err := os.WriteFile(filepath.Join(rootDir, "guide.md"), []byte("HiddenRootToken"), 0644); err != nil {
			t.Fatalf("write failed: %v", err)
		}

		results, err := search_documents.SearchDocuments(rootDir, "HiddenRootToken")
		if err != nil {
			t.Fatalf("SearchDocuments(%q) failed: %v", rootDir, err)
		}
		if len(results) != 1 || results[0].Path != "guide.md" {
			t.Fatalf("results = %+v, want single guide.md match", results)
		}
	})
}

func TestSearchDocuments_Review_Exact120RunesNotTruncated(t *testing.T) {
	rootDir := t.TempDir()
	exact := "語" + strings.Repeat("あ", 119)
	if utf8.RuneCountInString(exact) != 120 {
		t.Fatalf("test setup error: rune count = %d", utf8.RuneCountInString(exact))
	}
	if err := os.WriteFile(filepath.Join(rootDir, "exact.md"), []byte(exact), 0644); err != nil {
		t.Fatalf("write failed: %v", err)
	}

	results, err := search_documents.SearchDocuments(rootDir, "語")
	if err != nil {
		t.Fatalf("SearchDocuments failed: %v", err)
	}
	if len(results) != 1 {
		t.Fatalf("len(results) = %d, want 1", len(results))
	}
	if results[0].Snippet != exact {
		t.Errorf("exact 120-rune snippet should not be truncated: got %q", results[0].Snippet)
	}
}
