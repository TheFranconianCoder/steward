package app

import (
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// TestCleanArchitectureDependencyRule enforces that feature modules only
// depend on their own package and the Go standard library. Feature packages
// may not import each other, adapters, infrastructure, or the composition
// root.
func TestCleanArchitectureDependencyRule(t *testing.T) {
	root := filepath.Join("..", "..")
	dirs := []string{
		filepath.Join(root, "internal", "features"),
	}
	for _, dir := range dirs {
		err := filepath.WalkDir(dir, func(path string, entry fs.DirEntry, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}
			if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".go") {
				return nil
			}
			file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
			if err != nil {
				t.Fatalf("parse %s: %v", path, err)
			}
			for _, spec := range file.Imports {
				importPath, err := strconv.Unquote(spec.Path.Value)
				if err != nil {
					t.Fatalf("parse import in %s: %v", path, err)
				}
				first, _, _ := strings.Cut(importPath, "/")
				if strings.Contains(first, ".") {
					t.Errorf("%s imports %q; the inner layers may only import the standard library", path, importPath)
				}
			}

			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
}
