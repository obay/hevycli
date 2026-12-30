// Command newvulns fails when the working tree calls a function with a known
// vulnerability that the base commit does not call:
//
//	go run ./scripts/newvulns origin/main govulncheck -format json ./...
//
// The arguments after the base commit are the scan. It runs on both sides, one
// right after the other, with the same tools and the same Go version. So a
// vulnerability that is published today counts for both, and does not block a
// change that has nothing to do with it. It is printed as a warning instead.
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func main() {
	if len(os.Args) < 3 {
		fmt.Fprintln(os.Stderr, "usage: newvulns <base commit> <govulncheck command that prints JSON>...")
		os.Exit(2)
	}
	var out bytes.Buffer
	ok, err := check(".", os.Args[1], os.Args[2:], &out)
	fmt.Print(out.String())
	if err != nil {
		fmt.Fprintln(os.Stderr, "newvulns:", err)
		os.Exit(2)
	}
	if !ok {
		os.Exit(1)
	}
}

// frame is one step of the way from the code to a vulnerable function.
type frame struct {
	Module   string `json:"module"`
	Version  string `json:"version"`
	Package  string `json:"package"`
	Receiver string `json:"receiver"`
	Function string `json:"function"`
	Position *struct {
		Filename string `json:"filename"`
		Line     int    `json:"line"`
	} `json:"position"`
}

// finding is a vulnerability that govulncheck reports. The first frame of the
// trace is the vulnerable function, the last one is in the scanned code.
type finding struct {
	OSV          string  `json:"osv"`
	FixedVersion string  `json:"fixed_version"`
	Trace        []frame `json:"trace"`
}

// key says which findings are the same in two scans: the same vulnerability in
// the same function, wherever it is called from and in whatever version.
func (f finding) key() string {
	symbol := f.Trace[0].Function
	if f.Trace[0].Receiver != "" {
		symbol = f.Trace[0].Receiver + "." + symbol
	}
	return f.OSV + ": " + f.Trace[0].Package + "." + symbol
}

func (f finding) String() string {
	s := fmt.Sprintf("%s of %s@%s", f.key(), f.Trace[0].Module, f.Trace[0].Version)
	if f.FixedVersion != "" {
		s += " (fixed in " + f.FixedVersion + ")"
	}
	if p := f.Trace[len(f.Trace)-1].Position; p != nil {
		s += fmt.Sprintf(", used at %s:%d", p.Filename, p.Line)
	}
	return s + ", see https://pkg.go.dev/vuln/" + f.OSV
}

// check compares the working tree in dir with the commit base, and reports
// whether the working tree calls no additional vulnerable function.
func check(dir, base string, scanner []string, out *bytes.Buffer) (bool, error) {
	head, err := scan(dir, scanner)
	if err != nil {
		return false, fmt.Errorf("scan of the change: %w", err)
	}
	known := map[string]bool{}
	if len(head) > 0 {
		findings, err := scanCommit(dir, base, scanner)
		if err != nil {
			return false, fmt.Errorf("scan of the base %s: %w", base, err)
		}
		for _, f := range findings {
			known[f.key()] = true
		}
	}

	// GitHub shows lines that start like this on the pull request.
	warning, failure := "", ""
	if os.Getenv("GITHUB_ACTIONS") == "true" {
		warning, failure = "::warning::", "::error::"
	}
	ok := true
	for _, f := range head {
		if known[f.key()] {
			fmt.Fprintf(out, "%salready in the base: %s\n", warning, f)
		} else {
			fmt.Fprintf(out, "%sadded by this change: %s\n", failure, f)
			ok = false
		}
	}
	if ok {
		fmt.Fprintln(out, "newvulns: the change adds no call to a vulnerable function")
	}
	return ok, nil
}

// scanCommit scans the files of a commit in a temporary directory.
func scanCommit(dir, commit string, scanner []string) (findings []finding, err error) {
	tmp, err := os.MkdirTemp("", "newvulns-")
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, os.RemoveAll(tmp)) }()

	archive := filepath.Join(tmp, "base.tar")
	files := filepath.Join(tmp, "base")
	if err := os.Mkdir(files, 0o755); err != nil {
		return nil, err
	}
	if _, err := run(dir, "git", "archive", "--output="+archive, commit); err != nil {
		return nil, err
	}
	if _, err := run(files, "tar", "-xf", archive); err != nil {
		return nil, err
	}
	return scan(files, scanner)
}

// scan returns the vulnerable functions that the code in dir calls.
func scan(dir string, scanner []string) ([]finding, error) {
	raw, err := run(dir, scanner[0], scanner[1:]...)
	if err != nil {
		return nil, err
	}
	var findings []finding
	complete := false
	for d := json.NewDecoder(strings.NewReader(raw)); ; {
		var message struct {
			Config  *struct{} `json:"config"`
			Finding *finding  `json:"finding"`
		}
		if err := d.Decode(&message); errors.Is(err, io.EOF) {
			break
		} else if err != nil {
			return nil, fmt.Errorf("output of the scan: %w", err)
		}
		complete = complete || message.Config != nil
		if f := message.Finding; f != nil && len(f.Trace) > 0 && f.Trace[0].Function != "" {
			findings = append(findings, *f)
		}
	}
	if !complete {
		return nil, errors.New("the scan did not print its configuration, so it did not run")
	}
	return findings, nil
}

// run returns what a command in dir prints.
func run(dir, name string, args ...string) (string, error) {
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	cmd.Stderr = os.Stderr
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("%s: %w", name, err)
	}
	return string(out), nil
}
