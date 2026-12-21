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

// Direct imports only. SDK internals and indirect dependencies need separate review.
func TestKeeperDiagnosticsBoundary(t *testing.T) {
	for _, module := range []string{"chain", "pyramid", "ai"} {
		dir := filepath.Join("..", "x", module, "keeper")
		files := 0
		err := filepath.WalkDir(dir, func(path string, entry fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if entry.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return nil
			}
			files++
			file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
			if err != nil {
				return err
			}
			for _, spec := range file.Imports {
				name, err := strconv.Unquote(spec.Path.Value)
				if err != nil {
					return err
				}
				for _, deny := range []string{"net", "os", "math/rand", "crypto/rand", "github.com/prometheus", "go.opentelemetry.io", "github.com/xpective/inpinity-pyramid/chain/ai-engine"} {
					if name == deny || strings.HasPrefix(name, deny+"/") {
						t.Errorf("%s directly imports %q", path, name)
					}
				}
			}
			return nil
		})
		if err != nil || files == 0 {
			t.Fatalf("keeper scan %s (%d files): %v", module, files, err)
		}
	}
}
