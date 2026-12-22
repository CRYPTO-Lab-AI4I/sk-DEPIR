package liftrs

import (
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// Check every source build tag without executing an MPI/CUDA backend. Numerical
// references may read retained experiment fixtures in tests;runtime imports may
// not depend on benchmark packages. This keeps command/library deployment clean.
func TestImplementationImportBoundary(t *testing.T) {
	root := filepath.Join("..", "..")
	for _, directory := range []string{"cmd", "encoding"} {
		err := filepath.WalkDir(filepath.Join(root, directory), func(path string, entry fs.DirEntry, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}
			if entry.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return nil
			}
			file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
			if err != nil {
				return err
			}
			for _, imported := range file.Imports {
				name, err := strconv.Unquote(imported.Path.Value)
				if err != nil {
					return err
				}
				if strings.HasPrefix(name, "github.com/CRYPTO-Lab-AI4I/sk-DEPIR/experiments/") {
					t.Errorf("runtime experiment import in %s: %s", path, name)
				}
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
}
