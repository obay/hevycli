package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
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

// releaseHeader runs the shell steps that come before GoReleaser in the
// release workflow, as GitHub does for a pushed tag, and returns the text that
// GoReleaser is told to put above the commit list.
func releaseHeader(t *testing.T, tag string) (string, error) {
	t.Helper()
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Skip("the steps of the release workflow need bash")
	}

	raw, err := os.ReadFile(filepath.Join(".github", "workflows", "release.yaml"))
	require.NoError(t, err)
	var workflow struct {
		Jobs map[string]struct {
			Steps []struct {
				Uses string            `yaml:"uses"`
				Run  string            `yaml:"run"`
				With map[string]string `yaml:"with"`
			} `yaml:"steps"`
		} `yaml:"jobs"`
	}
	require.NoError(t, yaml.Unmarshal(raw, &workflow))

	temp := t.TempDir()
	for _, step := range workflow.Jobs["goreleaser"].Steps {
		if step.Run != "" {
			cmd := exec.Command(bash, "-e", "-c", step.Run)
			cmd.Env = append(os.Environ(), "GITHUB_REF_NAME="+tag, "RUNNER_TEMP="+temp)
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Logf("step output: %s", out)
				return "", err
			}
		}
		if !strings.HasPrefix(step.Uses, "goreleaser/goreleaser-action@") {
			continue
		}
		for _, arg := range strings.Fields(strings.ReplaceAll(step.With["args"], "${{ runner.temp }}", temp)) {
			if path, ok := strings.CutPrefix(arg, "--release-header="); ok {
				header, err := os.ReadFile(path)
				require.NoError(t, err)
				return string(header), nil
			}
		}
		require.Fail(t, "GoReleaser gets no --release-header, so the release has only the commit list")
	}
	require.Fail(t, "the release workflow does not run GoReleaser")
	return "", nil
}

func TestReleaseStartsWithTheChangelogSectionOfTheTag(t *testing.T) {
	header, err := releaseHeader(t, "v0.4.1")
	require.NoError(t, err)
	assert.True(t, strings.HasPrefix(header, "### Changes scripts may notice\n"), "starts with: %.80q", header)
	assert.Contains(t, header, "### Known issues")
	assert.NotContains(t, header, "### Breaking changes", "that is the section of v0.4.0")
}

func TestReleaseStopsWhenTheTagHasNoChangelogSection(t *testing.T) {
	_, err := releaseHeader(t, "v0.0.0-no-such-release")
	require.Error(t, err, "GoReleaser would publish a release without its notes")
}
