package pathfilter

import (
	"path/filepath"
	"strings"
)

// IsExcludedName は隠しファイル/ディレクトリや除外対象ディレクトリ名かを判定します。
func IsExcludedName(name string) bool {
	return strings.HasPrefix(name, ".") || name == "node_modules" || name == "vendor"
}

// HasExcludedSegment は相対パス内のいずれかの要素に除外対象が含まれるかを判定します。
func HasExcludedSegment(relPath string) bool {
	cleaned := filepath.ToSlash(filepath.Clean(relPath))
	if cleaned == "." || cleaned == "" {
		return false
	}
	for _, seg := range strings.Split(cleaned, "/") {
		if seg == "" || seg == "." {
			continue
		}
		if IsExcludedName(seg) {
			return true
		}
	}
	return false
}

// IsMarkdownFile は拡張子が .md（大文字小文字不問）であるかを判定します。
func IsMarkdownFile(name string) bool {
	return strings.HasSuffix(strings.ToLower(name), ".md")
}
