package cmd

import (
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
	for _, heading := range []string{
		"### 6.1 Global Flags",
		"### 6.2 Configuration Commands",
		"### 6.3 Workout Commands",
		"### 6.4 Routine Commands",
		"### 6.5 Exercise Commands",
		"### 6.6 Folder Commands",
		"### 6.7 Stats/Analytics Commands",
	} {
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
