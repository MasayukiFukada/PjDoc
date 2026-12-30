package pathfilter_test

import (
	"testing"

	"github.com/MasayukiFukada/PjDoc/internal/shared/pathfilter"
)

func TestIsExcludedName(t *testing.T) {
	cases := []struct {
		name string
		want bool
	}{
		{".git", true},
		{".env", true},
		{".secret.md", true},
		{"node_modules", true},
		{"vendor", true},
		{"docs", false},
		{"README.md", false},
		{"", false},
	}
	for _, tc := range cases {
		if got := pathfilter.IsExcludedName(tc.name); got != tc.want {
			t.Errorf("IsExcludedName(%q) = %v, want %v", tc.name, got, tc.want)
		}
	}
}

func TestHasExcludedSegment(t *testing.T) {
	cases := []struct {
		path string
		want bool
	}{
		{"", false},
		{".", false},
		{"docs/guide.md", false},
		{".env", true},
		{"a/.b/c.md", true},
		{"node_modules/pkg/README.md", true},
		{"vendor/lib/doc.md", true},
	}
	for _, tc := range cases {
		if got := pathfilter.HasExcludedSegment(tc.path); got != tc.want {
			t.Errorf("HasExcludedSegment(%q) = %v, want %v", tc.path, got, tc.want)
		}
	}
}

func TestIsMarkdownFile(t *testing.T) {
	cases := []struct {
		name string
		want bool
	}{
		{"README.md", true},
		{"UPPER.MD", true},
		{"notes.Md", true},
		{"main.go", false},
		{"README.md.bak", false},
		{"", false},
	}
	for _, tc := range cases {
		if got := pathfilter.IsMarkdownFile(tc.name); got != tc.want {
			t.Errorf("IsMarkdownFile(%q) = %v, want %v", tc.name, got, tc.want)
		}
	}
}
