package prompt

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// A function of this package named after a Go builtin, such as min, hides the
// builtin from the whole package.
func TestNoFunctionHidesAGoBuiltin(t *testing.T) {
	files, err := filepath.Glob("*.go")
	require.NoError(t, err)
	require.NotEmpty(t, files)

	fset := token.NewFileSet()
	for _, name := range files {
		file, err := parser.ParseFile(fset, name, nil, parser.SkipObjectResolution)
		require.NoError(t, err)
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Recv != nil {
				continue // a method hides nothing
			}
			assert.Nil(t, types.Universe.Lookup(fn.Name.Name),
				"%s: func %s hides Go's builtin", fset.Position(fn.Pos()), fn.Name.Name)
		}
	}
}
