# Changelog

Changes that people and scripts using hevycli need to know about. The generated list of commits for each release is on the [Releases](https://github.com/obay/hevycli/releases) page.

## Unreleased

Planned for v0.4.0.

### Breaking changes

- **`workout update` needs `is_private`.** The JSON file must set `is_private` to `true` or `false` inside `workout`. Without it the command stops with an error and sends nothing. Before, hevycli never sent the setting, so the Hevy API made every updated workout public. Add the setting to your existing update files.
- **Commands the Hevy API never supported are removed:** `workout delete`, `routine delete`, `folder delete` and `folder update`. Using one now gives an error. Delete workouts, routines and folders, and rename folders, in the Hevy app.
- **Failures have their own exit codes.** hevycli exits with 3 for an authentication error, 4 for a rate limit, 5 for a network error and 6 for a resource that was not found. Before, all of these exited with 1. Other failures still exit with 1. That includes a missing API key, a 403 (no Hevy Pro subscription), and `folder get` or `exercise get` when the item is not found. Scripts that check for exit code 1 should check for any non-zero code. Exit codes 2 and 7, which were documented but never returned, are gone from the documentation. With `--output json`, API and network errors now also carry `error.code`.
- **List commands reject mixed fetch flags.** `--all`, `--page`/`--limit`, `--since`/`--until` and `--folder` can no longer be combined with each other, on the commands that have them. `--page` still works with `--limit`, and `--since` with `--until`.
- **`workout events` has new fetch rules.** `--since` can no longer be combined with `--page` or `--limit`, and it now fetches every page instead of one. `--all` is new, and `--page`/`--limit` now work without `--since`. One of these is required; before, `--since` always was.
- **An out-of-range `--limit` or `--page` is an error in the list commands and `workout events`.** `--limit` accepts 1 to 10, or 1 to 100 for `exercise list`, and `--page` starts at 1. Before, the list commands quietly reduced a larger limit to 10, and `workout events` sent it to the API unchanged. To get more than one page, use `--all`, or `--since` or `--folder` where the command has them.
- **`exercise search --limit` must be 1 or more.** Zero or a negative number is now an error. Before, the command printed "No exercises found" and exited with 0. There is no upper limit.
- **An invalid `--since` or `--until` date is an error.** Before, `workout list` ignored it and listed workouts without that filter. Dates are written `YYYY-MM-DD`.
- **The configured API address is used.** `api.base_url` in the config file and `HEVYCLI_API_BASE_URL` were ignored and now take effect. hevycli sends your API key to that address, so check the setting before you upgrade.
- **`--config` is used by every command.** Before, it was ignored, and hevycli always read the default config file. A script that passes `--config` now uses the API key, and so the Hevy account, in that file, unless `HEVYCLI_API_KEY` is set. The file is read as YAML whatever its extension; JSON also works, TOML does not. `config init`, `config set` and `config show` work on that file too.
- **`config set` no longer replaces a config file it cannot read.** It stops with an error. Before, it replaced the file with default settings, which lost the API key. `config init` asks before it replaces such a file.

### Other changes scripts may notice

- **Dates in table and plain output are in local time.** Before, they were in UTC, so a workout can now show a different date. In Vancouver, a workout on the evening of 2026-12-22 was listed as 2026-12-23. Timestamps in JSON output stay in UTC, and `--since` and `--until` still mean UTC days.
- **`stats` commands group workouts by local day,** in JSON output too. Before, they used UTC days, so dates, streaks and totals near midnight can change.
- **The current streak counts from yesterday when you have not trained today.** Before, `stats summary` showed 0 until that day's workout. This also changes `current_streak_days` in JSON.
- **`workout events` returns events.** Before, it always reported none.
- **Date and folder filters search everything.** `workout list --since`/`--until` and `routine list --folder` now cover all pages. Before, they filtered only the page that was fetched, 10 items by default, and could leave out matches.
- **Folder IDs are numbers in JSON output,** as in the Hevy API. Before, hevycli expected text and failed to read folders and routines that are in a folder.
