# Onboarding

From a clean machine to a first pull request. Each step says what success looks like. A step that does not work is a defect in this document: please open an issue.

## 1. Access

| Access                  | Needed for                       | From                                                                                   | Lead time                         |
| ----------------------- | -------------------------------- | -------------------------------------------------------------------------------------- | --------------------------------- |
| A GitHub account        | Opening a pull request           | GitHub                                                                                 | None                              |
| A Hevy Pro account, key | Only the live tests, or real use | [Hevy's developer settings](https://hevy.com/settings?developer), for your own account | None once you have a subscription |
| Write access            | Merging and releasing            | The maintainer                                                                         | Not needed to contribute          |

Steps 2 to 7 need no Hevy account.

## 2. Install the tools

| Tool       | Version                                          | Check                  |
| ---------- | ------------------------------------------------ | ---------------------- |
| Git        | Any current one                                  | `git --version`        |
| Go         | At least the one in `go.mod`; CI uses the latest | `go version`           |
| Make       | Any                                              | `make --version`       |
| Node.js    | The latest 22, 24 or 26, for `make docs`         | `node --version`       |
| GoReleaser | 2.x, only for `make package` and `make smoke`    | `goreleaser --version` |
| Syft       | 1.x, only for `make package`                     | `syft --version`       |

On macOS with Homebrew:

```bash
brew install go node goreleaser syft
```

On Ubuntu, take Go and Node.js from snap. The ones that `apt` installs on Ubuntu 24.04 are too old: `make docs` fails with Node.js 18.

```bash
sudo apt-get update
sudo apt-get install -y git make gcc
sudo snap install go --classic
sudo snap install node --classic
sudo snap install goreleaser --classic
sudo snap install syft --classic
```

`make test` uses Go's race detector, which needs a C compiler: Xcode's command line tools on macOS, `gcc` on Linux. The Makefile has not been tried on Windows.

`make package` builds with the Go version in `.go-version`, as a release does. Go downloads that version by itself when you have another one.

## 3. Get the code

Outside contributors fork the repository first and clone their fork.

```bash
git clone https://github.com/obay/hevycli.git
cd hevycli
git switch -c first-change
```

## 4. Configuration

None. Building and testing need no settings, and the tests use a home directory of their own.

## 5. Build, test, run

```bash
make build
./hevycli version
make test
make lint
make scan
make docs
```

| Command             | Expected                                                                                              |
| ------------------- | ----------------------------------------------------------------------------------------------------- |
| `make build`        | A file `hevycli`                                                                                      |
| `./hevycli version` | `hevycli`, then the last tag, the number of commits since, and the commit                             |
| `make test`         | `ok` or `no test files` for every package, twice for those in `cmd` and a third time for `cmd` itself |
| `make lint`         | `0 issues.`                                                                                           |
| `make scan`         | `no leaks found`, then `No vulnerabilities found.`                                                    |
| `make docs`         | `0 issues in 0 files`, `required files, links and template markers are in order`, `diagrams parse`    |

The first run downloads the dependencies and the tools.

## 6. Make one safe change

`TestFormatWeight` in `internal/output/units_test.go` checks 100 kg, but no weight with a fraction. Add this line to its `tests`, next to the similar ones:

```go
{name: "imperial, light", kg: ptr(2.5), units: "imperial", want: "5.5 lbs"},
```

`ptr` does not exist yet, so add it below the test, and run the test:

```go
func ptr(f float64) *float64 { return &f }
```

```bash
go test ./internal/output
```

It prints `ok`. Change `5.5` to `5.6` and run it again to see the test fail, then change it back. If somebody has already added this case, take another weight.

This is practice. For a pull request, take an [open issue](https://github.com/obay/hevycli/issues) and follow [CONTRIBUTING.md](../CONTRIBUTING.md).

## 7. Common failures

| Symptom                                    | Cause                                          | Fix                                                |
| ------------------------------------------ | ---------------------------------------------- | -------------------------------------------------- |
| `goreleaser: No such file or directory`    | GoReleaser is missing; only packaging needs it | Install it, or leave out `make package`            |
| `exec: "syft": executable file not found`  | Syft is missing; only packaging needs it       | Install it, or leave out `make package`            |
| `make smoke` cannot enter `dist`           | There are no packages yet                      | Run `make package` first                           |
| `SyntaxError` from `make docs`             | Node.js is older than 22                       | Install a newer one, as in step 2                  |
| `Code style issues found` from `make docs` | A Markdown file is not formatted               | Run the format command in [CONTRIBUTING.md][style] |
| `does not parse` from `make docs`          | A Mermaid diagram has an error                 | Put quotes around labels with brackets or colons   |
| `leaks found` from `make scan`             | A commit holds something that looks like a key | See [Dependencies and security][security]          |
| `make e2e-live` skips and tests nothing    | `HEVYCLI_API_KEY` is not set                   | Nothing: you only need it for changes to API calls |

[style]: ../CONTRIBUTING.md#style
[security]: ../CONTRIBUTING.md#dependencies-and-security

## 8. Clean up

This throws away the practice change of step 6, then the branch:

```bash
git restore internal/output/units_test.go
git switch main
git branch -D first-change
git status --short
```

The last command prints nothing.

## 9. What to read next

- [Architecture](architecture.md)
- [Build plan](plan.md)
- [Decision index](adr/README.md)
- [Runbook](runbook.md)

## Verification

- **2026-12-30:** an AI session of the maintainer followed steps 2 to 8 word for word on a new Ubuntu 24.04 machine that had none of the maintainer's setup or credentials. The first pass found three defects. They are corrected here, and three more new machines then passed every step, the last one at commit `397a30c`. The review decided that this does not meet the control, because the session knew the repository: see exception E6 in the [repository policy](policy/repository-policy.md#exceptions). The [evidence](policy/evidence/2026-12-30-onboarding-and-rollback.md#onboarding) says what was run.
- **2026-12-28:** a session ran steps 3 to 7 in a fresh clone on macOS, on a machine that already had the tools.

**Not tried:** the macOS commands of step 2 on a clean machine, a fork, and a run by a person who does not know the repository.
