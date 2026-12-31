package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// runDueStep runs the step of the Attestation workflow that asks whether an
// attestation is due, with a stand-in for the go command. It returns the
// reminder that the next step would read, and whether the step failed.
func runDueStep(t *testing.T, fakeGo string) (string, error) {
	t.Helper()
	var step workflowStep
	for _, s := range workflowJobs(t, "attestation.yaml")["remind"].Steps {
		if s.Name == "See whether an attestation is due" {
			step = s
		}
	}
	require.NotEmpty(t, step.Run)

	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "go"), []byte("#!/bin/sh\n"+fakeGo+"\n"), 0o755))
	script := filepath.Join(dir, "step.sh")
	require.NoError(t, os.WriteFile(script, []byte(step.Run), 0o600))

	// How GitHub starts a step: only "shell: bash" turns pipefail on.
	args := []string{"-e", script}
	if step.Shell == "bash" {
		args = []string{"--noprofile", "--norc", "-eo", "pipefail", script}
	}
	cmd := exec.Command("bash", args...)
	cmd.Env = append(os.Environ(), "PATH="+dir+string(os.PathListSeparator)+os.Getenv("PATH"), "RUNNER_TEMP="+dir)
	runErr := cmd.Run()

	reminder, err := os.ReadFile(filepath.Join(dir, "reminder.md"))
	require.NoError(t, err)
	return string(reminder), runErr
}

func TestAttestationWorkflowKeepsTheReminder(t *testing.T) {
	reminder, err := runDueStep(t, "echo 'It is due.'")
	require.NoError(t, err)
	assert.Equal(t, "It is due.\n", reminder)
}

// A record that cannot be read leaves an empty reminder, and the next step
// takes that for "not due". So the step itself has to fail.
func TestAttestationWorkflowFailsWhenTheRecordCannotBeRead(t *testing.T) {
	_, err := runDueStep(t, "exit 1")
	assert.Error(t, err)
}
