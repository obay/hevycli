# hevycli

[![Go Version](https://img.shields.io/github/go-mod/go-version/obay/hevycli)](https://go.dev/) [![License](https://img.shields.io/github/license/obay/hevycli)](LICENSE) [![Release](https://img.shields.io/github/v/release/obay/hevycli)](https://github.com/obay/hevycli/releases/latest) [![CI](https://github.com/obay/hevycli/actions/workflows/ci.yaml/badge.svg)](https://github.com/obay/hevycli/actions/workflows/ci.yaml)

A powerful command-line interface for the [Hevy](https://www.hevyapp.com/) fitness tracking platform.

## Features

- **Read and write** - View, create and update workouts and routines; view and create folders and custom exercises. The Hevy API cannot delete workouts, routines or folders, or rename folders; do that in the Hevy app
- **Analytics & Stats** - Track progress, view personal records, workout summaries
- **Interactive TUI** - Terminal UI for workout sessions, exercise search, routine builder
- **Multiple Output Formats** - JSON, table, and plain text for scripting
- **Shell Completion** - Bash, Zsh, Fish, and PowerShell support
- **AI-Agent Ready** - Structured output suitable for LLM consumption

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

## Quick Start

1. Get your API key from [Hevy Developer Settings](https://hevy.com/settings?developer) (requires Hevy Pro)

2. Initialize configuration:

   ```bash
   hevycli config init
   ```

3. Start using hevycli:

   ```bash
   hevycli workout list          # List recent workouts
   hevycli stats summary         # View workout summary
   hevycli routine builder       # Create routine interactively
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
hevycli workout start             # Start interactive session
hevycli workout events --since 2025-01-01  # Changes (updates, deletes) since a date
hevycli workout events --all      # All changes in your history
hevycli workout events --page 2   # One page of changes
```

#### Listing and fetch modes

Every `list` command (`workout`, `routine`, `folder`, `exercise`) shows the first page (10 items) when run bare, except that in a terminal a bare `exercise list` opens an interactive table (see the caveats). To fetch more, choose one fetch mode. The modes cannot be combined with each other:

- `--all`: every item, all pages.
- `--page N --limit M`: one page. `--limit` is 1 to 10, or 1 to 100 for `exercise list`. Values outside the range are rejected, not clamped.
- `workout list --since DATE --until DATE`: every workout in a date range. `--since` and `--until` can be combined with each other.
- `routine list --folder ID`: every routine in a folder.

Caveats:

- `--since` and `--until` are `YYYY-MM-DD` at midnight UTC, not midnight in your time zone. `--until` includes the whole day. An invalid date is an error.
- `--since` relies on the API returning workouts newest first, and stops paging after the first page that holds a workout older than the date.
- In a terminal, a bare `exercise list` opens an interactive table. With `-o json`, config `output_format: json`, `HEVYCLI_OUTPUT_FORMAT=json`, any of `--all`/`--page`/`--limit`, or no terminal, it prints the first page or the chosen mode.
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

- `--since DATE` means midnight UTC on that date, not midnight in your time zone. West of UTC (for example US Pacific) it also returns changes from the previous local evening; east of UTC it misses changes from the first hours of that local day. For an exact local day, pass the day before and drop events older than your local midnight.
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
hevycli routine builder           # Interactive routine builder
```

### Exercises

```bash
hevycli exercise list             # Interactive table (terminal) or first page
hevycli exercise list --all       # Every template
hevycli exercise get <id>         # Get exercise details
hevycli exercise search "bench"   # Search exercises
hevycli exercise create --title "My Exercise" --type weight_reps --muscle chest
hevycli exercise interactive      # Interactive exercise browser
```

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
hevycli config init               # Interactive setup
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

The times of workouts, routines and folders are in UTC. A time that Hevy did not send is left out.

### Plain (pipe-delimited)

```bash
hevycli workout list --output plain
```

## Configuration

Configuration file location: `~/.hevycli/config.yaml`. To use another file, pass `--config <file>` to any command. The file is read as YAML, whatever its extension. It can be a pipe, such as `--config <(op inject -i config.tpl.yaml)`, which keeps the API key out of files on disk. `config init` and `config set` refuse a pipe, because nothing can be saved in it. It must exist, except for `config init` and `config set`, which create it. `config init` asks before it replaces an existing file. `config set` leaves a file unchanged, with an error, if it holds settings that hevycli does not know or more than one YAML document. An empty value, such as `--config "$UNSET"`, is an error.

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

Environment variables override the config file, including a file passed with `--config`. If `HEVYCLI_API_KEY` is set, that key is used, not the one in the file. `config set` and `config init` never save the values of these variables to the file.

## AI Agent Integration

hevycli is designed for AI agent consumption:

```bash
# Fetch workout history as structured JSON
hevycli workout list --since 2024-12-01 --output json  # every workout since the date (UTC)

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

With `--output json`, a failure is reported as `{"error": {"code": ..., "message": ..., "details": ..., "timestamp": ...}}`. `message` says what failed and why. `details` adds to it, such as how to fix the problem, and is left out when there is nothing to add. The `code` is one of:

| Code              | Exit code | Meaning                                                         |
| ----------------- | --------- | --------------------------------------------------------------- |
| `INVALID_API_KEY` | 3         | The API key is missing, invalid or expired                      |
| `FORBIDDEN`       | 1         | Not allowed: no Hevy Pro, or a free account's limit is reached  |
| `NOT_FOUND`       | 6         | The resource does not exist                                     |
| `RATE_LIMITED`    | 4         | Too many requests; try again later                              |
| `API_ERROR`       | 1         | The API returned another error status                           |
| `NETWORK_ERROR`   | 5         | The request could not be sent or its response could not be read |
| `DECODE_ERROR`    | 1         | The response was received but did not match the expected format |
| `REDIRECTED`      | 1         | The API address redirects, and hevycli did not follow it        |
| `INVALID_INPUT`   | 1         | An argument, flag, value or input file is missing or not valid  |
| `GENERAL_ERROR`   | 1         | Any other failure; the message says what went wrong             |

## Development

### Build from Source

```bash
git clone https://github.com/obay/hevycli.git
cd hevycli
go build -o hevycli .
```

### Run Tests

```bash
go test ./...
```

### Release

Releases are automated via GoReleaser on version tags. The tagged commit needs a section for the version in `CHANGELOG.md`, with the tag as its heading, such as `## v1.0.0`. The Release workflow puts that section above the commit list of the GitHub release, and stops before it publishes anything if the section is missing or empty.

```bash
git tag v1.0.0
git push origin v1.0.0
```

## Requirements

- Hevy Pro subscription (for API access)
- API key from [Hevy Developer Settings](https://hevy.com/settings?developer)

## License

MIT License - see [LICENSE](LICENSE) for details.

## Related

- [Hevy App](https://www.hevyapp.com/) - The official Hevy mobile app
- [Hevy API Docs](https://api.hevyapp.com/docs/) - Official API documentation
