# Changelog

Changes that people and scripts using hevycli need to know about, by version and release date (UTC). The generated list of commits for each release is on the [Releases](https://github.com/obay/hevycli/releases) page.

## Unreleased

### Changes scripts may notice

- **Lists, creates and errors end with the commands that can follow.** In JSON they are a new last field, `help`, such as `"help": ["hevycli workout get <workout-id> -o json"]`. In the table view, `create` and errors end with them, under `Next:`. Lists do not change there, and `-o plain` does not change at all. They repeat the `-o`, `--config` and filter flags that were given, and never hold an API key. `--quiet` leaves them out, except of errors. **What to check:** a script that compares a whole JSON result or the whole text of an error, or that refuses fields it does not know. A file made from the JSON of `create` can still be sent back.
- **`exercise search` finds the words of the query in any order.** `incline press` now also finds `Incline Bench Press (Dumbbell)`. Exercises with the whole query as it is written come first, in the same order as before, so the first results stay the same. **What to check:** a script that takes "no result" or the number of results as an answer.
- **When it is not known whether `exercise create` was saved,** the error now names `hevycli exercise list --custom` to check with. Before, it was `exercise list --all`.
- **JSON errors have a new field, `status`,** when Hevy answered with an error or a redirect: the HTTP status, such as `"status": 404`. Codes and exit codes are the same. **What to check:** a script that compares a whole error, or that refuses fields it does not know.
- **The error for a rate limit says how long to wait:** up to 5 minutes, or up to 24 hours for new workouts and images. This is in `details`, and `message` no longer ends with "Please try again later". The code is still `RATE_LIMITED`, with exit code 4.

### New

- **`--custom` in `exercise list` and `exercise search`** shows only custom exercises. `exercise list --custom` reads every page, so it cannot be combined with `--page` or `--limit`.
- **`hevycli --json-help` prints the help of every command as JSON,** in one call: flags, arguments, input fields, limits and examples. It starts with the list of commands. After a command or a group, such as `hevycli workout create --json-help`, it prints the help of that one alone.
- **The help says more.** The commands that write list every field of their file with the values that Hevy takes, and the limits of the API. Every command has examples, and the help of `hevycli` says how an agent sets its format once.

### Fixes

- **Errors about a `--file` say where the mistake is.** For broken JSON they name the line. For a value of the wrong type they name the field and its place, such as `"weight_kg" in item 2 of "sets" in item 1 of "exercises"`, and say how to write it.
- **Two errors about output that cannot be written read better.** Help reports it once; before, it was there twice. After a record or setting was saved, the error now says "Only the output could not be written". Exit codes are the same.

## v0.5.1 - 2027-01-01

**Update, and check what you sent with an older version.** v0.5.0 and earlier could send a workout, routine or exercise with parts missing and report success. An update could so remove every exercise of a routine or workout. This version sends nothing when the file is not complete, and the error says what to correct.

**Who should check what in Hevy:**

- **You used `routine create`, `routine update` or `workout create` with `--title` and a file without the outer key `"routine"` or `"workout"`,** such as the output of `get`. Everything in the file was dropped and only the title was sent, for `workout create` with empty times. The same happened with a file of the other kind, or with nothing in it but `{}`. Look whether that routine or workout has its exercises.
- **You used `create` or `update` for a workout or routine with a file in which a name was missing or misspelled:** `exercises`, `exercise_template_id`, `sets`, or the `type` of a set. hevycli sent `null` or an empty value in its place. Look whether that routine or workout has all its exercises and sets.
- **You used `exercise create`** with a file without the outer key `"exercise"` and with `--title`, with a file without a type, muscle or equipment, or with an empty `--type`, `--equipment` or `--file`, or an empty `--muscle` together with a file, such as from a variable that was not set. Look at the title, type, muscle and equipment of that exercise. The API cannot delete a custom exercise.

Scripts may notice three more things: some files are now an error, the default output of `get`, `create` and `update` has more lines and columns, and a command whose output cannot be written now fails. The fields of JSON output and the lines of `-o plain` are unchanged.

### Files that are not complete are refused

Each of these sends nothing, and ends with exit code 1 and `INVALID_INPUT`. A complete file with its outer key works as before.

- **A workout or routine file must hold a complete record.** It needs `exercises`, each exercise needs `exercise_template_id` and `sets`, and each set needs `type`. A field that is `null` counts as missing, and so does an empty ID or type. The error names the field and where it is, such as `exercise 2 has no "sets"`. **What to change:** if a script leaves out `exercises` or `sets` on purpose, write the empty list: `"exercises": []`.
- **A workout or routine command stops when the file holds no workout or routine,** or one of the other kind, also with `--title`. The error shows what the file should look like, now also for an empty file or a list, which were errors before.
- **`exercise create --file` needs the outer key `"exercise"`, and a type, muscle and equipment.** When `exercise_type`, `muscle_group` or `equipment_category` is missing or empty, the error names it and the flag that can give it: `--type`, `--muscle` or `--equipment`. The defaults of these flags are not used for a file.
- **`exercise create` stops when `--type`, `--muscle`, `--equipment` or `--file` is given but empty.** A flag that is left out works as before. Only an empty `--muscle` without a file was already an error.

**Still not refused:** a workout file with the outer key `"workout"` but without `start_time` or `end_time` is sent with empty times. Check that both are in the file.

### An edited record can be sent straight back

- **`create` and `update` for workouts and routines read a record as `get` prints it with `-o json`,** without the outer key. Before, such a file was an error, or with `--title` its content was dropped.
  - A workout without the outer key needs `start_time` and `end_time`, and cannot have `folder_id`. A routine without it cannot have `start_time`, `end_time`, `routine_id`, `description` or `is_private`. This is how hevycli tells the two apart.
  - `workout update` also needs `is_private` in the file, as before, because Hevy does not return it.
  - A distance with decimals, such as `100.5`, is still an error, although `get` can print one.
- **`--file -` reads standard input,** in every command that takes a file. **What to change:** a file that is really named `-` has to be given as `./-`.

### The default output shows the whole record

- **`get`, `create` and `update` show every field in the table view,** which is the default output. Before, much of a record was only in JSON.
  - A workout or routine now also shows the routine it came from, when a workout ended, when it was created and updated, and for each exercise the template ID, superset, rest time and separate notes. Sets also have distance, duration, rep range and custom metric, and the sets of a routine also RPE.
  - `create` and `update` show the saved record with its exercises and sets.
  - A new line or column without any value is left out. Those from before keep their labels and their order; new lines can stand between them, and new columns follow on the right.
  - **What to change:** a script that expects a fixed number of lines or columns should read JSON output.
- **Weights in kilograms and RPE are exact in the table view of `get`, `create` and `update`.** 62.25 kg is shown as `62.25 kg`; before, it was `62.2 kg`. Weights in pounds are still rounded to one decimal.
- **`stats progress` shows exact values in the table view,** and its analysis also when there is only one day. `stats records` still rounds weights to one decimal, in every format.
- **`--verbose` shows full times in the table view of `get`, `create` and `update`:** to the second, with the offset, such as `2026-12-24T18:00:00-08:00`.

### Other fixes

- **`--no-color` and `HEVYCLI_NO_COLOR` turn off the colour of tables.** Before, only `NO_COLOR` and the setting `color` did. The setting now also works for `workout events`, and `--no-color=false` turns colour on when the setting has it off.
- **A command whose output cannot be written ends with exit code 1 and an error,** for example when the disk is full. Before, most commands ended with 0 and left an incomplete file. After `create` and `update` the error says that the record was saved: do not send it again.

## v0.5.0 - 2026-12-31

**This version can break scripts.** Commands that needed a person at the terminal are removed, some dates and times in text output are now local, `routine get` prints more fields, and a file whose notes disagree is refused. JSON output keeps its fields and times and gains `pinned_notes`. Each item under "Breaking changes" says what to change.

Thanks to alewkinr, who wrote the local days for `--since` and `--until` (#143), the weight and reps in `routine get` (#144) and the separate notes in JSON output (#145), and asked for local times in #142.

### Breaking changes

- **hevycli no longer asks questions or opens screens.** It is a tool for agents and scripts, so no command waits for a person any more, not even in a terminal. `workout start`, `routine builder`, `exercise interactive` (also as `exercise i` and `exercise browse`) and `config init` are removed. They stop with exit code 1 and `INVALID_INPUT`, and the error names the replacement. **What to change:** use `workout create`, `routine create`, `exercise search` and `config set api-key <key>` instead. If a script pipes answers to `config init`, use `config set`, or set `HEVYCLI_API_KEY`.
- **A missing argument is always an error.** In a terminal, `get`, `update`, `exercise search`, `folder create`, `stats progress`, `config set` and `completion` asked for it. Now they stop with exit code 1 and name what is missing, as they already did in scripts. **What to change:** give every argument on the command line.
- **`exercise list` prints the first page in a terminal too.** Before, it opened an interactive table there. **What to change:** use `--all` for every exercise.
- **`--since` and `--until` use local days.** `workout list --since`/`--until` and `workout events --since` now start at midnight in your time zone, and `--until` includes the whole local day. Before, they meant UTC days, so a workout near midnight could be missing from the day it is listed under. **What to change:** if a script asks for one day more on each side to work around this, remove that.
- **`workout create`, `workout update` and `workout events --output plain` print local time.** Each time has its offset, such as `2026-12-24T18:00:00-08:00`. Before, these times were in UTC. It is the same moment, so a script that reads the offset still works. **What to change:** a script that expects a `Z` at the end, or compares the times as text, has to read the offset or use JSON output, which stays in UTC.
- **`routine get` shows the weight and reps of each set,** or the rep range, in table and plain output. Before, it showed only the set number and type. **What to change:** in plain output, each set line now has two more fields, `1|normal|60.0 kg|8-12` instead of `1|normal`, so a script that splits these lines has to expect four. JSON output already had these values.
- **`create` and `update` for workouts and routines stop when `notes` and `pinned_notes` disagree.** They send nothing, and end with exit code 1 and `INVALID_INPUT`. Before, Hevy ignored the text in `notes`, and it was lost without an error. The two agree when `notes` holds the text of every pinned note, in order, with only white space between them. A file with only one of the two fields is sent as before. **What to change:** if a script edits `notes` in the output of `get` and sends it back, change it to edit `pinned_notes` and remove `notes`, or to remove `pinned_notes` from the exercise.

### Other changes

- **JSON output has an exercise's separate notes.** Workout and routine exercises now have `pinned_notes`, a list of notes with `id`, `content` and `created_at`. It is left out when there are none. `notes` is still there, with all of them joined into one string.
- **`version -v` shows the date of the commit** that a release was built from. Before, it showed the time of the build. The same commit and Go version now always give the same program.
- **Releases are signed and list what they contain.** `checksums.txt` has a signature, each archive has a dependency inventory (SBOM), and GitHub keeps a record of the commit and workflow run that built the files. [Verify a download](https://github.com/obay/hevycli#verify-a-download) shows how to check them.

## v0.4.2 - 2026-12-27

### Security

- **Your API key is no longer sent to another host.** When the API address redirected to another host, or from `https` to `http`, hevycli followed the redirect and sent the API key along. Now the command stops with the error code `REDIRECTED` and exit code 1, and names both addresses. Redirects on the same host name, to another port or from `http` to `https`, are still followed, except as described for creates and updates below.
- **IDs cannot change which address is called.** Workout and routine IDs are escaped in the request, so an ID that contains `/`, `?`, `#` or `%` can no longer reach a different part of the API.
- **Control characters in text from Hevy no longer reach the terminal.** Table and plain output and the interactive screens show them as spaces, in titles, notes, descriptions and error messages. Notes and descriptions keep their line breaks. JSON output is unchanged.

### Changes scripts may notice

- **An empty or blank ID is an error.** `get` and `update` for workouts and routines, and `exercise get`, stop with exit code 1 and `INVALID_INPUT` and send nothing. The same goes for an ID of `.` or `..`.
- **An empty `--routine` value is an error in `workout start`.** `--routine "$UNSET"`, with the variable not set, now stops with exit code 1 and `INVALID_INPUT`. Before, the empty value was ignored, and the command started a blank workout. A routine without exercises is the same error; before, it opened a session that could crash.
- **A create or update that is redirected with 301, 302 or 303 stops with `REDIRECTED`** and exit code 1, and says that the change was not sent on. Before, the change was lost without a clear error.
- **A wrong API address is a configuration error.** When `HEVYCLI_API_BASE_URL` or `api.base_url` cannot work, commands that call the API stop with exit code 1 before they send anything, and the error names the variable or file. Before, it was a `NETWORK_ERROR` with exit code 5. An address with a `?`, `#` or space is refused too.
- **`config set base-url` and `config set color` reject values that cannot work,** with exit code 1 and `INVALID_INPUT`. `base-url` needs `http://` or `https://` and a host; an empty value still means the default. `color` takes `true`, `1`, `yes` or `on`, and `false`, `0`, `no` or `off`. Before, a wrong address was saved and broke every command, and an unknown color value was saved as `false`.
- **`config set` leaves a file alone that it could damage.** It stops with an error when the file holds settings hevycli does not know, or more than one YAML document. If your config file has a mistyped or extra setting, remove it first.
- **`config init` asks before it replaces any existing file,** also one without an API key. A script that pipes answers to it must answer that question first.
- **`config init` and `config set` check first that the file can be saved.** They report a file that cannot be written before they ask for anything. They also refuse a `--config` that is a pipe, with exit code 1 and `INVALID_INPUT`.
- **`--config` works with a pipe,** such as `--config <(op inject ...)`, and with `/dev/stdin`, for commands that only read the settings. Before, the API key and settings in it were ignored without an error.
- **A `--config` file that is missing or not valid has the error code `INVALID_INPUT`** in JSON output, not `GENERAL_ERROR`. The exit code is still 1.
- **An empty date or time format means the default.** `config set date-format ""` and `config set time-format ""` restore it. Before, dates or times were blank in table and plain output.
- **JSON output leaves out a time that Hevy did not send.** This covers `start_time`, `end_time`, `created_at` and `updated_at`, and `date` in `stats records`. Before, they held a false date, such as `0001-01-01T00:00:00Z`. Scripts must not expect these fields to be always there.
- **Table and plain output show `-` for a time or workout duration that is unknown.** v0.4.1 did this only for the dates in lists. Before, a duration could be `2562047h 47m`, negative or `0m`.
- **`stats` commands handle workouts without a start or end time.** `stats summary` leaves them out of the average and total duration, and one without a start time does not count in a streak or set the start of `--period all`. `stats progress` leaves out workouts without a start time, so its starting value and trend can change.
- **`stats progress --metric reps` reports the most reps at the heaviest weight of each day,** as its help says. Before, it reported the most reps of any set, so a light warmup could beat the top set. Values can be lower than before.
- **`stats progress` checks `--period` first.** An invalid value is reported before the exercise picker opens and before a missing API key.
- **`stats` commands and `exercise search` count each item once** when you save a workout or add an exercise while they fetch. If the number of pages changes on the way, they start again once. If it changes again, they stop with an error instead of printing results that may be wrong.
- **A read that gets no answer is sent once more.** This happens after 10 seconds without an answer or when the connection fails, within the same 30-second timeout. Creates and updates are never sent twice.
- **Errors say when a create or update may have been saved.** After a lost connection, a 5xx answer or a reply that cannot be read, `error.details` says so and names the command to check with, so that you do not create a duplicate by trying again.
- **Network and decode errors say what failed once,** not twice. Error codes and exit codes are unchanged.
- **`exercise create` describes the new exercise** when Hevy returns only its ID. Before, the title, type, muscle and equipment were empty, and `is_custom` was `false` in JSON.
- **`hevycli --version` works** and prints the same as `hevycli version`. `-v` is still short for `--verbose`.
- **`routine builder` reports a failed load or save.** It prints the error when you leave and exits with the code of that error, such as 3 for a rejected API key. Before, it printed "Routine creation cancelled." and exited with 0.

### Workout sessions (`workout start`)

- **A blank session lets you choose real exercises.** It starts with a search for the first exercise, and `a` adds another during the workout. Before, it had one placeholder exercise without an ID. It now loads the exercises from Hevy first, also with `--no-save`, and stops with an error if that fails.
- **`--routine` logs time, distance, floors and steps** for exercises measured that way, instead of weight 0 and reps 0. A field left empty is no longer saved as 0, and a value that cannot be read is refused.
- **`--routine` keeps supersets and separate notes.** Before, supersets were dropped without a warning, and the notes of an exercise were joined into one.
- **Typed values are no longer lost.** `f`, `n`, `a` and the arrow keys save the values of the set first, as Enter does. If a value cannot be read, the session stays on the set and says why. Values typed for an exercise without sets are saved as its first set.
- **The current set is always shown,** also when an exercise has 8 or more sets, with the number of sets above and below the ones on screen.

### Routine builder (`routine builder`)

- **Exercises can be reordered.** `K` moves the selected exercise up and `J` moves it down.
- **The up and down keys move the selection,** so any exercise can be edited or deleted, not only the first.
- **Esc while editing an exercise returns to the exercise list** without saving the edit. Before, it opened the screen that adds an exercise.
- **Invalid sets or rest are refused with a message.** Before, they were silently replaced, for example with 3 sets or 90 seconds.
- **The exercise list uses the height of the terminal.** Before, it showed 2 exercises at a time in every terminal.

### Other interactive screens

- **Screens and prompts fit narrow and short terminals.** Titles, typed text, names and key help stay readable or end in "…" when they are cut, and prompts no longer crash in a very small terminal. Lists also work in a terminal that reports no size.
- **Text that arrives all at once is not taken for keys.** Pasted or quickly typed text such as "esc" or "enter" no longer closes a screen or selects an item, a letter such as é or 語 is not lost, and a late answer from the terminal about its colors is ignored. Esc pressed on its own now acts 0.1 seconds later.
- **Shortcut keys pressed quickly or held down all act,** in `workout start`, `routine builder`, the exercise table and the selection prompts.
- **The help line offers only keys that work,** and names all of them.
- **The interactive table of `exercise list` selects the first match after a search,** also for a search typed while the exercises load. Before, Enter could select nothing or a different exercise. Ctrl+C now quits while the search box is in use.
- **`config set` asks for less.** `config set <key>` asks for the value of that key; before, it ignored the key and asked which setting to change. The list of settings now includes `base-url`. Enter at an empty prompt for `api-key`, `date-format` or `time-format` no longer erases the saved value; to remove the saved key, run `hevycli config set api-key ""`.
- **Leaving the picker of `completion` or `config set` with `q` no longer crashes.** It ends with "Error: cancelled" and exit code 1, as Esc does.

### Known issues

- **`--since` and `--until` use UTC days, but lists show local dates.** A workout near midnight can be missing from the day it is listed under, or show up on the day before or after. To be safe, ask for one day more on each side.

## v0.4.1 - 2026-12-26

### Changes scripts may notice

- **An empty `--config` value is an error.** `--config "$UNSET"`, with the variable not set, now stops with exit code 1 and `INVALID_INPUT`. Before, the empty value was ignored, and the command used the default config file and the Hevy account in it.
- **`workout events --since ""` is an error again.** An empty date, for example from an unset variable in a script, stops with exit code 1 and sends nothing. In v0.4.0 it returned every event.
- **`stats progress` rejects an unknown `--metric`.** It stops with exit code 1 and `INVALID_INPUT` before it asks Hevy for anything, and the error names the valid metrics: `weight`, `volume`, `reps` and `1rm`. Before, it fetched every workout and said that there is no data for the exercise.
- **API errors in JSON output have a `details` field.** `error.details` holds the extra text, such as how to fix the problem, and is left out when there is none. `error.message` no longer contains the error code or that text. Scripts that search the message for them must read `error.code` or `error.details` instead.
- **Fetching every page starts again when the number of pages changes on the way,** for example because you save a workout in the app at that moment. It starts again from page 1 once, and stops with an error only if the number changes a second time. This covers `--all` on the `list` commands, `workout list --since`/`--until`, `routine list --folder` and the interactive lists. In v0.4.0 the first change was an error.
- **Lists show `-` for a missing date.** When Hevy sends no start or updated time, the table and plain output of `workout list`, `routine list` and `folder list` show `-`. Before, they showed a date such as 0000-12-31.
- **`stats summary` lists exercises done equally often in a fixed order,** by name. Before, their order was random, so the most frequent exercises could change from run to run.

### Other fixes

- **hevycli installed with Homebrew starts on macOS** without having to be allowed by hand. Before, macOS stopped it at every start.
- **`pinned_notes` is sent to Hevy.** `workout create`, `workout update`, `routine create` and `routine update` now send `pinned_notes`, the list of notes on an exercise, from the JSON file. Before, they dropped it without a warning.
- **Control characters in exercise text are shown as spaces** in `exercise interactive` and the interactive table of `exercise list`. This covers titles, muscle groups and equipment, which can no longer disturb the terminal while you browse.

### Known issues

- **`--since` and `--until` use UTC days, but lists show local dates.** A workout near midnight can be missing from the day it is listed under, or show up on the day before or after. To be safe, ask for one day more on each side.

## v0.4.0 - 2026-12-24

### Breaking changes

- **`workout update` needs `is_private`.** The JSON file must set `is_private` to `true` or `false` inside `workout`. Without it the command stops with an error and sends nothing. Before, hevycli never sent the setting, so the Hevy API made every updated workout public. Add the setting to your existing update files.
- **Commands the Hevy API never supported are removed:** `workout delete`, `routine delete`, `folder delete` and `folder update`. Using one now gives an error. Delete workouts, routines and folders, and rename folders, in the Hevy app.
- **Failures have their own exit codes.** hevycli exits with 3 for an authentication error, which includes a missing API key, 4 for a rate limit, 5 for a network error and 6 for a resource that was not found, including by `folder get` and `exercise get`. Before, all of these exited with 1. Other failures still exit with 1. That includes a 403 (no Hevy Pro subscription). Scripts that check for exit code 1 should check for any non-zero code. Exit codes 2 and 7, which were documented but never returned, are gone from the documentation. With `--output json`, API and network errors now also carry `error.code`, and a missing API key is `INVALID_API_KEY`, like a rejected one.
- **List commands reject mixed fetch flags.** `--all`, `--page`/`--limit`, `--since`/`--until` and `--folder` can no longer be combined with each other, on the commands that have them. `--page` still works with `--limit`, and `--since` with `--until`.
- **`workout events` has new fetch rules.** `--since` can no longer be combined with `--page` or `--limit`, and it now fetches every page instead of one. `--all` is new, and `--page`/`--limit` now work without `--since`. One of these is required; before, `--since` always was.
- **An out-of-range `--limit` or `--page` is an error in the list commands and `workout events`.** `--limit` accepts 1 to 10, or 1 to 100 for `exercise list`, and `--page` starts at 1. Before, the list commands quietly reduced a larger limit to 10, and `workout events` sent it to the API unchanged. To get more than one page, use `--all`, or `--since` or `--folder` where the command has them.
- **`exercise search --limit` must be 1 or more.** Zero or a negative number is now an error. Before, the command printed "No exercises found" and exited with 0. There is no upper limit.
- **`stats records --limit` must be 1 or more.** Zero or a negative number is now an error. Before, zero printed no records and exited with 0, and a negative number crashed the command. There is no upper limit.
- **An invalid `--since` or `--until` date is an error.** Before, `workout list` ignored it and listed workouts without that filter. Dates are written `YYYY-MM-DD`.
- **Filters that can never match are errors.** This applies to `workout list` with a `--since` date after the `--until` date, to `workout events --type` with a value other than `updated` or `deleted`, and to `routine list --folder` with a value that is not a whole number of 1 or more. Before, all of these returned nothing and exited with 0, except an empty `--folder ""`, for example from an unset variable in a script, which listed routines without the filter.
- **An unknown subcommand is an error.** `hevycli workout bogus`, for example, now exits with 1. Before, it printed the help for `workout` and exited with 0, so a script could take a typo for a success. `help` with an unknown command, such as `hevycli help bogus` or `hevycli help workout bogus`, is an error too.
- **An extra argument is an error.** Commands that take no arguments, such as `workout list` and `stats summary`, now stop with exit code 1 when they are given one. Before, they ignored it, so `workout list 2026-12-01`, with `--since` forgotten, listed workouts without that filter and exited with 0. This also applies to a value after an on/off flag: write `--all` or `--all=true`, not `--all true`.
- **An unknown `--output` value is an error.** `-o` and `--output` accept only `json`, `table` and `plain`, in lower case. Any other value, such as `xml` or `JSON`, now stops the command with exit code 1. Before, hevycli printed a table and exited with 0.
- **An unknown output format in the settings is an error.** `HEVYCLI_OUTPUT_FORMAT` and `output_format` in the config file accept only `json`, `table` and `plain`, in lower case. Any other value now stops the command with exit code 1, and the error names the variable or file to correct. Before, hevycli printed a table and exited with 0. A valid `--output` still wins over a wrong setting, and `config set default-output` and `config init` still work, so you can use them to correct the file.
- **The configured API address is used.** `api.base_url` in the config file and `HEVYCLI_API_BASE_URL` were ignored and now take effect. hevycli sends your API key to that address, so check the setting before you upgrade.
- **`--config` is used by every command.** Before, it was ignored, and hevycli always read the default config file. A script that passes `--config` now uses the API key, and so the Hevy account, in that file, unless `HEVYCLI_API_KEY` is set. The file is read as YAML whatever its extension; JSON also works, TOML does not. `config init`, `config set` and `config show` work on that file too.
- **A `--config` file that does not exist is an error.** Commands that use the settings now stop with exit code 1 and name the file. Before, a typo in the file name was ignored, and the command ran with the default settings. `config init` and `config set` still create the file. The default config file can still be missing, for example when the API key is in `HEVYCLI_API_KEY`.
- **Without `HOME`, no config file is read from the current directory.** Some services and containers run with `HOME` not set. There, hevycli used `.hevycli/config.yaml` in the current directory. Now it ignores that file, so commands that need the API key stop with "API key not configured", and `config set` stops with an error. Set `HOME`, pass `--config` with the path of the file, or set `HEVYCLI_API_KEY`.
- **`config.yaml` is the only default config file.** Before, hevycli also read a `config.json`, `config.yml`, `config.toml` or similar file in `~/.hevycli`, and some of them won over `config.yaml`, so `config set` reported success but changed nothing. Now those files are ignored. If your API key is in one of them, move the settings to `~/.hevycli/config.yaml`, or pass the file with `--config` (YAML and JSON work, TOML does not).
- **`config set` no longer replaces a config file it cannot read.** It stops with an error, before it asks for a setting or value. Before, it replaced the file with default settings, which lost the API key. `config init` asks before it replaces such a file.

### Other changes scripts may notice

- **Dates in lists and details are in local time.** This covers the table and plain output of the `list` and `get` commands, and the table of `workout events`. Before, they were in UTC, so a workout can now show a different date. In Vancouver, a workout on the evening of 2026-12-22 was listed as 2026-12-23. Timestamps in JSON output and in `workout events --output plain` stay in UTC, as do the start and end times that `workout create` and `workout update` print. `--since` and `--until` still mean UTC days.
- **`stats` commands group workouts by local day,** in JSON output too. Before, they used UTC days, so dates, streaks and totals near midnight can change.
- **The current streak counts from yesterday when you have not trained today.** Before, `stats summary` showed 0 until that day's workout. This also changes `current_streak_days` in JSON.
- **`stats summary` counts streaks past the period.** Before, a streak was cut off at the start of `--period`, so with `--period week` it never showed more than about a week. Now `current_streak_days` counts the whole streak, and `longest_streak_days` is the longest streak with at least one day in the period, counted in full.
- **`stats summary --period all` starts at your first workout.** Before, it started on 2000-01-01, so the workouts per week were far too low. This changes `workouts_per_week` and `period.start` in JSON. Without any workouts, `period.start` is today. In your first week, `workouts_per_week` is the number of workouts so far.
- **`stats summary` and `stats progress` count the whole first day of `--period`.** Before, workouts on that day were left out if they started before the current time of day, so totals changed with the time you ran the command. Totals can now be higher. `workouts_per_week` is averaged over whole days, today included, so it can change too.
- **`stats` periods start in the right month when it has no such date.** On March 31, `--period month` of `stats summary` and `stats progress` now starts on the last day of February. Before, it started on March 3 and left out the days before that. In the same way, `--period year` on February 29 starts on February 28 of the year before, not on March 1.
- **`stats records` lists records with the same value in a fixed order:** by exercise name, with the weight before the estimated 1RM. Before, their order was random, so `--limit` could return different records on each run.
- **`stats summary` counts the current streak correctly just after midnight** in places where clocks go forward at midnight, such as Havana and Santiago. Before, between 00:00 and 01:00, it could be one day short or 0.
- **`stats` commands print no progress line with JSON output or `--quiet`.** Before, they always printed "Fetching workout data..." on standard error, so a JSON error there could not be parsed.
- **`exercise search` and `exercise list --all` keep progress lines out of the results.** Before, both printed them on standard output, so piped or saved table output contained them. `exercise list --all` also printed them before the JSON when JSON was set by `HEVYCLI_OUTPUT_FORMAT` or the config file, so it could not be parsed. Now `exercise search` prints its progress on standard error, only in a terminal and not with `--quiet`, and `exercise list --all` prints none. With `--quiet`, `exercise search` also leaves out the line with the number of results.
- **`--quiet` leaves out the line under a table.** With `--quiet`, the `list` commands and `workout events` print only the table. Before, they also printed a line such as "Showing 10 workout(s)" or "Page 1 of 5". To see how many pages of events there are, use `--output json`, which has `page_count`, or leave out `--quiet`.
- **`workout events` returns events.** Before, it always reported none.
- **Date and folder filters search everything.** `workout list --since`/`--until` and `routine list --folder` now cover all pages. Before, they filtered only the page that was fetched, 10 items by default, and could leave out matches.
- **Folder IDs are numbers in JSON output,** as in the Hevy API. Before, hevycli expected text and failed to read folders and routines that are in a folder.
- **`routine create`, `routine update` and `workout update` accept the reply the Hevy API sends.** Before, they could stop with an error after Hevy had already saved the change, so a script that tried again could create a routine twice.
- **`routine create` works without a folder.** When the JSON file has no `folder_id`, or sets it to `null`, the routine goes into the default "My Routines" folder. Before, the Hevy API refused it with an error.
- **`routine update` sends `folder_id`** when the JSON file sets it to a number, so it can move a routine to another folder. Before, it was left out without a message. Check `folder_id` in your existing update files.
- **`workout get` and `routine get` report an empty reply as an error.** When the Hevy API answers without a workout or routine, they now stop with `DECODE_ERROR` and exit code 1. Before, they printed an empty record and exited with 0. `workout start --routine` stops with the same error instead of opening a session with no exercises.
- **`workout count` reports a reply without a count as an error.** It now stops with `DECODE_ERROR` and exit code 1. Before, it printed 0 and exited with 0. An account without workouts still gets 0.
- **Lists, searches and `stats` report an incomplete reply as an error.** This covers all `list` commands, `workout events`, `exercise search` and the `stats` commands. When the Hevy API answers with JSON that lacks the list or its page numbers, or with something that is not JSON, such as a maintenance page, they now stop with `DECODE_ERROR` and exit code 1. Before, most of them showed an empty result and exited with 0.
- **Fetching every page stops with an error if the number of pages changes on the way.** This can happen when you save a workout in the app at that moment. It covers `--all` on the `list` commands, `workout list --since`/`--until`, `routine list --folder` and the interactive lists. The exit code is 1; run the command again. Before, `--all` went on and exited with 0.
- **The API key check needs a real answer from the Hevy API.** `config init` and `config set api-key` now do not save the key, and stop with an error, when the address answers with something other than Hevy data, such as a web page from a wrong `base_url` or a proxy. Before, they accepted the key and saved it.
- **Create and update commands report an empty reply as an error too.** This covers `workout create`, `workout update`, `routine create`, `routine update`, `folder create` and `exercise create`. When the Hevy API answers without a record, they now stop with `DECODE_ERROR` and exit code 1. Before, they could print an empty record and exit with 0. Hevy may still have saved the change, so check before you try again.
- **`folder create` and `exercise create` print the ID of the new item.** Before, the ID was empty.
- **A blank title is an error in every `create` and `update` command.** This covers `folder create`, `exercise create`, `routine create`, `routine update`, `workout create` and `workout update`, and a `--file` without a title. A title that is empty or only spaces now stops the command with exit code 1, and nothing is sent. Spaces around a title are removed. Before, the title was sent to the Hevy API as it was.
- **JSON output of workouts and routines has more fields:** `routine_id` on workouts, `custom_metric` on sets and, for routines, `rest_seconds` on exercises and `rep_range` on sets. Before, they were left out. For example, updating a routine from `routine get` output removed its rest times and rep ranges in Hevy. Decimal `reps` and `duration_seconds` are rounded to whole numbers; before, they made the command fail.
- **Empty result lists in JSON output are `[]` instead of `null`.** Before, some commands printed `null` when nothing matched, such as `"workouts": null` from `workout list --since`, `"exercise_templates": null` from `exercise search` and `"most_frequent": null` from `stats summary`.
- **`stats records` prints JSON when nothing matches.** With JSON output it now prints an empty `personal_records` list. Before, it printed the sentence "No personal records found." instead of JSON. Scripts that look for that sentence should check for an empty list. Table and plain output still print the sentence.
- **Errors in arguments and flags are JSON when JSON output is requested,** with `--output json`, `HEVYCLI_OUTPUT_FORMAT` or the config file. This covers missing or extra arguments, unknown flags, invalid flag values and unknown commands, and also the errors of `config init`. Before, they were plain text. They are still printed on standard error, and argument and flag errors still exit with 1.
- **Every error in JSON output has a code.** Errors in arguments, flags, values and input files are `INVALID_INPUT`, and any failure without a code of its own is `GENERAL_ERROR`. Before, these had no code. Their exit code is still 1.
- **A 403 shows the message from Hevy.** When a free Hevy account reaches its limit of routines or custom exercises, hevycli shows that message instead of saying that API access needs Hevy Pro.
- **A missing argument prints only the error.** Before, a command run without a required argument outside a terminal also printed its help on standard output, even with `--output json`. The exit code is still 1.
- **`--help` works anywhere on the command line.** `hevycli --help -o json` and `hevycli --help workout list` now print the help. Before, both failed with an unknown command error, and `hevycli workout --help list` printed the help for `workout` instead of `workout list`. `--help` before a command that does not exist, such as `hevycli --help bogus`, is now an error with exit code 1. Before, it printed the general help and exited with 0.
- **`config set api-key` and `config init` say "invalid API key" only when Hevy rejects the key.** When the check fails for another reason, such as no network, a rate limit or a wrong `base-url`, the error now says that the API key could not be checked and gives the cause. The key is still not saved. The exit code follows the list under Breaking changes: 3 for a rejected key, 4 for a rate limit, 5 for a network error and 6 for an address that was not found. Before, every failure said "invalid API key".
- **`config show` prints JSON when asked to.** With `--output json`, or JSON as the configured output format, it now prints the settings as JSON, with the API key masked unless you pass `--show-secrets`. `config_file` holds the path of the config file. Before, it always printed YAML. Table and plain output are still YAML, so a script that reads the YAML and has JSON configured should pass `--output table`.
- **Saving settings makes the config file private.** `config init` and `config set` now set an existing config file to be readable and writable only by its owner (mode 0600), because it holds the API key. Before, an existing file kept its permissions. If another user account reads that file, give that account its own config file or `HEVYCLI_API_KEY`.
- **Saving settings no longer saves environment variables.** `config set` and `config init` now write only what is in the config file and what you change. Before, `config set` also wrote the values of `HEVYCLI_*` variables, `HEVYCLI_API_KEY` among them, and `config init` wrote `HEVYCLI_API_BASE_URL`. If you ran them with such a variable set, check the file for values you did not mean to save. `config init` also no longer asks to overwrite an existing configuration when the only API key is in `HEVYCLI_API_KEY`; a script that answers that question must drop the answer.
- **`exercise interactive` fails when the exercises cannot be loaded.** After you leave the screen, it now prints the error and exits with a non-zero code. Before, it printed nothing and exited with 0.
- **`exercise interactive` applies text typed while the exercises load.** Before, the text stayed in the search box but the full list was shown, so Enter selected the first exercise of that list.
- **The interactive table of `exercise list` fails when the exercises cannot be loaded.** After you leave the table, the command now prints the error and exits with a non-zero code. Before, it printed nothing and exited with 0.
- **`routine builder` says so when you leave during a save.** If you press Ctrl+C while the routine is being saved, the command now stops with an error and exit code 1. The error says that the routine may have been created, so check Hevy before you create it again. Before, it printed "Routine creation cancelled." and exited with 0.
- **hevycli warns when other users can read your API key.** If the config file holds the API key and its permissions let other users on the computer read it, commands that use the file print a warning on standard error with the `chmod 600` command that fixes it. With JSON output, the warning comes before a JSON error, so a script that parses standard error should fix the file or pass `--quiet`, which hides the warning. There is no warning on Windows.
- **Interactive lists show everything.** Before, the pickers for workouts, routines and folders failed with an error, and those for exercises stopped after about 500. Now they load every item.
- **`routine builder` accepts typed text.** Before, it ignored typing, so no title could be entered and no routine could be built.
- **Searching in the interactive exercise list and pickers selects the first match.** Before, the old position was kept, so Enter could do nothing or select a later match.
- **`routine builder` clears the error of a failed save.** The error no longer shows while you try again, or on other screens after you press Esc.
- **Long titles are cut between whole characters** in the tables of `workout list`, `routine list`, `exercise list`, `exercise search` and `stats records`, the interactive exercise table and the interactive workout session. Before, a title with accented letters or emoji could be cut too early or show a broken character.

### Known issues

- **`--since` and `--until` use UTC days, but lists show local dates.** A workout near midnight can be missing from the day it is listed under, or show up on the day before or after. To be safe, ask for one day more on each side.
- **`workout events --since ""` returns every event.** An empty date, for example from an unset variable in a script, should be an error, as it was in v0.3.1. Check that the variable is set.
