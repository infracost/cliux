package cliux_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// extras are components that are functions, not types.
var extras = []string{"Marks", "Status"}

// Every component needs a README entry and an example.
func TestEveryComponentIsDocumented(t *testing.T) {
	readme, err := os.ReadFile("README.md")
	require.NoError(t, err)
	headings := map[string]bool{}
	for _, line := range strings.Split(string(readme), "\n") {
		if name, ok := strings.CutPrefix(strings.TrimSpace(line), "### "); ok {
			headings[strings.TrimSpace(name)] = true
		}
	}

	names := append(components(t, "view", "prompt", "spinner"), extras...)
	require.Contains(t, names, "Table", "found no components; is the parse broken?")
	for _, name := range names {
		assert.True(t, headings[name], "README.md has no \"### %s\" entry", name)
		example := filepath.Join("_examples", strings.ToLower(name), "main.go")
		_, err := os.Stat(example)
		assert.NoError(t, err, "%s has no example at %s", name, example)
	}
}

// components are the exported struct and slice types in dirs that have a
// Render or Run method.
func components(t *testing.T, dirs ...string) []string {
	t.Helper()
	var names []string
	for _, dir := range dirs {
		fset := token.NewFileSet()
		pkgs, err := parser.ParseDir(fset, dir, func(fi os.FileInfo) bool {
			return !strings.HasSuffix(fi.Name(), "_test.go")
		}, 0)
		require.NoError(t, err)

		types := map[string]bool{}
		methods := map[string]bool{}
		for _, pkg := range pkgs {
			for _, file := range pkg.Files {
				for _, decl := range file.Decls {
					switch d := decl.(type) {
					case *ast.GenDecl:
						for _, spec := range d.Specs {
							ts, ok := spec.(*ast.TypeSpec)
							if !ok || !ts.Name.IsExported() {
								continue
							}
							switch ts.Type.(type) {
							case *ast.StructType, *ast.ArrayType:
								types[ts.Name.Name] = true
							}
						}
					case *ast.FuncDecl:
						if d.Recv == nil || len(d.Recv.List) == 0 {
							continue
						}
						if d.Name.Name == "Render" || d.Name.Name == "Run" {
							methods[receiver(d.Recv.List[0].Type)] = true
						}
					}
				}
			}
		}
		for name := range types {
			if methods[name] {
				names = append(names, name)
			}
		}
	}
	sort.Strings(names)
	return names
}

// receiver is the type name of a method receiver: T, *T, T[X] or T[X, Y].
func receiver(e ast.Expr) string {
	switch e := e.(type) {
	case *ast.Ident:
		return e.Name
	case *ast.StarExpr:
		return receiver(e.X)
	case *ast.IndexExpr:
		return receiver(e.X)
	case *ast.IndexListExpr:
		return receiver(e.X)
	}
	return ""
}
