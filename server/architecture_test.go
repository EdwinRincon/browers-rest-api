package server

import (
	"go/parser"
	"go/token"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// TestDependenciesPointToTheDomain protects the hexagonal architecture: the rules of the
// club know nothing about HTTP or the database.
func TestDependenciesPointToTheDomain(t *testing.T) {
	const module = "github.com/EdwinRincon/browersfc-api/"
	allowed := map[string][]string{
		"../domain":                  nil,
		"../internal/domain/service": {module + "domain"},
	}
	for dir, internal := range allowed {
		files, err := filepath.Glob(filepath.Join(dir, "*.go"))
		if err != nil || len(files) == 0 {
			t.Fatalf("%s: %d files, %v", dir, len(files), err)
		}
		for _, name := range files {
			file, err := parser.ParseFile(token.NewFileSet(), name, nil, parser.ImportsOnly)
			if err != nil {
				t.Fatal(err)
			}
			for _, spec := range file.Imports {
				path := strings.Trim(spec.Path.Value, `"`)
				standard := !strings.Contains(strings.Split(path, "/")[0], ".")
				if path == "database/sql" || path == "net/http" || !standard && !slices.Contains(internal, path) {
					t.Errorf("%s imports %s", name, path)
				}
			}
		}
	}
}
