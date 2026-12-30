package search_documents_test

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/MasayukiFukada/PjDoc/internal/features/search_documents"
)

func TestSearchDocuments_Spec_UTF8MultibyteSnippetTruncation(t *testing.T) {
	tempDir := t.TempDir()
	line := "検索キーワード " + strings.Repeat("あいうえお😀", 30)
	if err := os.WriteFile(filepath.Join(tempDir, "ja.md"), []byte(line), 0644); err != nil {
		t.Fatalf("write failed: %v", err)
	}

	results, err := search_documents.SearchDocuments(tempDir, "検索キーワード")
	if err != nil {
		t.Fatalf("SearchDocuments failed: %v", err)
	}
	if len(results) != 1 {
		t.Fatalf("len(results) = %d, want 1", len(results))
	}

	snippet := results[0].Snippet
	if !utf8.ValidString(snippet) {
		t.Errorf("snippet is not valid UTF-8: %q", snippet)
	}
	if !strings.HasSuffix(snippet, "...") {
		t.Errorf("snippet should end with '...': %q", snippet)
	}
	if got := utf8.RuneCountInString(snippet); got != 123 {
		t.Errorf("snippet rune count = %d, want 123 (120 runes + '...')", got)
	}
}

func TestSearchDocuments_Spec_LongLineOver64KB(t *testing.T) {
	tempDir := t.TempDir()
	longLine := strings.Repeat("a", 100*1024)
	content := longLine + "\nTargetAfterLongLine\n"
	if err := os.WriteFile(filepath.Join(tempDir, "big.md"), []byte(content), 0644); err != nil {
		t.Fatalf("write failed: %v", err)
	}

	results, err := search_documents.SearchDocuments(tempDir, "TargetAfterLongLine")
	if err != nil {
		t.Fatalf("SearchDocuments failed: %v", err)
	}
	if len(results) != 1 {
		t.Fatalf("len(results) = %d, want 1", len(results))
	}
	if results[0].LineNumber != 2 {
		t.Errorf("LineNumber = %d, want 2", results[0].LineNumber)
	}
}

func TestSearchDocuments_Spec_ExcludesHiddenAndVendorDirs(t *testing.T) {
	tempDir := t.TempDir()
	files := []string{
		".git/note.md",
		".hidden/note.md",
		"node_modules/pkg/note.md",
		"vendor/pkg/note.md",
		"docs/note.md",
	}
	for _, rel := range files {
		full := filepath.Join(tempDir, rel)
		if err := os.MkdirAll(filepath.Dir(full), 0755); err != nil {
			t.Fatalf("mkdir failed for %s: %v", rel, err)
		}
		if err := os.WriteFile(full, []byte("UniqueToken"), 0644); err != nil {
			t.Fatalf("write failed for %s: %v", rel, err)
		}
	}

	results, err := search_documents.SearchDocuments(tempDir, "UniqueToken")
	if err != nil {
		t.Fatalf("SearchDocuments failed: %v", err)
	}
	if len(results) != 1 {
		t.Fatalf("len(results) = %d, want 1; got %+v", len(results), results)
	}
	if results[0].Path != "docs/note.md" {
		t.Errorf("result path = %q, want %q", results[0].Path, "docs/note.md")
	}
}

func TestHandler_Spec_NoMatchesReturnsEmptyJSONArray(t *testing.T) {
	tempDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(tempDir, "doc.md"), []byte("hello world"), 0644); err != nil {
		t.Fatalf("write failed: %v", err)
	}

	handler := search_documents.NewHandler(tempDir)
	req := httptest.NewRequest(http.MethodGet, "/api/search?q=NoSuchKeywordXYZ", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if body := strings.TrimSpace(rec.Body.String()); body != "[]" {
		t.Errorf("body = %q, want %q", body, "[]")
	}
}

func TestHandler_Spec_DoesNotLeakInternalError(t *testing.T) {
	const secretMarker = "secret_search_path_pjdoc_test"
	handler := search_documents.NewHandler("/nonexistent/" + secretMarker)

	req := httptest.NewRequest(http.MethodGet, "/api/search?q=test", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
	}
	if strings.Contains(rec.Body.String(), secretMarker) {
		t.Errorf("response body leaked internal path: %q", rec.Body.String())
	}
}

func FuzzSearchDocuments(f *testing.F) {
	tempDir := f.TempDir()
	sample := "# Title 日本語 😀\n" + strings.Repeat("あいうえお😀", 40) + "\n<script>alert(1)</script>\n"
	if err := os.WriteFile(filepath.Join(tempDir, "fuzz.md"), []byte(sample), 0644); err != nil {
		f.Fatalf("write failed: %v", err)
	}

	seeds := []string{"", "   ", "日本語", "😀", "../", "<script>", "\x00"}
	for _, s := range seeds {
		f.Add(s)
	}

	f.Fuzz(func(t *testing.T, query string) {
		results, err := search_documents.SearchDocuments(tempDir, query)
		if err != nil {
			t.Fatalf("unexpected error for query %q: %v", query, err)
		}
		for _, r := range results {
			if !utf8.ValidString(r.Snippet) {
				t.Errorf("invalid UTF-8 snippet for query %q: %q", query, r.Snippet)
			}
		}
	})
}
