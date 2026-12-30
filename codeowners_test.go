package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// scripts/codeowners.sh asks GitHub, so these tests put a gh of their own in
// front of the real one. It logs its arguments and applies the filter with jq.
func TestCodeownersScript(t *testing.T) {
	if _, err := exec.LookPath("jq"); err != nil {
		t.Skip("needs jq")
	}
	tests := []struct {
		name   string
		gh     string // what the fake gh does with the answer of GitHub
		fails  bool
		output string
	}{
		{"no errors", `printf %s '{"errors":[]}'`, false, "codeowners: GitHub finds no errors at abc123\n"},
		{
			"an owner without access",
			`printf %s '{"errors":[{"line":28,"kind":"Unknown owner","source":"/b @nobody\n","path":"CODEOWNERS"}]}'`,
			true, "CODEOWNERS:28: Unknown owner: /b @nobody\n",
		},
		{"GitHub does not answer", `printf %s '{"message":"Not Found"}'; exit 1`, true, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			fake := "#!/bin/sh\necho \"$2\" > \"" + dir + "/request\"\nanswer() { " + tt.gh + "; }\n" +
				"out=$(answer) || exit 1\nprintf '%s' \"$out\" | jq -r \"$4\"\n"
			require.NoError(t, os.WriteFile(filepath.Join(dir, "gh"), []byte(fake), 0o755))

			cmd := exec.Command("sh", "scripts/codeowners.sh", "abc123")
			cmd.Env = append(os.Environ(), "PATH="+dir+string(os.PathListSeparator)+os.Getenv("PATH"))
			out, err := cmd.Output()

			assert.Equal(t, tt.fails, err != nil, "error: %v", err)
			assert.Equal(t, tt.output, string(out))
			request, err := os.ReadFile(filepath.Join(dir, "request"))
			require.NoError(t, err)
			assert.Equal(t, "repos/{owner}/{repo}/codeowners/errors?ref=abc123\n", string(request))
		})
	}
}
