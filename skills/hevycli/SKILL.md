---
name: hevycli
description: Read and change a user's Hevy fitness data (workouts, routines, exercises, folders, stats, personal records) with the hevycli CLI. Use when the user asks about their Hevy training history or asks to change something in Hevy, even if they don't name the CLI.
compatibility: Requires the `hevycli` binary on PATH and a Hevy Pro API key (in ~/.hevycli/config.yaml or HEVYCLI_API_KEY).
---

# hevycli for agents

Use this skill for any request that touches the user's Hevy account, for example:

- Read history: "what did I lift last week", "how many workouts did I do in July".
- Track progress: "how is my bench progressing", "show my PRs".
- Change data: "log this workout", "build me a push/pull/legs routine", "put this routine in a new folder".
- Look up exercises: "find the template ID for incline dumbbell press".

## Terms

- Workout: a logged session. It has an `id`.
- Routine: a saved plan for a workout. It has an `id`.
- Folder: a group of routines. It has an `id`.
- Template: an exercise definition, such as "Bench Press (Barbell)". Its ID is `exercise_template_id`, for example `79D0BB3A`. Workouts and routines refer to exercises only by template ID.
- Title: the full display name of a template. Titles include the equipment in brackets.

## Must-apply rules

1. Pass `-o json` to every data command. JSON is the only stable format.
2. Check the exit status before you parse. Exit `0` means success. Parse stdout as JSON only after success. Any non-zero exit is a failure: `3` authentication, `4` rate limited, `5` network, `6` not found, `1` anything else.
3. Do not treat stderr as failure. A command that succeeds can still write a warning or a progress line there.
4. On failure, read `error.code` from the stderr JSON `{"error": {"code": "...", "message": "...", "details": "..."}}`, and act on it. `details` is left out when there is nothing to add. A warning about the permissions of the config file can come before the JSON; `--quiet` hides it.

   | Code | Exit | Meaning | Action |
   | --- | --- | --- | --- |
   | `INVALID_API_KEY` | 3 | Key missing or wrong (HTTP 401). | Ask the user to check the API key and authenticate the CLI again: `hevycli config set api-key <key>`, or export `HEVYCLI_API_KEY`. A key is at <https://hevy.com/settings?developer>. Do not guess a key. |
   | `FORBIDDEN` | 1 | Not allowed (HTTP 403): no Hevy Pro, or a free account's limit is reached. | Report the `message` to the user. The API requires Hevy Pro. |
   | `NOT_FOUND` | 6 | The ID does not exist. | Get the correct ID from the matching `list` command, then try again with that ID. |
   | `RATE_LIMITED` | 4 | Too many requests (HTTP 429). | Wait 60 seconds (`sleep 60`), then retry, at most 5 times. If the last retry fails too, stop and tell the user that Hevy's rate limit has not lifted. |
   | `API_ERROR` | 1 | Any other HTTP error. The message has the status and the API response body. | Report the error to the user. Wait for the user to tell you what to do. |
   | `NETWORK_ERROR` | 5 | Connection failure. | Report the error to the user. After a `create` or `update`, the write may have been applied: check with `get` or `list` before you run it again. |
   | `DECODE_ERROR` | 1 | The CLI could not decode the API response. | Report the error to the user. Do not retry. After a `create` or `update`, the write may have been applied: check with `get` or `list` before you run it again. |
   | `INVALID_INPUT` | 1 | An argument, flag, value or input file is missing or not valid. | Fix the command or the file; do not retry it unchanged. |
   | `GENERAL_ERROR` | 1 | Any other failure. | Report the `message` to the user. |

5. Expect an empty list, not a sentence, when nothing matches: with `-o json`, `stats records` prints an empty `personal_records` list.
6. Never run interactive commands. They wait for key presses that never come. The interactive commands are `workout start`, `routine builder`, `exercise interactive`, `config init`, and `config set` without a value.
7. Supply every positional argument. In a terminal, a missing argument opens a picker.
8. Get approval before every write. `create` and `update` change the user's real training log. Show the user what you will send: title, exercises, sets. Run the command only after the user says yes.
9. hevycli cannot delete workouts, routines or folders: the Hevy API has no delete. When the user wants something deleted, tell them to delete it in the Hevy app.
10. Do not repeat a write. If a write command returns an unclear result, list the data and check whether the write happened. A second `create` makes a duplicate.

## Units and formats

- Weights in JSON are always kilograms: `weight_kg` in workouts and routines, `"unit": "kg"` in stats. Report weights in kilograms.
- Round weights when you report them. Stored values have float noise, for example `47.62725549074217`.
- Write kilograms in payloads. If the user gives pounds, convert them to kg (1 lb = 0.45359237 kg).
- Distances are meters, durations are seconds, timestamps are RFC 3339 in UTC (`2025-03-01T04:30:00Z`). Dates the CLI computes, such as stats days and record dates, are local calendar dates.
- `reps` and `duration_seconds` are whole numbers: the CLI rounds a decimal from the API to the nearest whole number.

## Command map

| Goal | Command |
| --- | --- |
| Recent workouts | `hevycli workout list -o json` (10 most recent) |
| All workouts | `hevycli workout list --all -o json` |
| One workout with all sets | `hevycli workout get <id> -o json` |
| Total workout count | `hevycli workout count -o json` |
| Changes since a date | `hevycli workout events --since 2025-01-01 -o json`; `--all` instead of `--since` for all history (see "Pagination") |
| Log a workout | `hevycli workout create --file w.json -o json` |
| Edit a workout | `hevycli workout update <id> --file w.json -o json` |
| Routines | `hevycli routine list --all -o json` or `--folder <folder-id>` for one folder (pages internally; not with `--all`), `routine get <id> -o json` |
| Create a routine | `hevycli routine create --file r.json -o json` |
| Edit a routine | `hevycli routine update <id> --file r.json -o json` |
| Folders | `hevycli folder list --all -o json`, `folder get <folder-id> -o json`, `folder create "Name" -o json` |
| Find a template ID | `hevycli exercise search "incline bench press" [--muscle chest] [--equipment dumbbell] -o json` |
| Template details | `hevycli exercise get <template-id> -o json` |
| Custom template | `hevycli exercise create --title "..." --type weight_reps --muscle chest --equipment machine -o json` |
| Summary stats | `hevycli stats summary --period week\|month\|year\|all -o json` |
| Progress on one lift | `hevycli stats progress "<title>" --metric weight\|volume\|reps\|1rm --period ... -o json` |
| Personal records | `hevycli stats records [--exercise "<title>"] --limit 1000 -o json` (without `--limit`, only 10; see "Exercise names") |

Run `hevycli <command> --help` for flags that are not in this table.

## Reading data correctly

### Pagination

- A bare `workout list`, `routine list`, `folder list` or `exercise list` returns the first 10 items (in an interactive terminal, a bare `exercise list` opens a TUI instead; pass `-o json`, or set `output_format: json` or `HEVYCLI_OUTPUT_FORMAT=json`, for the list). Choose one fetch mode to get more; modes cannot be combined, and a combination is an error.
- `--all`: every item, all pages. Use it for counts, searches and full lists. Pass it to `routine list` and `folder list`; a partial list gives wrong answers.
- `--page N --limit M`: one page. `--limit` is 1 to 10 (1 to 100 for `exercise list`). Out-of-range values are rejected with an error, not clamped.
- `routine list --folder <id>`: every routine in that folder; it pages internally. Do not combine with `--all`, `--page` or `--limit`.
- `workout list --since DATE --until DATE`: every workout in the range; it pages internally. Do not combine with `--all`, `--page` or `--limit`. `--since` stops paging after the first page holding an older workout, relying on the API's newest-first order.
- For `workout list`, the default page is enough for questions about recent workouts.
- An empty result gives an empty list, for example `{"workouts": [], "count": 0}`, not an error. The exception is `stats progress`: when no exercise matches, it fails with `GENERAL_ERROR` and "no data found for exercise".
- In a terminal, a bare `exercise list` opens a TUI unless `-o json`, config `output_format: json`, `HEVYCLI_OUTPUT_FORMAT=json`, or `--all`/`--page`/`--limit` is given.
- Fetching every page (`--all`, `--since`/`--until`, `--folder`) is not a consistent snapshot: an item added while paging can shift another onto the next page (returned once) and an item can be missed. Run the command again to check; this cannot be ruled out. If the number of pages changes on the way, the CLI starts the fetch again once; if it changes again, the command fails, so run it again.
- Date-range results are sorted newest first. `--until` alone scans every page; `--since` stops early.
- `workout events` takes exactly one way to fetch: `--since DATE` (every event since that date), `--all` (every event in the history), or `--page`/`--limit` (one page of up to 10 events). They cannot be combined, and a bare `workout events` fails.
- `--since` and `--all` fetch every page themselves, from page 1, 10 events per request. `--limit` accepts 1 to 10.
- `workout events --since DATE` means local midnight on that date, in the system time zone.
- The Hevy API returns no events when `since` is omitted, despite its spec defaulting to 1970-01-01. The CLI sends `since=1970-01-01T00:00:00Z` for `--all` and `--page`/`--limit`, so this only matters if you call the API directly; it does not mean the user has no changes.
- `workout events --type` filters the fetched events; with `--page` it filters only that page. Valid types are `updated` and `deleted`.

### Dates and time zones

- `workout list --since` and `--until` page through the history themselves, so a date filter sees every workout in the range. Do not add `--all`.
- The date flags use the system's local time zone: `--since` starts at local midnight and `--until` includes the whole local day. JSON `start_time` stays in UTC, so a workout at 9 pm Pacific on July 18 shows `2025-07-19T04:00:00Z` but is returned for `--since 2025-07-18 --until 2025-07-18` on a Pacific system.
- An invalid date (not `YYYY-MM-DD`) is an error.
- When the user's time zone is the system time zone (`date +%Z`), pass their dates directly. When it differs, for example on a remote machine, do this:
  1. Widen the range by one day on each side.
  2. Run `workout list --since <start-1> --until <end+1> -o json`.
  3. Convert each `start_time` to the user's time zone.
  4. Keep only the workouts inside the requested range.

### Exercise names

- `stats progress` and `stats records --exercise` match by case-insensitive substring. There is no exact-match mode.
- `stats progress` merges all matching templates into one series. `"Bench Press"` combines barbell, dumbbell and incline bench, so the trend is meaningless.
- To get one lift:
  1. Get the exact title from `workout list --all` or `exercise search`.
  2. Check whether any other title in the user's history contains that title.
  3. If no other title contains it, run `stats progress "<exact title>"`.
  4. If another title contains it, compute the values from `workout list --all -o json`. Filter exercises by `exercise_template_id`.
- `stats records` keeps separate records for each matching title, up to two per exercise (`weight` and `estimated_1rm`). It returns the 10 highest values unless you pass `--limit`, and it applies the limit before you can filter, so a lighter exercise can be missing. Pass the full title and a high limit, for example `--exercise "Bench Press (Barbell)" --limit 1000`, then filter the results by exact `exercise` title. Pass a high limit also when the user asks for all their records.
- `exercise search` matches the query as one continuous piece of the title, ignoring case. `"incline press"` does not find `Incline Bench Press (Dumbbell)`, but `"incline bench press"` does. When a search returns nothing, retry with a shorter query, such as `"incline"`, before you conclude that the exercise does not exist or create a custom one.

### Cost of each command

- Every `stats` command downloads the full workout history, at one request per 10 workouts. The `--period` flag changes only the calculation, not the cost. On a large account, run one stats command at a time.
- `exercise search` reads the template library at one request per 100 templates, because the API has no search endpoint. It stops when it has `--limit` matches (default 20). A query with few or no matches scans the full library and takes longer.
- Use a specific query and a small `--limit`, for example `--limit 5`. `--limit` must be a positive integer.
- Find template IDs in history first. If the user did the exercise before, `workout list --all` gives its `exercise_template_id` with no search.
- `exercise get` and `folder get` cost one request each. Skip them when the search or list result has the fields you need.

## Writing workouts and routines

Read `references/payloads.md` before you write a payload file. It has the request schemas, set types, and the fields for each exercise type.

To create a workout or routine:

1. Find the template ID for each exercise. Use the user's history first, then `exercise search`. Never invent IDs.
2. Write the JSON to a temporary file (`mktemp`). Wrap it as `{"workout": {...}}` or `{"routine": {...}}`.
3. Show the user a summary and get approval.
4. Run `create` with `-o json`. Report the new `id`.

### Updates replace the whole object

`workout update` and `routine update` replace the full workout or routine. Any exercise, set or set value that is not in the file is deleted. Exception: a routine update without `folder_id` keeps the routine in its current folder.

`custom_metric` is an extra number on a set for templates that track something other than weight, reps, distance or time, for example floors or steps on a stair machine. Most strength workouts do not use it.

- Workout update: you can build the payload from `workout get`. Use the recipe in `references/payloads.md`. It keeps `custom_metric` and separate exercise notes (`pinned_notes`), and rounds `distance_meters` to whole meters, because the update accepts only whole numbers. `workout update` requires `is_private`, and `workout get` does not return it, so ask the user whether the workout is private before you run the update. Never guess: a wrong `false` makes a private workout public.
- Routine update: you can build the payload from `routine get` with the routine recipe in `references/payloads.md`. It keeps `rest_seconds`, separate exercise notes (`pinned_notes`), `custom_metric` and `rep_range`, and rounds `distance_meters` to whole meters. It leaves out `folder_id`, so the routine stays in its current folder; add `folder_id` only when the user asks to move it. `routine get` does not return routine-level `notes`, so an update built from it deletes them. Ask the user whether the routine has routine notes. If it does, do one of these instead:
  - Use a full payload that you created earlier in this session, after checking that the routine has not changed since (see "Before you write" in `references/payloads.md`).
  - Ask the user for the full routine, including its notes, and write a new payload.
  - Ask the user to make the change in the Hevy app.

## JSON output shapes

- Folder IDs (`folder_id` on routines, `id` on folders) are integers. Routines without a folder omit `folder_id`. Folder commands accept only a positive integer ID.
- `workout list`: `{"workouts": [...], "count": N}`. Each workout has `id`, `title`, `start_time`, `end_time`, `routine_id` (when started from a routine) and `exercises[]`. Each exercise has `title`, `exercise_template_id`, `pinned_notes[] {id, content, created_at}` (oldest first), `notes` (the same notes joined into one string), `superset_id` and `sets[]`. Each set has `type`, `weight_kg`, `reps`, `distance_meters`, `duration_seconds`, `custom_metric` and `rpe`; fields with no value are omitted.
- `workout events`: `{"events": [...], "pagination": {"page", "page_count"}}`, newest first. An `updated` event is `{"type": "updated", "workout": {...}}` with the full workout (use `workout.updated_at` as the change time). A `deleted` event is `{"type": "deleted", "id", "deleted_at"}`. `page` is the last page fetched (an empty feed reports `page_count` 0). `--since` and `--all` are not a consistent snapshot: a workout changed while they are paging is kept once, with its latest event, and such changes can also make an event be skipped, so run the same command again and compare to reduce such gaps (this cannot rule them out). A deletion without `deleted_at` beats an update of the same workout, and events without a time are listed last. `-o plain` prints `type|workout_id|time`, with the time in UTC, and an empty time when a deleted event has no `deleted_at`.
- `exercise search`: `{"exercise_templates": [...], "count": N, "query": "..."}`.
- `stats summary`: `period`, `workouts` (total, average and total duration), `volume` (`total_kg`, `average_per_workout_kg`), `exercises` (`unique_count`, `total_sets`, `most_frequent[]`), `consistency` (`workouts_per_week`, streaks).
- `stats progress`: `exercise`, `metric`, `unit`, `data_points[] {date, value}`, `analysis {starting_value, current_value, absolute_change, percent_change, trend}`.
- `stats records`: `personal_records[] {exercise, record_type, value, unit, reps, date, workout_id}`.

When you answer, use training-log style, for example "3×8 at 47.6 kg". Do not paste raw JSON.
