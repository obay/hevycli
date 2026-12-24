package main

import (
	"os"
	"regexp"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
)

// GoReleaser drops a commit from the release's commit list when its subject
// matches any changelog exclude filter in .goreleaser.yaml.
func TestReleaseCommitListLeavesOutScopedMaintenanceCommits(t *testing.T) {
	raw, err := os.ReadFile(".goreleaser.yaml")
	require.NoError(t, err)

	var config struct {
		Changelog struct {
			Filters struct {
				Exclude []string `yaml:"exclude"`
			} `yaml:"filters"`
		} `yaml:"changelog"`
	}
	require.NoError(t, yaml.Unmarshal(raw, &config))
	require.NotEmpty(t, config.Changelog.Filters.Exclude)

	var filters []*regexp.Regexp
	for _, pattern := range config.Changelog.Filters.Exclude {
		filter, err := regexp.Compile(pattern)
		require.NoError(t, err)
		filters = append(filters, filter)
	}
	listed := func(subject string) bool {
		for _, filter := range filters {
			if filter.MatchString(subject) {
				return false
			}
		}
		return true
	}

	for _, tt := range []struct {
		subject string
		listed  bool
	}{
		{"docs: describe the merge procedure", false},
		{"test: cover an empty reply", false},
		{"ci: add a markdown job", false},
		{"chore: tidy modules", false},
		{"docs(changelog): say when config reports an invalid API key", false},
		{"test(cmd): cover an empty reply", false},
		{"ci(release): mint a token for the tap", false},
		{"chore(deps): bump cobra", false},

		{"fix: show the API's own message for a 403", true},
		{"fix(stats): count whole days", true},
		{"feat(e2e): add a live suite", true},
		{"fix(test): give each command its own coverage directory", true},
		{"fix: say why docs(changelog): was listed", true},
		// A breaking change is listed whatever its type.
		{"chore!: drop Go 1.23", true},
		{"chore(deps)!: drop Go 1.23", true},
	} {
		t.Run(tt.subject, func(t *testing.T) {
			assert.Equal(t, tt.listed, listed(tt.subject))
		})
	}
}
