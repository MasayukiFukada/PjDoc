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

// maxSearchFileBytes は巨大ファイルによるメモリ枯渇を防ぐ検索対象サイズ上限です。
const maxSearchFileBytes = 10 * 1024 * 1024

// SearchDocuments は指定ディレクトリ配下の Markdown からキーワードに一致する箇所を探索します。
func SearchDocuments(rootDir, query string) ([]*MatchResult, error) {
	if strings.TrimSpace(query) == "" {
		return []*MatchResult{}, nil
	}

	absRootDir, err := filepath.Abs(rootDir)
	if err != nil {
		return nil, err
	}
	evalRootDir, err := filepath.EvalSymlinks(absRootDir)
	if err != nil {
		return nil, err
	}

	queryLower := strings.ToLower(query)
	results := make([]*MatchResult, 0)

	err = filepath.Walk(absRootDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			if path == absRootDir {
				return err
			}
			return nil
		}

		name := info.Name()
		// rootDir 自身はベース名が "." や隠しフォルダ名でも除外しない
		if path != absRootDir && pathfilter.IsExcludedName(name) {
			if info.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}

		if info.IsDir() {
			return nil
		}

		if !pathfilter.IsMarkdownFile(name) {
			return nil
		}

		// シンボリックリンクを含む実パスがルート配下・非除外・.md であることを検証する
		evalPath, err := filepath.EvalSymlinks(path)
		if err != nil {
			return nil
		}
		relToEvalRoot, err := filepath.Rel(evalRootDir, evalPath)
		if err != nil || relToEvalRoot == ".." || strings.HasPrefix(relToEvalRoot, ".."+string(os.PathSeparator)) || filepath.IsAbs(relToEvalRoot) {
			return nil
		}
		if pathfilter.HasExcludedSegment(relToEvalRoot) || !pathfilter.IsMarkdownFile(evalPath) {
			return nil
		}
		evalInfo, err := os.Stat(evalPath)
		if err != nil || evalInfo.IsDir() {
			return nil
		}

		relPath, err := filepath.Rel(absRootDir, path)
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

		// 2. 本文へのマッチングチェック (行長制限なし・ファイル全体の上限サイズあり)
		file, err := os.Open(evalPath)
		if err != nil {
			return nil
		}
		defer file.Close()

		reader := bufio.NewReader(io.LimitReader(file, maxSearchFileBytes))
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
