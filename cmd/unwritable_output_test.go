package cmd

import (
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// HEV-708: a command whose output cannot be written, such as to a full disk, says so and
// does not exit with 0. After a write it says that the record is saved, because whoever
// sends it again has it twice.
func TestOutputThatCannotBeWritten(t *testing.T) {
	readOnly, err := os.Open(os.DevNull) // writing to it fails, as to a full disk
	require.NoError(t, err)
	t.Cleanup(func() { _ = readOnly.Close() })
	_, refused := readOnly.Write([]byte("x"))
	require.Error(t, refused)
	reason := errors.Unwrap(refused).Error()
	saved := map[string]string{
		"workout create":  "the workout was saved in Hevy, do not send it again",
		"workout update":  "the workout was saved in Hevy, do not send it again",
		"routine create":  "the routine was saved in Hevy, do not send it again",
		"routine update":  "the routine was saved in Hevy, do not send it again",
		"exercise create": "the exercise was saved in Hevy, do not send it again",
		"folder create":   "the folder was saved in Hevy, do not send it again",
		"config set":      "the setting was saved",
	}
	reads := map[string]string{ // the next step, which must not send the record again
		"workout create":  "hevycli workout get x1",
		"workout update":  "hevycli workout get x1",
		"routine create":  "hevycli routine get x1",
		"routine update":  "hevycli routine get x1",
		"exercise create": "hevycli exercise get 123",
		"folder create":   "hevycli folder get 9007199254740991",
	}
	check := func(name, want string, c *cli, args ...string) {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			c.stdoutFile = readOnly

			res := c.start(args...)

			assert.Equal(t, 1, res.exitCode)
			assert.Contains(t, res.stderr, "the output could not be written: ")
			assert.Contains(t, res.stderr, want)
			assert.NotRegexp(t, `\. [a-z]`, res.stderr, "a sentence starts with a capital")
			assert.Equal(t, 1, strings.Count(res.stderr, "could not be written"), res.stderr)
			assert.Equal(t, 1, strings.Count(res.stderr, reason), res.stderr)

			if len(args) < 2 || reads[args[0]+" "+args[1]] == "" {
				return
			}
			read := reads[args[0]+" "+args[1]]
			switch format := args[len(args)-1]; format {
			case "table":
				assert.Equal(t, []string{read + " -o table"}, nextLines(res.stderr))
			case "json":
				assert.Equal(t, []string{read + " -o json"}, helpOf(t, res.stderr))
			case "axi":
				assert.Contains(t, res.stderr, "\nhelp[1]: "+read+" -o axi\n")
			}
		})
	}
	for _, command := range allCommands(rootCmd) {
		for _, run := range axiRuns[command] {
			if run.name != "result" && run.name != "empty" {
				continue
			}
			for _, format := range []string{"table", "plain", "json", "axi"} {
				if command == "workout events" && run.name == "empty" && format == "plain" {
					continue // prints nothing, so nothing is lost
				}
				check(command+"/"+run.name+"/"+format, saved[command], run.withTOON(t), append(run.arguments(t, command), "-o", format)...)
			}
		}
	}
	for _, args := range []string{"", "--help", "workout", "workout list --help", "help stats", "--version", "completion bash", "completion zsh", "completion fish", "completion powershell"} {
		check("hevycli "+args, "", axiRun{status: 200}.withTOON(t), strings.Fields(args)...)
	}
	check("hevycli --json-help", "", axiRun{status: 200}.withTOON(t), "--json-help")
}

// The error of a write to standard output is lost with fmt.Print and os.Stdout, so all
// output goes through package output.
func TestCommandsPrintThroughPackageOutput(t *testing.T) {
	files := 0
	for _, root := range []string{".", filepath.Join("..", "internal")} {
		require.NoError(t, filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
			if err != nil || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") ||
				filepath.ToSlash(path) == "../internal/output/stdout.go" {
				return err
			}
			files++
			set := token.NewFileSet()
			file, err := parser.ParseFile(set, path, nil, 0)
			if err != nil {
				return err
			}
			ast.Inspect(file, func(n ast.Node) bool {
				if used, ok := n.(*ast.SelectorExpr); ok {
					pkg, _ := used.X.(*ast.Ident)
					if pkg != nil && (pkg.Name == "fmt" && strings.HasPrefix(used.Sel.Name, "Print") || pkg.Name == "os" && used.Sel.Name == "Stdout") {
						t.Errorf("%s uses %s.%s", set.Position(n.Pos()), pkg.Name, used.Sel.Name)
					}
				}
				return true
			})
			return nil
		}))
	}
	assert.Greater(t, files, 40)
}
