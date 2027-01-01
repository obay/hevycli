# hevycli

[![Go Version](https://img.shields.io/github/go-mod/go-version/obay/hevycli)](https://go.dev/) [![License](https://img.shields.io/github/license/obay/hevycli)](LICENSE) [![Release](https://img.shields.io/github/v/release/obay/hevycli)](https://github.com/obay/hevycli/releases/latest) [![CI](https://github.com/obay/hevycli/actions/workflows/ci.yaml/badge.svg)](https://github.com/obay/hevycli/actions/workflows/ci.yaml)

A command-line interface for the [Hevy](https://www.hevyapp.com/) fitness tracking platform, for AI agents, scripts and people.

| Field           | Value                                                                                                                                                                                               |
| --------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Identifier      | `github.com/obay/hevycli`                                                                                                                                                                           |
| Business owner  | The maintainer, [@obay](https://github.com/obay)                                                                                                                                                    |
| Technical owner | The maintainer, [@obay](https://github.com/obay)                                                                                                                                                    |
| Baseline        | xRepo repository baseline 1, with [exceptions](docs/policy/repository-policy.md#exceptions)                                                                                                         |
| State           | Active                                                                                                                                                                                              |
| Support         | Questions and ideas: [Discussions](https://github.com/obay/hevycli/discussions). Confirmed bugs: [Issues](https://github.com/obay/hevycli/issues). Security problems: [private report](SECURITY.md) |
| Last verified   | 2026-12-28                                                                                                                                                                                          |

## Purpose and boundaries

hevycli lets a program or a person read and write a Hevy account: workouts, routines, folders and exercises, and statistics calculated from them. It is the gateway for an AI agent, for example one that acts as a personal trainer.

It is **not** an interactive tool, a server or a copy of your data. It stores nothing except its settings, has no command that sends a raw API request, and cannot do what the Hevy API does not offer, such as deleting a workout.

**It depends on** the public [Hevy API](https://api.hevyapp.com/docs/), version `v1`, and nothing else at run time. **Others depend on** its commands, its JSON output, its [error codes](#error-codes) and its [exit codes](#exit-codes). [CHANGELOG.md](CHANGELOG.md) names every change to them. What of the API is covered is in the [API comparison](docs/api-parity.md).

## Features

- **Read and write** - View, create and update workouts and routines; view and create folders and custom exercises. The Hevy API cannot delete workouts, routines or folders, or rename folders; do that in the Hevy app
- **Analytics & Stats** - Track progress, view personal records, workout summaries
- **Multiple Output Formats** - JSON, table, and plain text for scripting
- **Shell Completion** - Bash, Zsh, Fish, and PowerShell support
- **AI-Agent Ready** - Structured output suitable for LLM consumption. No command asks a question or opens a screen, so none waits for a person

## Installation

### Homebrew (macOS/Linux)

```bash
brew install --cask obay/tap/hevycli
```

### Scoop (Windows)

```bash
scoop bucket add obay https://github.com/obay/scoop-bucket
scoop install hevycli
```

### Go Install

```bash
go install github.com/obay/hevycli@latest
```

### Binary Download

Download pre-built binaries from the [Releases](https://github.com/obay/hevycli/releases) page.

### Verify a download

Every release **after v0.4.2** carries what you need to check that its files were built by this repository's release workflow, from the tag, and not changed since. v0.4.2 and older have only the checksums.

| File                          | What it is                                                                                                  |
| ----------------------------- | ----------------------------------------------------------------------------------------------------------- |
| `checksums.txt`               | The SHA-256 checksum of every archive and inventory                                                         |
| `checksums.txt.sigstore.json` | The signature of `checksums.txt`, by [Cosign](https://docs.sigstore.dev/cosign/system_config/installation/) |
| `<archive>.sbom.json`         | The dependency inventory (SBOM) of the archive, in SPDX format: every library and the Go version            |

You need Cosign 3. Set the version and the archive you want:

```bash
version=1.0.0
archive=hevycli_${version}_linux_amd64.tar.gz
base=https://github.com/obay/hevycli/releases/download/v$version
curl -fsSLO "$base/$archive" -O "$base/checksums.txt" -O "$base/checksums.txt.sigstore.json"

cosign verify-blob checksums.txt \
  --bundle checksums.txt.sigstore.json \
  --certificate-identity "https://github.com/obay/hevycli/.github/workflows/release.yaml@refs/tags/v$version" \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com
shasum -a 256 --check --ignore-missing checksums.txt
```

It is in order when Cosign prints `Verified OK` and `shasum` prints `OK` after the name of the archive. If either fails, do not run the program, and [report it](SECURITY.md).

GitHub also keeps a provenance attestation, which names the commit and the workflow run that built the file. The [GitHub CLI](https://cli.github.com/), signed in to any GitHub account, checks it, and ends with exit code 0 when it is in order:

```bash
gh attestation verify "$archive" --repo obay/hevycli \
  --signer-workflow obay/hevycli/.github/workflows/release.yaml \
  --source-ref "refs/tags/v$version"
```

Homebrew and Scoop compare the checksum of the archive, but not the signature. `go install` builds from the source and checks it against the Go checksum database.

## Quick Start

1. Get your API key from [Hevy Developer Settings](https://hevy.com/settings?developer) (requires Hevy Pro)

2. Save it:

   ```bash
   hevycli config set api-key <key>
   ```

3. Start using hevycli:

   ```bash
   hevycli workout list          # List recent workouts
   hevycli stats summary         # View workout summary
   hevycli routine list          # List your routines
   ```

## Commands

### Workouts

```bash
hevycli workout list              # First page (10 most recent workouts)
hevycli workout list --all        # Every workout
hevycli workout list --since 2024-07-01 --until 2024-07-31  # Workouts in a date range
hevycli workout list --page 2 --limit 5  # One page
hevycli workout get <id>          # Get workout details
hevycli workout count             # Get total workout count
hevycli workout create --file w.json   # Create from JSON
hevycli workout update <id> --file w.json  # Update workout
hevycli workout update <id> --file - < w.json  # The same, from standard input
hevycli workout events --since 2025-01-01  # Changes (updates, deletes) since a date
hevycli workout events --all      # All changes in your history
hevycli workout events --page 2   # One page of changes
```

#### Listing and fetch modes

Every `list` command (`workout`, `routine`, `folder`, `exercise`) shows the first page (10 items) when run bare. To fetch more, choose one fetch mode. The modes cannot be combined with each other:

- `--all`: every item, all pages.
- `--page N --limit M`: one page. `--limit` is 1 to 10, or 1 to 100 for `exercise list`. Values outside the range are rejected, not clamped.
- `workout list --since DATE --until DATE`: every workout in a date range. `--since` and `--until` can be combined with each other.
- `routine list --folder ID`: every routine in a folder.

Caveats:

- `--since` and `--until` are `YYYY-MM-DD` in your local time zone: `--since` starts at local midnight, and `--until` includes the whole local day. An invalid date is an error.
- `--since` relies on the API returning workouts newest first, and stops paging after the first page that holds a workout older than the date.
- An empty result gives an empty list, for example `{"workouts": [], "count": 0}` in JSON output.
- `--until` alone pages through every workout; `--since` stops early.
- Fetching every page is not a consistent snapshot. An item added while paging can shift another onto the next page (it is returned once), and an item can be missed. Run the command again to check; this cannot be ruled out.
- If the number of pages changes while every page is fetched, for example because a workout saved in the app starts a new page, the fetch starts again once. If it changes again, the command fails and prints no list; run it again. `exercise search`, which stops at `--limit` matches, does the same for the pages it reads.

#### Updating a workout

The file for `workout update` must contain `is_private`, set to `true` or `false`, inside `workout`:

```json
{
  "workout": {
    "title": "Morning workout",
    "start_time": "2024-01-15T09:00:00Z",
    "end_time": "2024-01-15T10:30:00Z",
    "is_private": true,
    "exercises": [
      {
        "exercise_template_id": "D04AC939",
        "sets": [{ "type": "normal", "weight_kg": 100, "reps": 5 }]
      }
    ]
  }
}
```

Without it, or with `null`, the command stops with an error and sends nothing. The Hevy API makes a workout public when `is_private` is left out, and `workout get` cannot show the current setting because the API does not return it. If you build the file from `workout get <id> --output json`, put that output inside `workout` and add `is_private` there yourself. List every exercise and set the workout should have, not only the ones you change.

#### Workout events

`workout events` lists workout updates and deletions, newest first, for syncing a local copy. Choose exactly one way to fetch: `--since DATE`, `--all`, or `--page`/`--limit`. They cannot be combined.

Caveats:

- `--since DATE` means local midnight on that date.
- The table and plain output show local times. In plain output each time has its offset, such as `2026-12-24T18:00:00-08:00`. JSON output is in UTC.
- The Hevy API returns no events at all when `since` is omitted, although its spec says it defaults to 1970-01-01. hevycli works around this: `--all` and `--page`/`--limit` send `since=1970-01-01T00:00:00Z` explicitly. Keep this in mind if you call `GET /v1/workouts/events` directly.
- `--since` and `--all` fetch page after page. They are not a consistent snapshot: a workout changed while they run can be skipped. Running the same command again and comparing reduces such gaps.

### Routines

```bash
hevycli routine list              # First page of routines
hevycli routine list --all        # Every routine
hevycli routine list --folder 123 # Every routine in a folder
hevycli routine get <id>          # Get routine details
hevycli routine create --file r.json   # Create from JSON
hevycli routine update <id> --file r.json  # Update routine
hevycli routine update <id> --file - < r.json  # The same, from standard input
```

A workout or routine file can be what `get` prints with `-o json`, so an edited record goes straight back. `workout update` also needs `"is_private"` in it, which Hevy does not return. The record can also be inside an outer key, `{"workout": {...}}` or `{"routine": {...}}`. `exercise create` needs that key, `{"exercise": {...}}`.

### Exercises

```bash
hevycli exercise list             # First page of exercises
hevycli exercise list --all       # Every template
hevycli exercise list --custom    # Every custom exercise
hevycli exercise get <id>         # Get exercise details
hevycli exercise search "incline press"  # Search exercises
hevycli exercise search "press" --custom # Only custom exercises
hevycli exercise create --title "My Exercise" --type weight_reps --muscle chest
```

`exercise search` finds every exercise with all words of the query in its title, in any order: `incline press` also finds `Incline Bench Press (Dumbbell)`. Exercises with the whole query as it is written come first. Search before you create an exercise, because the Hevy API cannot delete one.

### Folders

```bash
hevycli folder list               # First page of folders
hevycli folder list --all         # Every folder
hevycli folder get <id>           # Get folder details
hevycli folder create "Name"      # Create new folder
```

### Analytics

```bash
hevycli stats summary             # Monthly workout summary
hevycli stats summary --period week    # Weekly summary
hevycli stats summary --period year    # Yearly summary
hevycli stats progress "Bench Press"   # Track exercise progress
hevycli stats progress "Squat" --metric 1rm  # Estimated 1RM over time
hevycli stats records             # View personal records
hevycli stats records --exercise "Bench"  # Filter by exercise
```

Every `stats` command fetches your whole workout history first. A workout saved in the app meanwhile never makes another one count twice, but one deleted meanwhile can make another one go missing. If the number of pages changes during the fetch, it starts again once; if it changes again, the command fails and prints no numbers, so run it again.

### Configuration

```bash
hevycli config show               # Display current config
hevycli config show -o json       # The same, as JSON
hevycli config set api-key <key>  # Set API key ("" removes it)
hevycli config set base-url <url> # Set API address ("" for the default)
hevycli config show --config other.yaml  # Use another config file
```

### Shell Completion

```bash
# Bash
hevycli completion bash > /etc/bash_completion.d/hevycli

# Zsh
hevycli completion zsh > "${fpath[1]}/_hevycli"

# Fish
hevycli completion fish > ~/.config/fish/completions/hevycli.fish

# PowerShell
hevycli completion powershell > hevycli.ps1
```

## Output Formats

### Table (default)

```bash
hevycli workout list
```

### JSON (for scripting/AI agents)

```bash
hevycli workout list --output json
```

The times of workouts, routines and folders are in UTC. A field that has no value is left out.

### Next steps

Lists, creates and errors end with the commands that can follow. They repeat the `-o`, `--config` and filter flags that you gave:

- In JSON they are the last field, `help`, a list of commands such as `hevycli workout get <workout-id> -o json`.
- In the table view they are the lines under `Next:`, after a create or an error. Lists do not have them there.
- `--quiet` leaves them out, except of errors. `--output plain` never has any.

### Plain (pipe-delimited)

```bash
hevycli workout list --output plain
```

## Configuration

Configuration file location: `~/.hevycli/config.yaml`. To use another file, pass `--config <file>` to any command. The file is read as YAML, whatever its extension. It can be a pipe, such as `--config <(op inject -i config.tpl.yaml)`, which keeps the API key out of files on disk. `config set` refuses a pipe, because nothing can be saved in it. It must exist, except for `config set`, which creates it. `config set` leaves a file unchanged, with an error, if it holds settings that hevycli does not know or more than one YAML document. An empty value, such as `--config "$UNSET"`, is an error.

```yaml
api:
  key: "your-api-key"
  base_url: https://api.hevyapp.com/v1 # the default; see the warning below

display:
  output_format: table # table, json, plain
  color: true
  units: metric # metric, imperial
```

**hevycli sends your API key to the address in `api.base_url` or `HEVYCLI_API_BASE_URL`.** Leave it at the default unless you run a proxy or a test server that you trust with the key. If that address redirects to another host, or from `https` to `http`, hevycli stops with `REDIRECTED` and does not send the key on. An empty `api.base_url` means the default. An empty `HEVYCLI_API_BASE_URL` is ignored, so the address in the config file still applies.

The address must start with `http://` or `https://`, name a host, and have no spaces, `?` or `#`. With any other value, commands that call the API stop before they send anything, with an error that names the variable or file. To correct the file, run `hevycli config set base-url <url>`, or `hevycli config set base-url ""` for the default.

### Environment Variables

```bash
HEVYCLI_API_KEY=your-key
HEVYCLI_API_BASE_URL=https://api.hevyapp.com/v1  # receives your API key
HEVYCLI_OUTPUT_FORMAT=json
HEVYCLI_UNITS=imperial
HEVYCLI_NO_COLOR=true
```

The output format must be `json`, `table` or `plain`, in lower case. With any other value in `HEVYCLI_OUTPUT_FORMAT` or the config file, commands stop with an error that names the variable or file, unless you pass a valid `--output`. To correct the file, run `hevycli config set default-output table`.

Environment variables override the config file, including a file passed with `--config`. If `HEVYCLI_API_KEY` is set, that key is used, not the one in the file. `config set` never saves the values of these variables to the file.

## AI Agent Integration

hevycli is designed for AI agent consumption. Set the format once, and let the agent read the help of every command in one call:

```bash
export HEVYCLI_OUTPUT_FORMAT=json
hevycli --json-help                 # the list of commands, then each with its flags, input fields, limits and examples
hevycli workout create --json-help  # one command, or a group such as workout
```

```bash
# Fetch workout history as structured JSON
hevycli workout list --since 2024-12-01 --output json  # every workout since local midnight of the date

# Analyze exercise progress
hevycli stats progress "Bench Press" --output json

# Create workouts programmatically
hevycli workout create --file /tmp/workout.json --output json
```

### Exit Codes

| Code | Meaning                  |
| ---- | ------------------------ |
| 0    | Success                  |
| 1    | General error            |
| 3    | API authentication error |
| 4    | API rate limit exceeded  |
| 5    | Network error            |
| 6    | Resource not found       |

A read that gets no answer within 10 seconds, or whose connection fails, is sent once more. If the second try fails too, the command stops with exit code 5, at most 30 seconds after the request started. A create or update is never sent twice: after exit code 5, a `DECODE_ERROR` or an `API_ERROR` with a 5xx status, it may have been saved all the same. The error's `details` then say so and name the command to check with before you run it again. An exit code 5 without them means that the create or update was never sent. A create or update that is answered with a redirect which would drop its content (301, 302 or 303) stops with `REDIRECTED`: it is not sent on, and the message names both addresses. So does any command whose redirect leads to another host, or from `https` to `http`, because the API key would go there too.

### Error Codes

With `--output json`, a failure is reported as `{"error": {"code": ..., "message": ..., "details": ..., "status": ..., "timestamp": ...}, "help": [...]}`. `help` lists the commands to run next. `message` says what failed and why. `details` adds to it, such as how to fix the problem, and is left out when there is nothing to add. `status` is the HTTP status of the answer, when Hevy answered with an error or a redirect. The `code` is one of:

| Code              | Exit code | Meaning                                                                                |
| ----------------- | --------- | -------------------------------------------------------------------------------------- |
| `INVALID_API_KEY` | 3         | The API key is missing, invalid or expired                                             |
| `FORBIDDEN`       | 1         | Not allowed: no Hevy Pro, or a free account's limit is reached                         |
| `NOT_FOUND`       | 6         | The resource does not exist                                                            |
| `RATE_LIMITED`    | 4         | Too many requests; wait up to 5 minutes, or up to 24 hours for new workouts and images |
| `API_ERROR`       | 1         | The API returned another error status                                                  |
| `NETWORK_ERROR`   | 5         | The request could not be sent or its response could not be read                        |
| `DECODE_ERROR`    | 1         | The response was received but did not match the expected format                        |
| `REDIRECTED`      | 1         | The API address redirects, and hevycli did not follow it                               |
| `INVALID_INPUT`   | 1         | An argument, flag, value or input file is missing or not valid                         |
| `GENERAL_ERROR`   | 1         | Any other failure; the message says what went wrong                                    |

## Development

[CONTRIBUTING.md](CONTRIBUTING.md) says how to make a change, and [onboarding](docs/onboarding.md) leads there from a clean machine.

### Build, test and check

These run from a clean checkout. All but `make e2e-live` work without a Hevy account.

```bash
git clone https://github.com/obay/hevycli.git
cd hevycli
make build
```

| Command         | Does                                                                                                  | Successful result                                           |
| --------------- | ----------------------------------------------------------------------------------------------------- | ----------------------------------------------------------- |
| `make build`    | Builds the program                                                                                    | The file `hevycli`                                          |
| `make test`     | Runs all tests, and those of the commands again with colour forced on and with `axi` in place of JSON | `ok` for every package that has tests                       |
| `make lint`     | Runs the linter                                                                                       | `0 issues.`                                                 |
| `make scan`     | Looks for secrets in the branch's commits and for known vulnerabilities                               | `no leaks found` and `No vulnerabilities found.`            |
| `make package`  | Builds unsigned archives and SBOMs. Needs [GoReleaser][goreleaser] and [Syft][syft]                   | Archives, SBOMs and `checksums.txt` in `dist/`              |
| `make smoke`    | Checks these archives and starts the program from the one for this machine                            | `smoke: hevycli_… is in order`                              |
| `make version`  | Prints the version, derived from the Git tag                                                          | Such as `0.4.2`, or `0.4.2-3-g2d8d2e8` after 3 more commits |
| `make docs`     | Checks the documents. Needs Node.js                                                                   | `0 issues`, and last `mermaidcheck: … diagrams parse`       |
| `make e2e-live` | Compares hevycli with the real Hevy API, [only reading][live]                                         | `PASS`                                                      |

[goreleaser]: https://goreleaser.com/install/
[syft]: https://github.com/anchore/syft#installation
[live]: CONTRIBUTING.md#live-read-only-tests

### Repository map

| Path        | Holds                                                         |
| ----------- | ------------------------------------------------------------- |
| `cmd/`      | The commands                                                  |
| `internal/` | API client, configuration, output and what the commands share |
| `e2e/`      | The live, read-only tests                                     |
| `scripts/`  | Checks and release helpers                                    |
| `docs/`     | Everything listed below                                       |

Nothing is vendored or generated, except `go.sum`. `dist/` and the file `hevycli` are build output and not in Git.

### Documents

- [Architecture](docs/architecture.md), [runbook](docs/runbook.md) and [onboarding](docs/onboarding.md)
- [Build plan](docs/plan.md): what gets built next
- [Requirements](docs/prd/README.md), [designs](docs/tdd/README.md) and [decisions](docs/adr/README.md)
- [Repository policy](docs/policy/repository-policy.md): what is enforced, and what is not
- [Attestations](docs/policy/attestations.md): when the owner last said that the documents are true
- [AGENTS.md](AGENTS.md): facts for automated contributors

### Release

A pushed version tag such as `v1.0.0` makes GoReleaser build and sign the archives, publish the GitHub release, and update the Homebrew tap and the Scoop bucket. Nothing is deployed anywhere: users install the new version. The steps are in [CONTRIBUTING.md](CONTRIBUTING.md#release), and checking or undoing a release is in the [runbook](docs/runbook.md#release-verification).

### Major technology versions

| Technology                                                     | Version                                    | Support, checked 2026-12-28                                                 | Action                                                                        |
| -------------------------------------------------------------- | ------------------------------------------ | --------------------------------------------------------------------------- | ----------------------------------------------------------------------------- |
| Go                                                             | 1.24 or later to build; CI uses the latest | Go supports its two newest versions, now 1.27 and 1.26. Releases use 1.27.5 | Before each release: update `.go-version`                                     |
| [Cobra](https://github.com/spf13/cobra), commands              | 1.8.1                                      | 1.10.2 is available. Support for 1.8 is not known                           | None planned                                                                  |
| [Viper](https://github.com/spf13/viper), configuration         | 1.19.0                                     | 1.21.0 is available. Support for 1.19 is not known                          | None planned                                                                  |
| [Resty](https://github.com/go-resty/resty), HTTP               | 2.16.2                                     | 2.17.2 is available. Support for 2.16 is not known                          | None planned                                                                  |
| [Lip Gloss](https://github.com/charmbracelet/lipgloss), tables | 1.1.0                                      | Deprecated by its authors in favour of `charm.land/lipgloss/v2`             | HEV-660: move to v2, or record why not. Owner: the maintainer, due 2027-01-29 |
| GoReleaser                                                     | 2.20.7 for releases                        | Current                                                                     | None                                                                          |
| Syft and Cosign, inventory and signature                       | 1.58.0 and 3.1.7 for releases              | Current                                                                     | None                                                                          |

`go.mod` has every dependency. `make scan` found no known vulnerability in the code that hevycli uses.

### Known constraints

- The Hevy API needs a Hevy Pro subscription and [limits requests](docs/api-parity.md).
- The API cannot delete workouts, routines, folders or exercises, so a wrong write has to be removed in the app.
- The macOS and Windows programs have no Apple or Microsoft signature, so these systems may warn about a program downloaded by hand. The [signature of the release](#verify-a-download) does not change that.

**Open item,** which the repository cannot answer for itself. The maintainer owns it:

- A second owner or an owning group: there is none, which the maintainer accepted until 2027-03-31. See exception E2 in the [repository policy](docs/policy/repository-policy.md#exceptions).

## Requirements

- Hevy Pro subscription (for API access)
- API key from [Hevy Developer Settings](https://hevy.com/settings?developer)

## License

MIT License - see [LICENSE](LICENSE) for details.

## Related

- [Hevy App](https://www.hevyapp.com/) - The official Hevy mobile app
- [Hevy API Docs](https://api.hevyapp.com/docs/) - Official API documentation
