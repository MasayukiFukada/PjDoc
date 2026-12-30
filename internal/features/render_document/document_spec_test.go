package render_document_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/MasayukiFukada/PjDoc/internal/features/render_document"
)

func TestReadDocument_Spec_StrictInvalidPath(t *testing.T) {
	tempDir := t.TempDir()

	cases := []struct {
		name string
		path string
	}{
		{name: "parent traversal", path: "../secret.txt"},
		{name: "absolute path", path: "/etc/passwd"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := render_document.ReadDocument(tempDir, tc.path)
			if !errors.Is(err, render_document.ErrInvalidPath) {
				t.Fatalf("ReadDocument(%q) error = %v, want ErrInvalidPath", tc.path, err)
			}
		})
	}
}

func TestReadDocument_Spec_RejectsNonMarkdownAndHidden(t *testing.T) {
	tempDir := t.TempDir()

	files := map[string]string{
		".env":                       "SECRET=1",
		".git/config":                "[core]",
		"main.go":                    "package main",
		".hidden/secret.md":          "# Hidden",
		"node_modules/pkg/README.md": "# NodePkg",
		"vendor/lib/doc.md":          "# Vendor",
		"docs/UPPER.MD":              "# Upper",
		"docs/valid.md":              "# Valid",
	}

	for rel, content := range files {
		full := filepath.Join(tempDir, rel)
		if err := os.MkdirAll(filepath.Dir(full), 0755); err != nil {
			t.Fatalf("mkdir failed for %s: %v", rel, err)
		}
		if err := os.WriteFile(full, []byte(content), 0644); err != nil {
			t.Fatalf("write failed for %s: %v", rel, err)
		}
	}

	// Internal symlinks pointing to excluded or non-markdown files must also be rejected
	if err := os.Symlink(filepath.Join(tempDir, ".env"), filepath.Join(tempDir, "docs/env_link.md")); err != nil {
		t.Fatalf("symlink failed: %v", err)
	}
	if err := os.Symlink(filepath.Join(tempDir, "main.go"), filepath.Join(tempDir, "docs/go_link.md")); err != nil {
		t.Fatalf("symlink failed: %v", err)
	}

	rejected := []string{
		".env",
		".git/config",
		"main.go",
		".hidden/secret.md",
		"node_modules/pkg/README.md",
		"vendor/lib/doc.md",
		"docs/env_link.md",
		"docs/go_link.md",
	}
	for _, rel := range rejected {
		t.Run("reject_"+rel, func(t *testing.T) {
			_, err := render_document.ReadDocument(tempDir, rel)
			if !errors.Is(err, render_document.ErrInvalidPath) {
				t.Errorf("ReadDocument(%q) error = %v, want ErrInvalidPath", rel, err)
			}
		})
	}

	allowed := []string{
		"docs/valid.md",
		"docs/UPPER.MD",
	}
	for _, rel := range allowed {
		t.Run("allow_"+rel, func(t *testing.T) {
			doc, err := render_document.ReadDocument(tempDir, rel)
			if err != nil {
				t.Fatalf("ReadDocument(%q) unexpected error: %v", rel, err)
			}
			if doc.Content != files[rel] {
				t.Errorf("ReadDocument(%q) content = %q, want %q", rel, doc.Content, files[rel])
			}
		})
	}
}

func TestHandler_Spec_DoesNotLeakInternalError(t *testing.T) {
	const secretMarker = "secret_doc_path_pjdoc_test"
	handler := render_document.NewHandler("/nonexistent/" + secretMarker)

	req := httptest.NewRequest(http.MethodGet, "/api/document?path=README.md", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
	}
	if strings.Contains(rec.Body.String(), secretMarker) {
		t.Errorf("response body leaked internal path: %q", rec.Body.String())
	}
}
