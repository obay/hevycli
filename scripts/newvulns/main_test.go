package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// What govulncheck prints: a finding without a function is a vulnerable module
// or package that the code does not call.
const (
	header = `{"config": {"protocol_version": "v1.0.0"}}`

	uncalled = `{"finding": {"osv": "GO-1", "trace": [{"module": "example.com/m", "version": "v1.0.0", "package": "example.com/m/p"}]}}`

	parse = `{"finding": {"osv": "GO-1", "fixed_version": "v1.2.0", "trace": [
		{"module": "example.com/m", "version": "v1.0.0", "package": "example.com/m/p", "function": "Parse"},
		{"module": "example.com/a", "package": "example.com/a/cmd", "function": "main", "position": {"filename": "cmd/a.go", "line": 12}}]}}`

	parseElsewhere = `{"finding": {"osv": "GO-1", "fixed_version": "v1.2.0", "trace": [
		{"module": "example.com/m", "version": "v1.1.0", "package": "example.com/m/p", "function": "Parse"},
		{"module": "example.com/a", "package": "example.com/a/cmd", "function": "run", "position": {"filename": "cmd/b.go", "line": 90}}]}}`

	read = `{"finding": {"osv": "GO-1", "trace": [
		{"module": "example.com/m", "version": "v1.0.0", "package": "example.com/m/p", "receiver": "*T", "function": "Read"},
		{"module": "example.com/a", "package": "example.com/a/cmd", "function": "main", "position": {"filename": "cmd/a.go", "line": 13}}]}}`

	parseOther = `{"finding": {"osv": "GO-2", "trace": [
		{"module": "example.com/m", "version": "v1.0.0", "package": "example.com/m/p", "function": "Parse"},
		{"module": "example.com/a", "package": "example.com/a/cmd", "function": "main", "position": {"filename": "cmd/a.go", "line": 12}}]}}`
)

// scanner stands in for govulncheck: it prints the findings that the scanned
// directory holds in a file.
var scanner = []string{"cat", "findings.json"}

// repository returns a Git repository with the findings of base committed, and
// those of head in the working tree. An empty string leaves the file out.
func repository(t *testing.T, base, head string) string {
	t.Helper()
	dir := t.TempDir()
	git := func(args ...string) {
		cmd := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@example.com", "-c", "commit.gpgsign=false"}, args...)...)
		cmd.Dir = dir
		out, err := cmd.CombinedOutput()
		require.NoError(t, err, string(out))
	}
	findings := filepath.Join(dir, "findings.json")
	write := func(content string) {
		if content == "" {
			require.NoError(t, os.RemoveAll(findings))
			return
		}
		require.NoError(t, os.WriteFile(findings, []byte(content), 0o644))
	}
	git("init", "-q")
	write(base)
	git("add", "--all")
	git("commit", "-q", "--allow-empty", "-m", "base")
	write(head)
	return dir
}

func join(findings ...string) string { return strings.Join(findings, "\n") }

func TestCheck(t *testing.T) {
	tests := []struct {
		name       string
		base, head string
		want       bool
		output     []string
	}{
		{
			"no vulnerable function is called",
			join(header), join(header, uncalled),
			true, []string{"newvulns: the change adds no call to a vulnerable function"},
		},
		{
			"the change calls a vulnerable function",
			join(header), join(header, uncalled, parse),
			false, []string{"added by this change: GO-1: example.com/m/p.Parse of example.com/m@v1.0.0 (fixed in v1.2.0), used at cmd/a.go:12"},
		},
		{
			"the base calls it too, from another line and in another version",
			join(header, parseElsewhere), join(header, parse),
			true, []string{"already in the base: GO-1: example.com/m/p.Parse", "newvulns: the change adds no call"},
		},
		{
			"the change calls another function with the same vulnerability",
			join(header, parse), join(header, parse, read),
			false, []string{"already in the base: GO-1: example.com/m/p.Parse", "added by this change: GO-1: example.com/m/p.*T.Read"},
		},
		{
			"the change brings another vulnerability in the same function",
			join(header, parse), join(header, parse, parseOther),
			false, []string{"added by this change: GO-2: example.com/m/p.Parse"},
		},
		{
			"the change removes the call",
			join(header, parse), join(header),
			true, []string{"newvulns: the change adds no call"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out bytes.Buffer
			ok, err := check(repository(t, tt.base, tt.head), "HEAD", scanner, &out)
			require.NoError(t, err)
			assert.Equal(t, tt.want, ok)
			for _, want := range tt.output {
				assert.Contains(t, out.String(), want)
			}
		})
	}
}

// A scan that did not work must never look like a scan that found nothing.
func TestCheckFailsWhenItCannotCompare(t *testing.T) {
	tests := []struct {
		name       string
		base, head string
		ref        string
	}{
		{"the scan of the change fails", header, "", "HEAD"},
		{"the scan of the base fails", "", join(header, parse), "HEAD"},
		{"the scan prints something else", header, "no findings", "HEAD"},
		{"the scan prints nothing", header, " ", "HEAD"},
		{"the base does not exist", header, join(header, parse), "nowhere"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ok, err := check(repository(t, tt.base, tt.head), tt.ref, scanner, &bytes.Buffer{})
			assert.Error(t, err)
			assert.False(t, ok)
		})
	}
}
