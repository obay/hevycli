# Changelog

Changes that people and scripts using hevycli need to know about. The generated list of commits for each release is on the [Releases](https://github.com/obay/hevycli/releases) page.

## Unreleased

Planned for v0.4.0.

### Breaking changes

- **`workout update` needs `is_private`.** The JSON file must set `is_private` to `true` or `false` inside `workout`. Without it the command stops with an error and sends nothing. Before, hevycli never sent the setting, so the Hevy API made every updated workout public. Add the setting to your existing update files.
- **Commands the Hevy API never supported are removed:** `workout delete`, `routine delete`, `folder delete` and `folder update`. Using one now gives an error. Delete workouts, routines and folders, and rename folders, in the Hevy app.
- **Failures have their own exit codes.** hevycli exits with 3 for an authentication error, 4 for a rate limit, 5 for a network error and 6 for a resource that was not found. Before, all of these exited with 1. Other failures still exit with 1, and so do `folder get` and `exercise get` when the item is not found. Scripts that check for exit code 1 should check for any non-zero code. Exit codes 2 and 7, which were documented but never returned, are gone from the documentation.
- **List commands reject mixed fetch flags.** `--all`, `--page`/`--limit`, `--since`/`--until` and `--folder` can no longer be combined with each other, on the commands that have them. `--page` still works with `--limit`, and `--since` with `--until`.
- **`workout events` needs a fetch flag.** Choose `--since`, `--all`, or `--page`/`--limit`; they cannot be combined. Run without any of them, the command stops with an error.
- **An out-of-range `--limit` or `--page` is an error in the list commands and `workout events`.** `--limit` accepts 1 to 10, or 1 to 100 for `exercise list`, and `--page` starts at 1. Before, the list commands quietly reduced a larger limit to 10, and `workout events` sent it to the API unchanged. To get more than one page, use `--all`, or `--since` or `--folder` where the command has them.
- **`exercise search --limit` must be 1 or more.** Zero or a negative number is now an error. Before, the command printed "No exercises found" and exited with 0. There is no upper limit.
- **An invalid `--since` or `--until` date is an error.** Before, `workout list` ignored it and listed workouts without that filter. Dates are written `YYYY-MM-DD`.
