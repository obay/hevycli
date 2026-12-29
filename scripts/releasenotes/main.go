// Command releasenotes prints the section of one version from a changelog that
// it reads on standard input. The release workflow puts that text above the
// commit list of the GitHub release:
//
//	go run ./scripts/releasenotes v1.2.3 < CHANGELOG.md
//
// It fails when the version has no section, or an empty one, so that a release
// is never published without its notes.
package main

import (
	"fmt"
	"io"
	"os"
	"strings"
)

func main() {
	if err := run(os.Args[1:], os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "releasenotes:", err)
		os.Exit(1)
	}
}

func run(args []string, in io.Reader, out io.Writer) error {
	if len(args) != 1 {
		return fmt.Errorf("usage: releasenotes <version> < CHANGELOG.md")
	}
	changelog, err := io.ReadAll(in)
	if err != nil {
		return fmt.Errorf("read the changelog: %w", err)
	}
	notes, err := section(string(changelog), args[0])
	if err != nil {
		return err
	}
	_, err = io.WriteString(out, notes)
	return err
}

// section returns the text between the heading "## <version>", or
// "## <version> - <date>", and the next heading of that level, without the
// heading itself: the release already has the version as its title.
func section(changelog, version string) (string, error) {
	var notes []string
	found, inCode := false, false
	for _, line := range strings.Split(strings.ReplaceAll(changelog, "\r\n", "\n"), "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "```") {
			inCode = !inCode
		}
		if heading, ok := strings.CutPrefix(line, "## "); ok && !inCode {
			if found {
				break
			}
			name, _, _ := strings.Cut(strings.TrimSpace(heading), " - ")
			found = version != "" && name == version
			continue
		}
		if found {
			notes = append(notes, line)
		}
	}
	if !found {
		return "", fmt.Errorf("CHANGELOG.md has no section \"## %s\"", version)
	}
	text := strings.TrimSpace(strings.Join(notes, "\n"))
	if text == "" {
		return "", fmt.Errorf("the section \"## %s\" in CHANGELOG.md is empty", version)
	}
	return text + "\n", nil
}
