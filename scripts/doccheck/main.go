// Command doccheck checks the documents of the repository in the current
// directory:
//
//	go run ./scripts/doccheck
//
// It fails when a file that every repository needs is missing, when a relative
// link leads to a file or heading that does not exist, or when a template
// marker was left in a document. Links to other sites are not checked.
package main

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// requiredFiles is the file set of the repository baseline, section 6.
var requiredFiles = []string{
	"README.md",
	"CONTRIBUTING.md",
	"CODEOWNERS",
	"AGENTS.md",
	"CLAUDE.md",
	"CHANGELOG.md",
	"SECURITY.md",
	"LICENSE",
	".editorconfig",
	".markdownlint-cli2.yaml",
	"docs/architecture.md",
	"docs/runbook.md",
	"docs/onboarding.md",
	"docs/policy/repository-policy.md",
	"docs/prd/README.md",
	"docs/prd/PRD-template.md",
	"docs/tdd/README.md",
	"docs/tdd/TDD-template.md",
	"docs/adr/README.md",
	"docs/adr/adr-template.md",
	"docs/adr/0000-use-madr.md",
}

// skippedDirs hold other worktrees, build output and Git's own files.
var skippedDirs = []string{".git", ".claude", "dist", "node_modules"}

var (
	codeSpan = regexp.MustCompile("`[^`]*`")
	link     = regexp.MustCompile(`\]\(([^)\s]+)\)`)
	linkText = regexp.MustCompile(`\[([^\]]*)\]\([^)]*\)`)
	heading  = regexp.MustCompile(`^#{1,6} +(.+?) *$`)
	notSlug  = regexp.MustCompile(`[^\p{L}\p{N} _-]`)
	marker   = "{{" + "FILL"
)

func main() {
	problems, err := check(".")
	if err != nil {
		fmt.Fprintln(os.Stderr, "doccheck:", err)
		os.Exit(2)
	}
	for _, p := range problems {
		fmt.Fprintln(os.Stderr, p)
	}
	if len(problems) > 0 {
		os.Exit(1)
	}
	fmt.Println("doccheck: required files, links and template markers are in order")
}

// check returns one line per problem in the documents under root.
func check(root string) ([]string, error) {
	var problems []string
	for _, name := range requiredFiles {
		if _, err := os.Stat(filepath.Join(root, name)); err != nil {
			problems = append(problems, name+": required file is missing")
		}
	}
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if slices.Contains(skippedDirs, d.Name()) {
				return filepath.SkipDir
			}
			return nil
		}
		if filepath.Ext(path) != ".md" || strings.HasSuffix(path, "-template.md") {
			return nil
		}
		found, err := checkDocument(root, path)
		problems = append(problems, found...)
		return err
	})
	return problems, err
}

// checkDocument returns the broken links and template markers in one document.
func checkDocument(root, path string) ([]string, error) {
	lines, err := prose(path)
	if err != nil {
		return nil, err
	}
	name, err := filepath.Rel(root, path)
	if err != nil {
		return nil, err
	}
	name = filepath.ToSlash(name)

	var problems []string
	for i, line := range lines {
		if strings.Contains(line, marker) {
			problems = append(problems, fmt.Sprintf("%s:%d: template marker is not filled in", name, i+1))
		}
		for _, m := range link.FindAllStringSubmatch(codeSpan.ReplaceAllString(line, ""), -1) {
			if reason := brokenLink(path, m[1]); reason != "" {
				problems = append(problems, fmt.Sprintf("%s:%d: broken link %q: %s", name, i+1, m[1], reason))
			}
		}
	}
	return problems, nil
}

// brokenLink says why target, a link in the document at path, leads nowhere.
// It returns "" for a link that works or that leads to another site.
func brokenLink(path, target string) string {
	if strings.Contains(target, "://") || strings.HasPrefix(target, "mailto:") {
		return ""
	}
	file, anchor, hasAnchor := strings.Cut(target, "#")
	if file != "" {
		path = filepath.Join(filepath.Dir(path), filepath.FromSlash(file))
	}
	if _, err := os.Stat(path); err != nil {
		return "no such file"
	}
	if !hasAnchor || filepath.Ext(path) != ".md" {
		return ""
	}
	lines, err := prose(path)
	if err != nil {
		return err.Error()
	}
	if !slices.Contains(anchors(lines), anchor) {
		return "no such heading"
	}
	return ""
}

// anchors returns the anchors GitHub gives the headings in lines.
func anchors(lines []string) []string {
	var found []string
	seen := map[string]int{}
	for _, line := range lines {
		m := heading.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		text := linkText.ReplaceAllString(m[1], "$1")
		slug := strings.ReplaceAll(notSlug.ReplaceAllString(strings.ToLower(text), ""), " ", "-")
		n := seen[slug]
		seen[slug]++
		if n > 0 {
			slug = fmt.Sprintf("%s-%d", slug, n)
		}
		found = append(found, slug)
	}
	return found
}

// prose returns the lines of a document, with those in code blocks blank.
func prose(path string) ([]string, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	lines := strings.Split(strings.ReplaceAll(string(raw), "\r\n", "\n"), "\n")
	inCode := false
	for i, line := range lines {
		isFence := strings.HasPrefix(strings.TrimSpace(line), "```")
		if isFence {
			inCode = !inCode
		}
		if isFence || inCode {
			lines[i] = ""
		}
	}
	return lines, nil
}
