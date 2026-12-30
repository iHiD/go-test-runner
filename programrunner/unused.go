package programrunner

import (
	"go/ast"
	gobuild "go/build"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"strings"
)

// hasUnusedVariable reports whether a variable in main.go is declared and not used,
// which stops go build but not the traced copy, as the copy names every variable.
//
// It type-checks the package's files with every import left empty, which takes a few
// milliseconds. go/types counts a variable as used when it appears in an expression that
// it can't check, such as a call to an imported function, so the empty imports hide no
// unused variable. If a file can't be read or parsed, it returns true, and go build
// reports the error.
func hasUnusedVariable(input_dir string) bool {
	entries, err := os.ReadDir(input_dir)
	if err != nil {
		return true
	}
	fset := token.NewFileSet()
	files := []*ast.File{}
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		if match, err := gobuild.Default.MatchFile(input_dir, name); err != nil || !match {
			continue
		}
		file, err := parser.ParseFile(fset, filepath.Join(input_dir, name), nil, parser.SkipObjectResolution)
		if err != nil {
			return true
		}
		files = append(files, file)
	}

	found := false
	conf := types.Config{
		Importer:    noImports{},
		FakeImportC: true,
		Error: func(err error) {
			typeErr, ok := err.(types.Error)
			if ok && filepath.Base(fset.Position(typeErr.Pos).Filename) == tracedFile &&
				strings.Contains(typeErr.Msg, "declared and not used") {
				found = true
			}
		},
	}
	_, _ = conf.Check("main", fset, files, nil)
	return found
}

type noImports struct{}

func (noImports) Import(path string) (*types.Package, error) {
	return nil, os.ErrNotExist
}
