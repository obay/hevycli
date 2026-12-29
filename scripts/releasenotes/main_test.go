package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const changelog = `# Changelog

About this file.

## v1.10.0

### Fixes

- **A fix.** Details.

` + "```bash\n## a comment, not a heading\nhevycli workout list\n```" + `

- Another fix.

## v1.1.0

- The oldest entry.

## v1.0.1

## v1.0.0
`

func TestSectionReturnsOnlyTheNotesOfThatVersion(t *testing.T) {
	notes, err := section(changelog, "v1.10.0")
	require.NoError(t, err)
	assert.Equal(t, "### Fixes\n\n- **A fix.** Details.\n\n"+
		"```bash\n## a comment, not a heading\nhevycli workout list\n```"+
		"\n\n- Another fix.\n", notes)

	notes, err = section(changelog, "v1.1.0")
	require.NoError(t, err)
	assert.Equal(t, "- The oldest entry.\n", notes)
}

func TestSectionReadsWindowsLineEndings(t *testing.T) {
	notes, err := section("## v2.0.0\r\n\r\n- A fix.\r\n\r\n## v1.0.0\r\n", "v2.0.0")
	require.NoError(t, err)
	assert.Equal(t, "- A fix.\n", notes)
}

// HEV-651: the headings of the changelog carry the release date.
func TestSectionAcceptsADateInTheHeading(t *testing.T) {
	const dated = "## v2.0.0 - 2026-12-27\n\n- A fix.\n\n## v2.0.0-rc.1 - 2026-12-26\n\n- A candidate.\n"
	notes, err := section(dated, "v2.0.0")
	require.NoError(t, err)
	assert.Equal(t, "- A fix.\n", notes)

	notes, err = section(dated, "v2.0.0-rc.1")
	require.NoError(t, err)
	assert.Equal(t, "- A candidate.\n", notes)
}

func TestSectionFailsWithoutNotes(t *testing.T) {
	for name, version := range map[string]string{
		"no section":                    "v3.0.0",
		"only a longer version matches": "v1.1",
		"a release candidate":           "v1.10.0-rc.1",
		"empty section":                 "v1.0.1",
		"empty last section":            "v1.0.0",
		"no version":                    "",
	} {
		t.Run(name, func(t *testing.T) {
			notes, err := section(changelog, version)
			require.Error(t, err)
			assert.Contains(t, err.Error(), "CHANGELOG.md")
			assert.Empty(t, notes)
		})
	}
}
