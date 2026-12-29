package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// repository returns a directory that passes the check, with files added to it
// or, when their content is empty, removed from it.
func repository(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	for _, name := range requiredFiles {
		write(t, root, name, "# Title\n")
	}
	for name, content := range files {
		if content == "" {
			require.NoError(t, os.Remove(filepath.Join(root, name)))
			continue
		}
		write(t, root, name, content)
	}
	return root
}

func write(t *testing.T, root, name, content string) {
	t.Helper()
	path := filepath.Join(root, name)
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
	require.NoError(t, os.WriteFile(path, []byte(content), 0o644))
}

func TestCheck(t *testing.T) {
	fence := "```"
	tests := []struct {
		name  string
		files map[string]string
		want  []string
	}{
		{"a complete repository", nil, nil},
		{
			"a required file is missing",
			map[string]string{"docs/runbook.md": ""},
			[]string{"docs/runbook.md: required file is missing"},
		},
		{
			"a link to a missing file",
			map[string]string{"docs/a.md": "# A\n\nSee [b](b.md) and [the readme](../README.md).\n"},
			[]string{`docs/a.md:3: broken link "b.md": no such file`},
		},
		{
			"a link to a missing heading",
			map[string]string{"docs/a.md": "# A\n\n[x](../SECURITY.md#nowhere) [y](#gone)\n"},
			[]string{
				`docs/a.md:3: broken link "../SECURITY.md#nowhere": no such heading`,
				`docs/a.md:3: broken link "#gone": no such heading`,
			},
		},
		{
			"links to headings that exist",
			map[string]string{"docs/a.md": "# A `b` & c: d\n\n## Same\n\n## Same\n\n## With [link](a.md)\n\n[1](#a-b--c-d) [2](#same) [3](#same-1) [4](#with-link)\n"},
			nil,
		},
		{
			"an image that is missing",
			map[string]string{"docs/a.md": "# A\n\n![x](x.png)\n"},
			[]string{`docs/a.md:3: broken link "x.png": no such file`},
		},
		{
			"links to other sites and links in code are not checked",
			map[string]string{"docs/a.md": "# A\n\n[x](https://example.com/x.md) [m](mailto:x) `[c](c.md)`\n\n" + fence + "text\n[d](d.md)\n# Not a heading\n" + fence + "\n"},
			nil,
		},
		{
			"a heading in a code block is not a heading",
			map[string]string{"docs/a.md": "# A\n\n[x](#not-one)\n\n" + fence + "text\n# Not one\n" + fence + "\n"},
			[]string{`docs/a.md:3: broken link "#not-one": no such heading`},
		},
		{
			"a template marker that was not filled in",
			map[string]string{"SECURITY.md": "# S\n\nReport to {{FILL: address}}.\n"},
			[]string{"SECURITY.md:3: template marker is not filled in"},
		},
		{
			"template markers in a template",
			map[string]string{"docs/adr/adr-template.md": "# {{FILL: title}}\n\n[x]({{FILL: link}})\n"},
			nil,
		},
		{
			"other worktrees and build output are not checked",
			map[string]string{".claude/worktrees/x/a.md": "[b](b.md)\n", "dist/a.md": "[b](b.md)\n"},
			nil,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := check(repository(t, tt.files))
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}
