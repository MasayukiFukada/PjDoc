package search_documents

import (
	"bufio"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/MasayukiFukada/PjDoc/internal/shared/pathfilter"
)

// MatchResult は検索のヒット情報を格納する構造体です。
type MatchResult struct {
	Path       string `json:"path"`
	FileName   string `json:"fileName"`
	LineNumber int    `json:"lineNumber,omitempty"`
	Snippet    string `json:"snippet,omitempty"`
	IsTitle    bool   `json:"isTitle,omitempty"`
}

// SearchDocuments は指定ディレクトリ配下の Markdown からキーワードに一致する箇所を探索します。
func SearchDocuments(rootDir, query string) ([]*MatchResult, error) {
	if strings.TrimSpace(query) == "" {
		return []*MatchResult{}, nil
	}

	queryLower := strings.ToLower(query)
	results := make([]*MatchResult, 0)

	err := filepath.Walk(rootDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			if path == rootDir {
				return err
			}
			return nil
		}

		name := info.Name()
		// 隠しフォルダ・ドットファイルはスキップ
		if info.IsDir() {
			if pathfilter.IsExcludedName(name) {
				return filepath.SkipDir
			}
			return nil
		}

		if !pathfilter.IsMarkdownFile(name) {
			return nil
		}

		relPath, err := filepath.Rel(rootDir, path)
		if err != nil {
			return nil
		}
		relPathSlash := filepath.ToSlash(relPath)

		// 1. ファイル名へのマッチングチェック
		if strings.Contains(strings.ToLower(name), queryLower) {
			results = append(results, &MatchResult{
				Path:     relPathSlash,
				FileName: name,
				IsTitle:  true,
			})
		}

		// 2. 本文へのマッチングチェック (行長上限なし)
		file, err := os.Open(path)
		if err != nil {
			return nil
		}
		defer file.Close()

		reader := bufio.NewReader(file)
		lineNum := 0
		for {
			lineText, readErr := reader.ReadString('\n')
			if readErr != nil && readErr != io.EOF {
				break
			}
			if len(lineText) > 0 || readErr == nil {
				lineNum++
				lineText = strings.TrimRight(lineText, "\r\n")
				if strings.Contains(strings.ToLower(lineText), queryLower) {
					snippet := strings.TrimSpace(lineText)
					runes := []rune(snippet)
					if len(runes) > 120 {
						snippet = string(runes[:120]) + "..."
					}
					results = append(results, &MatchResult{
						Path:       relPathSlash,
						FileName:   name,
						LineNumber: lineNum,
						Snippet:    snippet,
					})
				}
			}
			if readErr == io.EOF {
				break
			}
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return results, nil
}
