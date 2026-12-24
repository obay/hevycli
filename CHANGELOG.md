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
- **`stats records --limit` must be 1 or more.** Zero or a negative number is now an error. Before, zero printed no records and exited with 0, and a negative number crashed the command. There is no upper limit.
- **An invalid `--since` or `--until` date is an error.** Before, `workout list` ignored it and listed workouts without that filter. Dates are written `YYYY-MM-DD`.
- **Filters that can never match are errors.** This applies to `workout list` with a `--since` date after the `--until` date, and to `workout events --type` with a value other than `updated` or `deleted`. Before, both returned nothing and exited with 0.
- **An unknown subcommand is an error.** `hevycli workout bogus`, for example, now exits with 1. Before, it printed the help for `workout` and exited with 0, so a script could take a typo for a success.
- **An unknown `--output` value is an error.** `-o` and `--output` accept only `json`, `table` and `plain`, in lower case. Any other value, such as `xml` or `JSON`, now stops the command with exit code 1. Before, hevycli printed a table and exited with 0.
- **The configured API address is used.** `api.base_url` in the config file and `HEVYCLI_API_BASE_URL` were ignored and now take effect. hevycli sends your API key to that address, so check the setting before you upgrade.
- **`--config` is used by every command.** Before, it was ignored, and hevycli always read the default config file. A script that passes `--config` now uses the API key, and so the Hevy account, in that file, unless `HEVYCLI_API_KEY` is set. The file is read as YAML whatever its extension; JSON also works, TOML does not. `config init`, `config set` and `config show` work on that file too.
- **Without `HOME`, no config file is read from the current directory.** Some services and containers run with `HOME` not set. There, hevycli used `.hevycli/config.yaml` in the current directory. Now it ignores that file, so commands that need the API key stop with "API key not configured", and `config set` stops with an error. Set `HOME`, pass `--config` with the path of the file, or set `HEVYCLI_API_KEY`.
- **`config.yaml` is the only default config file.** Before, hevycli also read a `config.json`, `config.yml`, `config.toml` or similar file in `~/.hevycli`, and some of them won over `config.yaml`, so `config set` reported success but changed nothing. Now those files are ignored. If your API key is in one of them, move the settings to `~/.hevycli/config.yaml`, or pass the file with `--config` (YAML and JSON work, TOML does not).
- **`config set` no longer replaces a config file it cannot read.** It stops with an error, before it asks for a setting or value. Before, it replaced the file with default settings, which lost the API key. `config init` asks before it replaces such a file.

### Other changes scripts may notice

- **Dates in lists and details are in local time.** This covers the table and plain output of the `list` and `get` commands, and the table of `workout events`. Before, they were in UTC, so a workout can now show a different date. In Vancouver, a workout on the evening of 2026-12-22 was listed as 2026-12-23. Timestamps in JSON output and in `workout events --output plain` stay in UTC, as do the start and end times that `workout create` and `workout update` print. `--since` and `--until` still mean UTC days.
- **`stats` commands group workouts by local day,** in JSON output too. Before, they used UTC days, so dates, streaks and totals near midnight can change.
- **The current streak counts from yesterday when you have not trained today.** Before, `stats summary` showed 0 until that day's workout. This also changes `current_streak_days` in JSON.
- **`stats summary` counts streaks past the period.** Before, a streak was cut off at the start of `--period`, so with `--period week` it never showed more than about a week. Now `current_streak_days` counts the whole streak, and `longest_streak_days` is the longest streak with at least one day in the period, counted in full.
- **`workout events` returns events.** Before, it always reported none.
- **Date and folder filters search everything.** `workout list --since`/`--until` and `routine list --folder` now cover all pages. Before, they filtered only the page that was fetched, 10 items by default, and could leave out matches.
- **Folder IDs are numbers in JSON output,** as in the Hevy API. Before, hevycli expected text and failed to read folders and routines that are in a folder.
- **Empty result lists in JSON output are `[]` instead of `null`.** Before, some commands printed `null` when nothing matched, such as `"workouts": null` from `workout list --since`, `"exercise_templates": null` from `exercise search` and `"most_frequent": null` from `stats summary`.
- **`stats records` prints JSON when nothing matches.** With JSON output it now prints an empty `personal_records` list. Before, it printed the sentence "No personal records found." instead of JSON. Scripts that look for that sentence should check for an empty list. Table and plain output still print the sentence.
- **A missing argument prints only the error.** Before, a command run without a required argument outside a terminal also printed its help on standard output, even with `--output json`. The exit code is still 1.
- **Saving settings makes the config file private.** `config init` and `config set` now set an existing config file to be readable and writable only by its owner (mode 0600), because it holds the API key. Before, an existing file kept its permissions. If another user account reads that file, give that account its own config file or `HEVYCLI_API_KEY`.
- **`exercise interactive` fails when the exercises cannot be loaded.** After you leave the screen, it now prints the error and exits with a non-zero code. Before, it printed nothing and exited with 0.
