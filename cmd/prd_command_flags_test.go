package cmd

import (
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// flagLine matches a flag in the PRD and in help text: its name, and the type
// of its value unless it takes none.
var flagLine = regexp.MustCompile(`^\s+(?:-\w, )?(--[a-z][a-z-]*)(?: (\w+))?(?:\s|$)`)

// HEV-416: section 6 of the PRD listed flags that no command has, such as
// workout start --from-routine. Every command and flag it lists must be in the
// help of hevycli, and a flag must take the same type of value.
func TestPRDCommandReferenceListsOnlyRealFlags(t *testing.T) {
	c := newCLI(t, defaultURL)
	for _, heading := range prdCommandHeadings(t) {
		t.Run(heading, func(t *testing.T) {
			var command string
			var flags map[string]string // of command, to their types
			commands := 0
			for _, line := range strings.Split(prdBlock(t, heading, "bash"), "\n") {
				if usage, ok := strings.CutPrefix(line, "hevycli "); ok {
					command = commandPath(usage)
					flags = helpFlags(t, c, command)
					commands++
					continue
				}
				if !strings.HasPrefix(strings.TrimSpace(line), "--") {
					continue
				}
				m := flagLine.FindStringSubmatch(line)
				require.NotNil(t, m, "cannot read the flag in %q", line)
				require.NotNil(t, flags, "no command above %q", line)
				valueType, ok := flags[m[1]]
				if assert.True(t, ok, "hevycli %s has no flag %s", command, m[1]) {
					assert.Equal(t, valueType, m[2], "type of hevycli %s %s", command, m[1])
				}
			}
			assert.NotZero(t, commands, "no command in the section")
		})
	}
}

// HEV-423: section 6 of the PRD left out commands and flags that exist, such as
// exercise create and config show --show-secrets. Every command and flag in the
// help of hevycli must be in it, except --help, which every command has.
func TestPRDCommandReferenceListsEveryCommandAndFlag(t *testing.T) {
	c := newCLI(t, defaultURL)
	listed := map[string]map[string]bool{} // command to its flags
	for _, heading := range prdCommandHeadings(t) {
		command := ""
		for _, line := range strings.Split(prdBlock(t, heading, "bash"), "\n") {
			if usage, ok := strings.CutPrefix(line, "hevycli "); ok {
				command = commandPath(usage)
				if listed[command] == nil {
					listed[command] = map[string]bool{}
				}
			} else if m := flagLine.FindStringSubmatch(line); m != nil {
				require.NotNil(t, listed[command], "no command above %q", line)
				listed[command][m[1]] = true
			}
		}
	}

	checked := 0
	var check func(command string)
	check = func(command string) {
		help := c.run(append(strings.Fields(command), "--help")...)
		require.Zero(t, help.exitCode, help.stderr)
		subcommands := helpSubcommands(help.stdout)
		for _, name := range subcommands {
			check(strings.TrimSpace(command + " " + name))
		}
		// A group such as config only holds commands; hevycli itself has flags.
		if command != "" && len(subcommands) > 0 {
			return
		}
		checked++
		if !assert.Contains(t, listed, command, "the PRD does not list hevycli %s", command) {
			return
		}
		own, _, _ := strings.Cut(help.stdout, "\nGlobal Flags:\n")
		_, own, _ = strings.Cut(own, "\nFlags:\n")
		for _, line := range strings.Split(own, "\n") {
			if m := flagLine.FindStringSubmatch(line); m != nil && m[1] != "--help" && (command == "" || m[1] != "--json-help") {
				assert.True(t, listed[command][m[1]], "the PRD does not list hevycli %s %s", command, m[1])
			}
		}
	}
	check("")
	assert.Greater(t, checked, 20, "too few commands found in the help")
}

// prdCommandHeadings returns the headings of the subsections of section 6.
func prdCommandHeadings(t *testing.T) []string {
	t.Helper()
	raw, err := os.ReadFile("../docs/prd/PRD-0001-hevycli.md")
	require.NoError(t, err)
	doc := strings.ReplaceAll(string(raw), "\r\n", "\n")
	headings := regexp.MustCompile(`(?m)^### 6\.\d+ .+$`).FindAllString(doc, -1)
	require.NotEmpty(t, headings, "the PRD has no section 6")
	return headings
}

// helpSubcommands returns the commands that a help text lists, without help.
func helpSubcommands(help string) []string {
	_, list, found := strings.Cut(help, "\nAvailable Commands:\n")
	if !found {
		return nil
	}
	list, _, _ = strings.Cut(list, "\n\n")
	var names []string
	for _, line := range strings.Split(list, "\n") {
		if name := strings.Fields(line)[0]; name != "help" {
			names = append(names, name)
		}
	}
	return names
}

// commandPath returns the command names at the start of a usage line, such as
// "config set" for "config set units metric|imperial". No command is nested
// deeper than two names.
func commandPath(usage string) string {
	var path []string
	for _, word := range strings.Fields(usage) {
		if len(path) == 2 || strings.ContainsAny(word[:1], "[<-") {
			break
		}
		path = append(path, word)
	}
	return strings.Join(path, " ")
}

// helpFlags returns the flags in the help of command, with their types. The
// help of an unknown subcommand is that of its parent, so the usage line must
// name command.
func helpFlags(t *testing.T, c *cli, command string) map[string]string {
	t.Helper()
	res := c.run(append(strings.Fields(command), "--help")...)
	require.Zero(t, res.exitCode, res.stderr)
	_, usage, found := strings.Cut(res.stdout, "\nUsage:\n")
	require.True(t, found, res.stdout)
	require.True(t, strings.HasPrefix(usage, strings.TrimRight("  hevycli "+command, " ")),
		"hevycli has no command %q", command)
	flags := map[string]string{}
	for _, line := range strings.Split(usage, "\n") {
		if m := flagLine.FindStringSubmatch(line); m != nil {
			flags[m[1]] = m[2]
		}
	}
	return flags
}
