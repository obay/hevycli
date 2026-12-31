package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
)

// What a release publishes is only known once it is public, so these tests
// check the configuration that signs it. scripts/smoke.sh checks the packages.

type workflowStep struct {
	Name  string            `yaml:"name"`
	Uses  string            `yaml:"uses"`
	Run   string            `yaml:"run"`
	Shell string            `yaml:"shell"`
	With  map[string]string `yaml:"with"`
}

type workflowJob struct {
	Needs       string            `yaml:"needs"`
	Permissions map[string]string `yaml:"permissions"`
	Steps       []workflowStep    `yaml:"steps"`
}

func workflowJobs(t *testing.T, name string) map[string]workflowJob {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(".github", "workflows", name))
	require.NoError(t, err)
	var workflow struct {
		Jobs map[string]workflowJob `yaml:"jobs"`
	}
	require.NoError(t, yaml.Unmarshal(raw, &workflow))
	return workflow.Jobs
}

// findStep returns the position of the first step that uses an action.
func findStep(t *testing.T, job workflowJob, action string) (int, workflowStep) {
	t.Helper()
	for i, step := range job.Steps {
		if strings.HasPrefix(step.Uses, action+"@") {
			return i, step
		}
	}
	require.Failf(t, "missing step", "no step uses %s", action)
	return 0, workflowStep{}
}

func TestReleaseSignsTheChecksumsWithTheIdentityOfTheWorkflow(t *testing.T) {
	raw, err := os.ReadFile(".goreleaser.yaml")
	require.NoError(t, err)
	var config struct {
		Signs []struct {
			Cmd       string   `yaml:"cmd"`
			Artifacts string   `yaml:"artifacts"`
			Args      []string `yaml:"args"`
		} `yaml:"signs"`
	}
	require.NoError(t, yaml.Unmarshal(raw, &config))
	require.Len(t, config.Signs, 1)
	assert.Equal(t, "cosign", config.Signs[0].Cmd)
	assert.Equal(t, "checksum", config.Signs[0].Artifacts)
	assert.NotContains(t, strings.Join(config.Signs[0].Args, " "), "--key", "a key would have to be kept secret")

	job := workflowJobs(t, "release.yaml")["goreleaser"]
	assert.Equal(t, "write", job.Permissions["id-token"], "without it there is no identity to sign with")
}

func TestReleaseAttestsWhatGoReleaserBuilt(t *testing.T) {
	job := workflowJobs(t, "release.yaml")["goreleaser"]
	build, _ := findStep(t, job, "goreleaser/goreleaser-action")
	attest, step := findStep(t, job, "actions/attest")
	assert.Greater(t, attest, build)
	assert.Equal(t, "dist/checksums.txt", step.With["subject-checksums"])
	assert.Equal(t, "write", job.Permissions["attestations"])
}

// The job that publishes can sign as this repository, so nothing in it may
// change without a commit here.
func TestReleaseUsesExactVersions(t *testing.T) {
	commit := regexp.MustCompile(`@[0-9a-f]{40}$`)
	exact := regexp.MustCompile(`^v\d+\.\d+\.\d+$`)
	jobs := workflowJobs(t, "release.yaml")
	for name, job := range jobs {
		for _, step := range job.Steps {
			if step.Uses != "" {
				assert.Regexp(t, commit, step.Uses, "job %s", name)
			}
		}
		_, step := findStep(t, job, "actions/setup-go")
		assert.Equal(t, ".go-version", step.With["go-version-file"], "job %s", name)
		assert.Empty(t, step.With["go-version"], "it would win over the file")
	}

	version, err := os.ReadFile(".go-version")
	require.NoError(t, err)
	assert.Regexp(t, `^\d+\.\d+\.\d+\n$`, string(version))

	packaging := workflowJobs(t, "ci.yaml")["package"]
	for action, input := range map[string]string{
		"goreleaser/goreleaser-action":      "version",
		"anchore/sbom-action/download-syft": "syft-version",
	} {
		_, step := findStep(t, jobs["goreleaser"], action)
		assert.Regexp(t, exact, step.With[input], action)
		_, inCI := findStep(t, packaging, action)
		assert.Equal(t, step.With[input], inCI.With[input], "CI must package with the release's %s", action)
	}
	_, step := findStep(t, jobs["goreleaser"], "sigstore/cosign-installer")
	assert.Regexp(t, exact, step.With["cosign-release"])
}

// A pinned Go gets old: CI scans with the latest one, so only this scan sees a
// vulnerability in the Go that the release is built with.
func TestReleaseWaitsForTheVulnerabilityScan(t *testing.T) {
	jobs := workflowJobs(t, "release.yaml")
	scan, ok := jobs[jobs["goreleaser"].Needs]
	require.True(t, ok, "the job that publishes needs no other job")
	var commands []string
	for _, step := range scan.Steps {
		commands = append(commands, step.Run)
	}
	assert.Contains(t, commands, "make scan-vulnerabilities")
}

func TestReadmeVerifiesTheIdentityThatSigns(t *testing.T) {
	readme, err := os.ReadFile("README.md")
	require.NoError(t, err)
	for _, want := range []string{
		"https://github.com/obay/hevycli/.github/workflows/release.yaml@refs/tags/v",
		"https://token.actions.githubusercontent.com",
	} {
		assert.True(t, strings.Contains(string(readme), want), "README.md does not name %s", want)
	}
}
