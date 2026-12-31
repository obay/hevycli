package toon

import (
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ADR-0004: replacing the library is a change in one place, and no value gets around the
// checks of this package.
func TestOnlyThisPackageImportsTheLibrary(t *testing.T) {
	root, err := filepath.Abs("../..")
	require.NoError(t, err)
	importers := map[string]bool{}
	err = filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() && path != root && (strings.HasPrefix(entry.Name(), ".") || entry.Name() == "node_modules") {
			return filepath.SkipDir
		}
		if filepath.Ext(path) != ".go" {
			return nil
		}
		file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		for _, imported := range file.Imports {
			if strings.HasPrefix(imported.Path.Value, `"github.com/toon-format/`) {
				dir, _ := filepath.Rel(root, filepath.Dir(path))
				importers[filepath.ToSlash(dir)] = true
			}
		}
		return nil
	})

	require.NoError(t, err)
	assert.Equal(t, map[string]bool{"internal/toon": true}, importers)
}
