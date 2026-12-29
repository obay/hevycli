// Package e2e holds the live, read-only test suite: it runs the read commands
// of a built hevycli against the real Hevy API and checks their output against
// what the API returns. See live_test.go for the suite and CONTRIBUTING.md for when
// to run it.
//
// This file is the guard. The real account is somebody's training history, so
// the suite can only start a command that is on the allowlist below.
package e2e

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// ReadCommand says which arguments the suite may give a read command.
type ReadCommand struct {
	Args  int      // number of positional arguments, exactly
	Flags []string // flags allowed besides -o; a trailing "=" means it takes a value
}

// ReadCommands is the allowlist: every command the suite may run. Add a command
// here only when it never sends anything but GET to the API.
var ReadCommands = map[string]ReadCommand{
	"workout list":    {Flags: []string{"--all", "--page=", "--limit=", "--since=", "--until="}},
	"workout get":     {Args: 1},
	"workout count":   {},
	"workout events":  {Flags: []string{"--since=", "--type=", "--page=", "--limit="}},
	"routine list":    {Flags: []string{"--all", "--page=", "--limit=", "--folder="}},
	"routine get":     {Args: 1},
	"folder list":     {Flags: []string{"--all", "--page=", "--limit="}},
	"folder get":      {Args: 1},
	"exercise list":   {Flags: []string{"--all", "--page=", "--limit="}},
	"exercise get":    {Args: 1},
	"exercise search": {Args: 1, Flags: []string{"--muscle=", "--equipment=", "--limit="}},
	"stats summary":   {Flags: []string{"--period="}},
	"stats progress":  {Args: 1, Flags: []string{"--metric=", "--period="}},
	"stats records":   {Flags: []string{"--exercise=", "--limit="}},
	"config show":     {}, // never --show-secrets
	"completion":      {Args: 1},
	"version":         {},
}

// NotRun lists the commands the suite never runs, and why.
var NotRun = map[string]string{
	"workout create":       "writes to the account",
	"workout update":       "writes to the account",
	"workout delete":       "writes to the account",
	"workout start":        "writes to the account",
	"routine create":       "writes to the account",
	"routine update":       "writes to the account",
	"routine delete":       "writes to the account",
	"routine builder":      "writes to the account",
	"folder create":        "writes to the account",
	"folder update":        "writes to the account",
	"folder delete":        "writes to the account",
	"exercise create":      "writes to the account",
	"exercise interactive": "reads only, but needs a terminal",
	"config init":          "writes the config file",
	"config set":           "writes the config file",
}

// CheckReadOnly returns an error unless args is an allowlisted read command
// with only allowlisted flags. The command must come first: "-o json workout
// list" is refused, because a leading flag could hide which command runs. The
// error names an argument by position, because its text can be account data.
func CheckReadOnly(args []string) error {
	name, rest, ok := splitCommand(args)
	if !ok {
		return fmt.Errorf("refused: %q does not start with an allowlisted read command", strings.Join(args[:min(2, len(args))], " "))
	}
	spec := ReadCommands[name]
	takesValue := map[string]bool{"-o": true}
	for _, f := range spec.Flags {
		flag, value := strings.CutSuffix(f, "=")
		takesValue[flag] = value
	}

	positional := 0
	for i := 0; i < len(rest); i++ {
		if !strings.HasPrefix(rest[i], "-") {
			positional++
			continue
		}
		flag, _, inline := strings.Cut(rest[i], "=")
		value, allowed := takesValue[flag]
		if !allowed || (inline && !value) {
			return fmt.Errorf("refused: argument %d after %q is not an allowlisted flag", i+1, name)
		}
		if value && !inline {
			i++
			if i == len(rest) {
				return fmt.Errorf("refused: %s needs a value", flag)
			}
		}
	}
	if positional != spec.Args {
		return fmt.Errorf("refused: %q takes %d argument(s), got %d", name, spec.Args, positional)
	}
	return nil
}

// splitCommand finds the allowlisted command that args starts with.
func splitCommand(args []string) (name string, rest []string, ok bool) {
	for n := 1; n <= 2 && n <= len(args); n++ {
		name = strings.Join(args[:n], " ")
		if _, ok := ReadCommands[name]; ok {
			return name, args[n:], true
		}
	}
	return "", nil, false
}

// Runner starts the hevycli binary. Run is the only way the suite starts it.
type Runner struct {
	Bin   string
	Env   []string
	Limit *rateLimit
}

// Result is what a finished command left behind.
type Result struct {
	Stdout, Stderr string
	ExitCode       int
}

// Run checks args against the allowlist and only then starts the binary. A
// non-zero exit is reported in Result, not as an error, except for a rate
// limit: Run waits that out and starts the command again. It also starts the
// command once more after a network failure. Stdin is empty, so a command that
// would prompt fails instead of waiting.
func (r Runner) Run(args ...string) (Result, error) {
	if err := CheckReadOnly(args); err != nil {
		return Result{}, err
	}
	var res Result
	err := r.Limit.do(func() (outcome, error) {
		var stdout, stderr bytes.Buffer
		cmd := exec.Command(r.Bin, args...)
		cmd.Env = r.Env
		cmd.Stdout, cmd.Stderr = &stdout, &stderr
		err := cmd.Run()
		var exit *exec.ExitError
		if err != nil && !errors.As(err, &exit) {
			return answered, err
		}
		res = Result{stdout.String(), stderr.String(), cmd.ProcessState.ExitCode()}
		switch res.ExitCode {
		case cliRateLimited:
			return limited, nil
		case cliNetworkError:
			return unreachable, nil
		}
		return answered, nil
	})
	if err != nil {
		return Result{}, err
	}
	return res, nil
}

// Build compiles the hevycli in the checkout at dir to the file bin.
func Build(dir, bin string) error {
	cmd := exec.Command("go", "build", "-C", dir, "-o", bin, ".")
	cmd.Env = os.Environ()
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("build %s: %v\n%s", dir, err, out)
	}
	return nil
}
