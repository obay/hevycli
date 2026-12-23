package e2e

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func TestCheckReadOnly_AllowsReadCommands(t *testing.T) {
	for _, line := range []string{
		"workout list",
		"workout list --all -o json",
		"workout list --page 2 --limit 5 -o plain",
		"workout list --since=2024-01-01",
		"workout get some-id -o json",
		"workout count",
		"workout events --since 2024-01-01 -o json",
		"routine get some-id",
		"folder get 12",
		"exercise search bench --muscle chest",
		"stats progress bench --metric 1rm",
		"config show",
		"completion bash",
		"version",
	} {
		if err := CheckReadOnly(strings.Fields(line)); err != nil {
			t.Errorf("%q refused: %v", line, err)
		}
	}
}

func TestCheckReadOnly_RefusesEverythingElse(t *testing.T) {
	for _, line := range []string{
		"",
		"workout",
		"workout create --file w.json",
		"workout update some-id --file w.json",
		"workout delete some-id --force",
		"workout start",
		"routine create --file r.json",
		"routine update some-id --file r.json",
		"routine delete some-id",
		"routine builder",
		"folder create Name",
		"folder update 12 --title Name",
		"folder delete 12",
		"exercise create --title Name",
		"config init",
		"config set api-key value",
		// Not known to the suite at all.
		"workout export",
		// The command must come first: a leading flag could hide it.
		"-o json workout list",
		"-o workout list",
		"--quiet workout delete some-id",
		// Case and whitespace variants are not the command.
		"Workout list",
		// Flags are allowlisted too.
		"workout list --fix",
		"config show --show-secrets",
		"workout list -ojson",
		"workout list --",
		// A flag that needs a value must have one.
		"workout list --limit",
		// Extra positional arguments, such as a second command.
		"workout list delete some-id",
		"workout get some-id other-id",
	} {
		if err := CheckReadOnly(strings.Fields(line)); err == nil {
			t.Errorf("%q allowed, want refused", line)
		}
	}
}

// A refused command must never start: the guard sits in front of the process,
// not beside it.
func TestRunner_DoesNotStartARefusedCommand(t *testing.T) {
	dir := t.TempDir()
	marker := filepath.Join(dir, "started")
	bin := filepath.Join(dir, "hevycli")
	if err := os.WriteFile(bin, []byte("#!/bin/sh\ntouch '"+marker+"'\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	r := Runner{Bin: bin}

	if _, err := r.Run("workout", "delete", "some-id", "--force"); err == nil {
		t.Error("workout delete ran, want refused")
	}
	if _, err := os.Stat(marker); err == nil {
		t.Fatal("the binary was started for a refused command")
	}

	if _, err := r.Run("workout", "count"); err != nil {
		t.Fatalf("workout count: %v", err)
	}
	if _, err := os.Stat(marker); err != nil {
		t.Fatal("the binary was not started for an allowed command")
	}
}

// Every command of the binary is either run by the live suite or listed in
// NotRun with the reason. A new command fails here until someone decides.
func TestEveryCommandIsClassified(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "hevycli")
	if err := Build("..", bin); err != nil {
		t.Fatal(err)
	}
	leaves := leafCommands(t, bin, nil)
	if len(leaves) < len(ReadCommands) {
		t.Fatalf("found only %d commands in --help: %v", len(leaves), leaves)
	}
	found := map[string]bool{}
	for _, leaf := range leaves {
		found[leaf] = true
		_, read := ReadCommands[leaf]
		_, notRun := NotRun[leaf]
		if read == notRun {
			t.Errorf("%q: in ReadCommands %v, in NotRun %v; want exactly one", leaf, read, notRun)
		}
	}
	for name := range ReadCommands {
		if !found[name] {
			t.Errorf("ReadCommands lists %q, which the binary does not have", name)
		}
	}
}

var helpCommand = regexp.MustCompile(`(?m)^  ([a-z][a-z0-9-]*) `)

// leafCommands walks the "Available Commands" sections of --help, which never
// reach the API.
func leafCommands(t *testing.T, bin string, path []string) []string {
	t.Helper()
	cmd := exec.Command(bin, append(append([]string{}, path...), "--help")...)
	cmd.Env = []string{"HOME=" + t.TempDir()}
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("%v --help: %v", path, err)
	}
	_, section, ok := strings.Cut(string(out), "Available Commands:\n")
	if !ok {
		return []string{strings.Join(path, " ")}
	}
	section, _, _ = strings.Cut(section, "\n\n")
	var leaves []string
	for _, m := range helpCommand.FindAllStringSubmatch(section, -1) {
		if m[1] != "help" {
			leaves = append(leaves, leafCommands(t, bin, append(append([]string{}, path...), m[1]))...)
		}
	}
	return leaves
}
