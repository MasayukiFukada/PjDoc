package search_documents

import (
	"encoding/json"
	"log"
	"net/http"
)

// Handler は全文検索リクエストを処理する HTTP ハンドラーです。
type Handler struct {
	RootDir string
}

// NewHandler は Handler のインスタンスを生成します。
func NewHandler(rootDir string) *Handler {
	return &Handler{RootDir: rootDir}
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	query := r.URL.Query().Get("q")
	results, err := SearchDocuments(h.RootDir, query)
	if err != nil {
		log.Printf("search_documents: search failed: %v", err)
		http.Error(w, "Failed to search documents", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(results)
}
