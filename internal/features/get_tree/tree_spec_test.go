package get_tree_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/MasayukiFukada/PjDoc/internal/features/get_tree"
)

func TestHandler_Spec_DoesNotLeakInternalError(t *testing.T) {
	const secretMarker = "secret_path_pjdoc_test"
	handler := get_tree.NewHandler("/nonexistent/" + secretMarker)

	req := httptest.NewRequest(http.MethodGet, "/api/tree", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
	}
	if strings.Contains(rec.Body.String(), secretMarker) {
		t.Errorf("response body leaked internal path: %q", rec.Body.String())
	}
}
