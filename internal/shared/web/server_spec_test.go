package web_test

import (
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"testing"
)

func TestEmbeddedAssets_Spec_MatchesWebDirectory(t *testing.T) {
	webDir := filepath.Join("..", "..", "..", "web")
	assetsDir := "assets"

	listFiles := func(root string) map[string][]byte {
		t.Helper()
		files := make(map[string][]byte)
		err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				return nil
			}
			rel, err := filepath.Rel(root, path)
			if err != nil {
				return err
			}
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			files[filepath.ToSlash(rel)] = data
			return nil
		})
		if err != nil {
			t.Fatalf("failed to walk %s: %v", root, err)
		}
		return files
	}

	webFiles := listFiles(webDir)
	assetFiles := listFiles(assetsDir)

	keys := func(m map[string][]byte) []string {
		out := make([]string, 0, len(m))
		for k := range m {
			out = append(out, k)
		}
		sort.Strings(out)
		return out
	}

	webKeys := keys(webFiles)
	assetKeys := keys(assetFiles)
	if !reflect.DeepEqual(webKeys, assetKeys) {
		t.Fatalf("file list mismatch: web=%v assets=%v", webKeys, assetKeys)
	}

	for _, name := range webKeys {
		if !bytes.Equal(webFiles[name], assetFiles[name]) {
			t.Errorf("asset mismatch for %s between web/ and internal/shared/web/assets/", name)
		}
	}
}
