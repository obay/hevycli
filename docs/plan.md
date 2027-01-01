# hevycli build plan

How hevycli gets from today's code to a complete gateway between an AI agent and Hevy. Written 2026-12-26 against `main` at `9f1c7e5`. Nothing in it is built until the maintainer has approved it.

## Direction

The maintainer decided on 2026-12-26:

- **hevycli is not an interactive tool.** It is the gateway an AI agent, for example a cloud agent acting as a personal trainer, uses to fill in the Hevy app for its user. The interactive screens are removed.
- **It reflects the Hevy API correctly and completely.** Every operation in the API specification gets its own named, tested command.
- **No raw `hevycli api` command** that passes any request through.
- **No webhooks.** A command-line tool is not a server. `workout events --since` is how an agent notices a finished workout.

The maintainer decided on 2026-12-31:

- **Three output formats, supported equally.** Output is human friendly by default. AXI is the format for agents. JSON is the third.
- **Increment 3 is approved** with these formats and with [short lists](#short-lists).

What "equally" means, and everything else about the formats, is this project's reading of that decision: no format lacks data, a command, an error or a next step that another has. The rules are under [The three formats](#the-three-formats), the reasons in [ADR-0003](adr/0003-three-equal-output-formats.md).

What the API offers, and every gap named below, comes from [api-parity.md](api-parity.md). Where the two disagree, that document is right about the API and this one about what gets built.

## Summary

- **Commands:** the 16 that call the API stay and get fixed, 12 are added, and all 28 operations are then covered. 3 screens and every prompt go.
- **First step:** [the repository baseline](#first-step-repository-baseline), added on 2026-12-28. It comes before every increment that is not finished, except the removal of the screens, which runs beside it.
- **Order:** 11 increments, 0 to 10. The security release goes first, then the outside contributions, then the removal, and only then new work.
- **Blocked on the maintainer:** increments 6 to 9 need a separate Hevy Pro test account, which only the maintainer can create. See [What the maintainer has to do](#what-the-maintainer-has-to-do).
- **Not blocked:** increments 0 to 5, which hold every read command.
- **Where it stands:** increments 0, 1 and 2 and the repository baseline are done. v0.5.0 holds increments 1 and 2, and v0.5.1 holds the first parts of increment 3. **Increment 3 is approved since 2026-12-31 and under way: for JSON files, K21 (HEV-695), `--file -` and records without their outer name (HEV-690) are built, the human view shows every field of a record, lists, creates and errors end with next steps, the help is complete, and TOON files and `axi` output work in tests only, switched off. The next steps and the help are not in v0.5.1. Increment 4 and everything after it is not approved.**
- **Output:** human friendly by default, AXI (TOON) for agents, and JSON, all three equal. `-o plain` stays as it is for the scripts that use it.
- **To decide:** 2 of the 6 choices, 4 and 6, each with a recommendation, under [Choices for the maintainer](#choices-for-the-maintainer). Choices 1 and 5 are carried out, and 2 and 3 are decided.

## Command tree

`=` stays as it is, `~` stays and changes, `+` is new, `-` is removed.

```text
hevycli
~ (no command)                      account and latest workout, or how to set up
  workout
~   list                            GET    /v1/workouts
~   get <workout-id>                GET    /v1/workouts/{workoutId}
=   count                           GET    /v1/workouts/count
~   events                          GET    /v1/workouts/events
~   create                          POST   /v1/workouts
~   update <workout-id>             PUT    /v1/workouts/{workoutId}
+   image add <workout-id> <file>   POST   /v1/workouts/{workoutId}/images
-   start                           screen
  routine
~   list                            GET    /v1/routines
~   get <routine-id>                GET    /v1/routines/{routineId}
~   create                          POST   /v1/routines
~   update <routine-id>             PUT    /v1/routines/{routineId}
-   builder                         screen
  exercise
~   list                            GET    /v1/exercise_templates
~   get <exercise-id>               GET    /v1/exercise_templates/{exerciseTemplateId}
~   search <query>                  computed locally from the same list
~   create                          POST   /v1/exercise_templates
+   history <exercise-id>           GET    /v1/exercise_history/{exerciseTemplateId}
+   note list                       GET    /v1/pinned_notes
+   note add <exercise-id>          POST   /v1/pinned_notes
+   note update <note-id>           PUT    /v1/pinned_notes/{noteId}
+   note delete <note-id>           DELETE /v1/pinned_notes/{noteId}
-   interactive                     screen
  folder
~   list                            GET    /v1/routine_folders
=   get <folder-id>                 GET    /v1/routine_folders/{folderId}
=   create <title>                  POST   /v1/routine_folders
  measurement
+   list                            GET    /v1/body_measurements
+   get <date>                      GET    /v1/body_measurements/{date}
+   add <date>                      POST   /v1/body_measurements
+   update <date>                   PUT    /v1/body_measurements/{date}
+   image add <date> <file>         PUT    /v1/body_measurements/{date}/image
  user
+   info                            GET    /v1/user/info
  stats
=   summary, progress, records      computed locally from every workout
  config
=   show
~   set <key> <value>               no prompts; reads a key from stdin
-   init                            only prompts; see the choices
~ completion <shell>                no prompt
= version
```

Every command also changes in the ways listed under [Agent ergonomics](#agent-ergonomics), including those marked `=`.

## Requirements

Each requirement has an ID. [Where each requirement lands](#where-each-requirement-lands) places every one in an increment.

### Commands that stay

| ID  | Command           | What has to change                                                                                                                                                                                                                                                                                         |
| --- | ----------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| K1  | `workout list`    | Print `pinned_notes` and `media`. Print `page` and `page_count`. `--since` and `--until` mean local days, and also accept an exact time                                                                                                                                                                    |
| K2  | `workout get`     | Print `pinned_notes` and `media`                                                                                                                                                                                                                                                                           |
| K3  | `workout count`   | No API gap                                                                                                                                                                                                                                                                                                 |
| K4  | `workout events`  | `--since` accepts an exact time as well as a date. Print `pinned_notes` and `media`                                                                                                                                                                                                                        |
| K5  | `workout create`  | Accept a decimal `distance_meters`. Refuse a file without `start_time` or `end_time`, which today is sent as `""`. Refuse an `rpe` other than 6, 7, 7.5, 8, 8.5, 9, 9.5 or 10, and list those values in the error                                                                                          |
| K6  | `workout update`  | As K5. Add `--private` and `--private=false`; only `create` has the flag today. Keep refusing an update that does not state the privacy                                                                                                                                                                    |
| K7  | `routine list`    | Print `pinned_notes`, `page` and `page_count`                                                                                                                                                                                                                                                              |
| K8  | `routine get`     | Print `pinned_notes`. Show weight, reps, rest time, distance and duration in the human view. Built (HEV-690)                                                                                                                                                                                               |
| K9  | `routine create`  | Accept a decimal `distance_meters`. Refuse `rpe` on a set, which the API does not allow and hevycli drops today                                                                                                                                                                                            |
| K10 | `routine update`  | As K9. Send `"folder_id": null` and `"notes": null` instead of dropping them. Add `--folder <id>` and `--folder none`. Do not lose the routine's own `notes` without saying so                                                                                                                             |
| K11 | `exercise list`   | Print `thumbnail_url`, `page` and `page_count`. Never open a screen. Show 100 by default, which is still one request. Add `--custom` for custom exercises only, filtered locally over every page                                                                                                           |
| K12 | `exercise get`    | Print `thumbnail_url`                                                                                                                                                                                                                                                                                      |
| K13 | `exercise create` | Add `--other-muscles`. Check type, equipment and muscle values before sending                                                                                                                                                                                                                              |
| K14 | `folder list`     | Print `page` and `page_count`                                                                                                                                                                                                                                                                              |
| K15 | `folder get`      | No API gap                                                                                                                                                                                                                                                                                                 |
| K16 | `folder create`   | No API gap                                                                                                                                                                                                                                                                                                 |
| K17 | `exercise search` | Stays local. Add `--custom` for custom exercises only. Say when more matches exist than were printed. Match the words of the query in any order: today `incline press` misses `Incline Bench Press (Dumbbell)`, and an agent that finds nothing may create a duplicate exercise that the API cannot delete |
| K18 | `stats` commands  | Stay local, with the same calculations. The help says that `stats` matches on part of the title. In increment 5 it also says that `exercise history`, which comes there, gives the exact sets of one exercise                                                                                              |

Three rules cover every write that takes a file:

- **K19, unknown fields:** a field name hevycli does not know stops the command. Today it is dropped and the command reports success. The read-only fields that `get` prints, such as `index` and `id`, are accepted and not sent, so output from `get` can be edited and sent back.
- **K20, notes that disagree:** once `get` prints `pinned_notes`, a file built from it holds both `notes` and `pinned_notes`, and the API ignores `notes`. An edit made only to `notes` would be lost. hevycli stops when the two disagree and says to edit `pinned_notes`, or to remove it from the exercise. They agree when `notes` holds the text of every pinned note, in order, with only white space between them. **This lands together with #145**, so no release prints `pinned_notes` without it. It needs no test account, because it only refuses a file and changes nothing that is sent.
- **K21, incomplete records:** a workout or routine without `exercises`, an exercise without `exercise_template_id` or `sets`, and a set without `type` stop the command, in TOON and in JSON. `null` counts as missing. An empty list that is written out, such as `"exercises": []`, is allowed. An ID or type that is empty or blank counts as missing too, because in what hevycli sends it looks the same as a missing one. The fix for HEV-691 stops a file that holds no record at all; this rule covers a record that is there but not whole. **Built for JSON files, before increment 3 (HEV-695):** the error names the field and where it is. TOON files get it with TOON input, in increment 3.

The API takes only whole metres in a request, although it can return a decimal. For K5 and K9 hevycli rounds to the nearest metre and says so in a `warnings` list in its output. If the test account shows that the API accepts decimals, it sends them unchanged instead.

### Commands to add

| ID  | Command                 | Behaviour that is not obvious from the API                                                                                                                                                                                                                     |
| --- | ----------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| N1  | `workout image add`     | Checks the type (JPEG, PNG, WebP) and the 10 MB limit before sending. The help says that the API cannot remove an image and that a workout holds 3                                                                                                             |
| N2  | `exercise history`      | `--since` and `--until` as in `workout list`. The API sends everything at once, so it prints the last 10 workouts by default, says how many there are, and has `--all`. The API answers an unknown ID with an empty list: hevycli checks the ID and reports it |
| N3  | `exercise note list`    | `--exercise <exercise-id>`, `--page`, `--limit`, `--all`                                                                                                                                                                                                       |
| N4  | `exercise note add`     | `--text`, or `--file -` for longer text. 1 to 10,000 characters                                                                                                                                                                                                |
| N5  | `exercise note update`  | As N4                                                                                                                                                                                                                                                          |
| N6  | `exercise note delete`  | No question asked. An unknown ID is an error, not a silent success, because hevycli cannot tell a deleted note from a mistyped ID                                                                                                                              |
| N7  | `measurement list`      | `--page`, `--limit`, `--all`                                                                                                                                                                                                                                   |
| N8  | `measurement get`       | Date as `YYYY-MM-DD`                                                                                                                                                                                                                                           |
| N9  | `measurement add`       | One flag per field, such as `--weight-kg`, or `--file`. When the date already has an entry, the error names `measurement update`. The API answers with an empty body, so hevycli reads the entry back and prints it                                            |
| N10 | `measurement update`    | The API clears every field that is left out. hevycli reads the entry first and changes only the fields given; see the choices                                                                                                                                  |
| N11 | `measurement image add` | As N1. Replaces the picture of that date                                                                                                                                                                                                                       |
| N12 | `user info`             | Prints the account name, units and Pro status, so an agent can check whose account it is about to change                                                                                                                                                       |

### Screens and prompts to remove

| ID  | What goes                                                                                                                                                                                                                          |
| --- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| X1  | `workout start`                                                                                                                                                                                                                    |
| X2  | `routine builder`                                                                                                                                                                                                                  |
| X3  | `exercise interactive`, and the table that a bare `exercise list` opens in a terminal                                                                                                                                              |
| X4  | The pickers and text prompts shown for a missing argument: `workout get` and `update`, `routine get` and `update`, `exercise get` and `search`, `folder get` and `create`, `stats progress`. A missing argument is always an error |
| X5  | The prompts in `config set`, `config init` and `completion`                                                                                                                                                                        |
| X6  | The code behind them: `internal/tui`, the `picker.go` files, `cmdutil.IsInteractive`, and the `bubbletea` and `bubbles` dependencies. The table output keeps `lipgloss`                                                            |

A removed command fails with an error that says it was removed and names the replacement: `workout create`, `routine create` or `exercise search`.

### Agent ergonomics

These hold for **every** command, old and new, and in **all three formats** unless the row says otherwise. They were checked against the agent CLI standard the maintainer uses for such tools, AXI ([axi.md](https://axi.md)).

| ID  | Requirement                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                         | AXI principle                                                              | hevycli today                                                                                                                                                                     |
| --- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| E1  | Never prompts, never opens a screen, never waits for input unless told to read stdin                                                                                                                                                                                                                                                                                                                                                                                                                                                                | Never prompt                                                               | Met since increment 2                                                                                                                                                             |
| E2  | Three equal formats for every command, `config set` and `version` included: `table`, the human view, `axi` and `json`. Each holds every field, error, warning, count and next step that the others hold; [The three formats](#the-three-formats) has the rules and names the few exceptions. A field without a value is left out, not printed as `null`; README.md and `--help` say so                                                                                                                                                              | One structured format                                                      | JSON and a human view, which has every field of a record but not yet of a list (HEV-690). No TOON. `config set` and `version` print text only                                     |
| E3  | The human view is the default. An agent sets its format once, with `HEVYCLI_OUTPUT_FORMAT=axi` or `config set default-output axi`, or gives `-o axi`. The format never depends on whether the output is a terminal                                                                                                                                                                                                                                                                                                                                  | TOON by default; [left on purpose](#where-this-plan-leaves-axi-on-purpose) | Both settings exist, for `json`, `table` and `plain`                                                                                                                              |
| E4  | Lists are short by default, with `--full` for whole records; see [Short lists](#short-lists)                                                                                                                                                                                                                                                                                                                                                                                                                                                        | Short by default                                                           | JSON lists print every set of every workout. The human view is always short and has no `--full`                                                                                   |
| E5  | Lists give `count`, `page`, `page_count` and `has_more`. With `--all` or another flag that fetches every page, `page` and `page_count` are left out. `axi` and `json` always have them; `--quiet` leaves the line that shows them out of the human view, as today. `workout events` also keeps its `pagination` object, so that scripts still find it                                                                                                                                                                                               | Totals included                                                            | Only `workout events` gives pages                                                                                                                                                 |
| E6  | An empty result says so and exits 0: `count: 0` with an empty list in `axi` and `json`, a sentence in the human view                                                                                                                                                                                                                                                                                                                                                                                                                                | Explicit "no results"                                                      | Met in JSON. The human view prints an empty table for workouts, routines and exercises. `stats progress` without a matching exercise is a `GENERAL_ERROR`; it becomes `NOT_FOUND` |
| E7  | Errors have the same fields in every format and are written in the format that was asked for. In `axi` and `json` they go to stdout, like normal output. In the human view they stay on stderr                                                                                                                                                                                                                                                                                                                                                      | Structured errors on stdout                                                | Structured only with `-o json`, and on stderr                                                                                                                                     |
| E8  | An error's `code` and exit code are enough to decide what to do next, without reading the text; see [Error codes](#error-codes). Both are the same in every format, and the human view shows the code                                                                                                                                                                                                                                                                                                                                               | Exit codes                                                                 | `400`, `409` and `5xx` share `API_ERROR` and exit 1. The human view shows no code                                                                                                 |
| E9  | A rate limit error says that the window is 5 minutes, or 24 hours for new workouts and images, and that Hevy sends no exact time to wait                                                                                                                                                                                                                                                                                                                                                                                                            | Actionable errors                                                          | Met (HEV-690)                                                                                                                                                                     |
| E10 | Lists, creates and errors end with the next commands to run: a `help` list in `axi` and `json`, lines under `Next:` in the human view. They repeat the `-o`, `--config` and filter flags that were given. `--quiet` leaves them out in every format, except from errors. `get` has none, because its output is edited and sent back                                                                                                                                                                                                                 | Next steps                                                                 | Built in JSON, and in the human view after creates and errors. Lists show them to people with the last pull request of increment 3                                                |
| E11 | `--help` on every command has flags with defaults, 2 or 3 examples, the fields and allowed values of its input file, and the limits of the API that matter. The help of `hevycli` itself says how an agent sets its format once. `hevycli --json-help` prints the whole command tree as JSON and starts with the list of commands, because the shell of an agent can cut a long output. After a command or a group, `--json-help` prints that part alone (HEV-716). Help describes the tool and is no result, so it is the same whatever the format | Consistent help                                                            | Met (HEV-690)                                                                                                                                                                     |
| E12 | `--file` reads TOON as well as JSON on every command that takes a file, `--file -` reads stdin, and the help says so. The file can be a workout or routine as `get` printed it, without wrapping it first. A file that is cut off is never sent; see [Input files](#input-files)                                                                                                                                                                                                                                                                    | Usable with flags alone                                                    | JSON only. Standard input and a record without its outer name are built (HEV-690), TOON with its rules (HEV-706) is built and switched off                                        |
| E13 | Unknown flags, arguments, fields and values are refused, and the error lists the valid ones. The error for a wrong `--output` says that `axi` is TOON                                                                                                                                                                                                                                                                                                                                                                                               | Fail on unknown input                                                      | Met for flags and arguments. Not for file fields (K19)                                                                                                                            |
| E14 | hevycli without a command prints the account, the number of workouts and the latest workout. Without a key it prints how to set one                                                                                                                                                                                                                                                                                                                                                                                                                 | Live data, not a help page                                                 | Prints the help                                                                                                                                                                   |

#### The three formats

| Format     | `--output`           | For                       | Layout                                                             |
| ---------- | -------------------- | ------------------------- | ------------------------------------------------------------------ |
| Human view | `table`, the default | A person at a terminal    | Tables and labelled lines, local times, the person's units, colour |
| AXI        | `axi`                | An agent                  | TOON                                                               |
| JSON       | `json`               | Scripts, tools and agents | JSON                                                               |

- **`axi` and `json` are one value in two notations.** Same field names, same order, same types. The TOON is made from the JSON, so a field cannot be in one and not in the other. The one addition is the last line of `workout get` and `routine get` in `axi`, the [end mark](#input-files).
- **Whole numbers beyond 9,007,199,254,740,991 (2^53 − 1) do not fit `axi`,** because the TOON library would change them without a word. The command stops with an error that names the field and says to use `-o json`; after a write, it also says that the write was saved and how to read the record. IDs from Hevy are far smaller today.
- **The human view may lay things out, not leave them out.** `get`, and a list with `--full`, print every field of the record with a label. It has nothing that `axi` and `json` lack, except figures computed from the fields beside them: the duration of a workout, the position of an exercise or set counted from 1, and the number of exercises and sets.
- **A field that only some records have** gets its line or column only when a record in the output has it.
- **Stored values are never rounded or cut.** Titles in lists still end after 30 characters. Three things may look different from the stored value: weights in pounds and computed figures, such as averages, are rounded to one decimal, and times are local, in the format the person has set.
- **What a person rarely needs comes with `--verbose`,** and only this: the time of an error, the commit and build date in `version`, and times to the second with their offset, because the usual format leaves out the seconds. `axi` and `json` always have all of it.
- **`--quiet` leaves out what is not the result.** That is the next steps in every format, except in errors, and in the human view also the line with counts and pages, as today. In `axi` and `json` the counts and pages are fields that programs rely on, so they stay. Progress lines are left out too, as today.
- **A flag that chooses data does the same in every format.** Only `--no-color`, `--verbose` and the count line under `--quiet` concern the human view alone.
- **Progress lines go to stderr** in every format, as today.
- **If the format itself is wrong,** in the flag, the variable or the config file, the error comes in the human view.
- **`version` and `config set` print text today, whatever the format.** In `axi` and `json`, `version` has `version`, `commit` and `built`; `config set` has `set`, the name of the setting, and `validated: true` when a new API key was tried at the API. It never prints the value, which can be that key. For JSON this is new, so it comes with the last pull request.
- **`completion` prints a shell script** in every format, because only a shell reads it. Its errors follow the format.

**`-o plain` stays as it is.** It is not one of the three. Scripts use it because the fields of a line do not move, so every command that prints it today keeps exactly those lines, with errors as text on stderr. It gains neither fields, counts nor next steps, and the help says to use `axi` or `json` for complete data. A command that is new prints the rows of its short list, or the lines of its human view, without borders and colour.

A short list and an error in `axi`:

```text
count: 2
page: 1
page_count: 12
has_more: true
workouts[2]{id,title,start_time,end_time,exercise_count,set_count}:
  a1b2c3d4-e5f6-7890-abcd-ef1234567890,Push Day,"2026-12-17T10:00:00Z","2026-12-17T11:15:00Z",5,18
  b2c3d4e5-f6a7-8901-bcde-f12345678901,Pull Day,"2026-12-15T10:00:00Z","2026-12-15T11:05:00Z",6,21
help[2]: hevycli workout get <workout-id>,hevycli workout list --page 2
```

```text
error:
  code: NOT_FOUND
  message: "workout not found: abc"
  status: 404
  timestamp: "2026-12-31T18:00:00Z"
help[1]: hevycli workout list
```

#### Which AXI rules apply to which format

| AXI rule                       | Human view                         | `axi`            | `json`           |
| ------------------------------ | ---------------------------------- | ---------------- | ---------------- |
| TOON                           | No                                 | Yes              | No               |
| Short lists, `--full`          | Yes                                | Yes              | Yes              |
| Long text cut, with its length | **No**                             | **No**           | **No**           |
| Counts and pages               | In a line below the list           | As fields        | As fields        |
| Explicit empty result          | As a sentence                      | `count: 0`, `[]` | `count: 0`, `[]` |
| Errors with a code             | On stderr                          | On stdout        | On stdout        |
| Exit codes                     | Yes                                | The same         | The same         |
| Next steps                     | Lines under `Next:`                | `help`           | `help`           |
| Help on every command          | The same text, whatever the format | The same         | The same         |

Errors of the human view stay on stderr because that is where people and shells expect them: on stdout, an error would end up in the file or the next command that was meant to get the result. In `axi` and `json` a program reads one stream and finds either the result or the error, as AXI asks. For scripts that read JSON errors from stderr this is a break, and the release notes say so.

#### Short lists

A short record has the names and nesting of the full one, without the long parts, so a script that reads the title of a workout still finds it. The two counts are new. The same fields are in all three formats.

| Command                            | Fields of a short record                                                                                             |
| ---------------------------------- | -------------------------------------------------------------------------------------------------------------------- |
| `workout list`                     | `id`, `title`, `start_time`, `end_time`, `exercise_count`, `set_count`                                               |
| `workout events`                   | `type`, and `workout` with the fields of `workout list` and `updated_at`; or `id` and `deleted_at` for a deleted one |
| `routine list`                     | `id`, `title`, `folder_id`, `updated_at`, `exercise_count`, `set_count`                                              |
| `exercise list`, `exercise search` | `id`, `title`, `type`, `primary_muscle_group`, `equipment`, `is_custom`                                              |
| `folder list`                      | The whole record, which is short already. `--full` changes nothing                                                   |

- **The `stats` commands print figures, not records.** They stay as they are and have no `--full`. Two gaps are left in `stats records`. Its human view shows neither the workout of a record nor the repetitions behind an estimated 1RM; it has one row per record, as a list has, so it gets them together with the lists. And it rounds a stored weight to one decimal in every format, so 62.25 kg is shown as 62.3 kg (HEV-711).
- **A list leaves long fields out, it never cuts them.** While it is short, a next step names `--full`.
- **`--full` prints whole records in every format:** what `-o json` prints today, and in the human view what `get` prints.

#### Input files

- **hevycli finds out by itself whether a file is TOON or JSON.** A file whose first character, after white space, is `{` is JSON. Everything else is TOON, in which no record starts that way. Only an empty file and a JSON value that is no object, such as a list, keep the error they get as JSON: neither holds a record in any format. There is no flag for it, the name of the file does not matter, and stdin works the same.
- **What is sent does not depend on the format.** TOON is turned into the JSON value first, and the same code reads both. `null`, an empty list and a missing field stay three different things.
- **A file that was cut off is never sent.** JSON shows by itself that its end is missing. TOON does not: the row counts protect only lists that have started, so without a rule of our own a routine cut after its title would be sent without exercises. Therefore **a TOON file has to end with an end mark** that names the record, on a line of its own that is not indented: `end_of: routine`, `end_of: workout` or `end_of: exercise`. `workout get` and `routine get` print it in `axi`, so an edited file has it already. Without it the command stops. The error first says that the file may be cut off and has to be checked to its end, and only then shows the line to add: an agent that just adds the line to a file that was cut would send it without its last optional fields, such as the reps of the last set. The help of every command with `--file` names the end mark, so that a file written by hand has it the first time. The mark is not sent to Hevy.
- **An incomplete record is refused** in both formats (K21), whether it was cut or written that way.
- **A workout or routine can stand alone or inside `workout` or `routine`.** `get` prints it alone. Wrapping JSON by hand takes two braces, but wrapping TOON means indenting every line. This builds on the fix for HEV-691, which stops a file without its outer name: such a file is now read as the record itself if it is one, and otherwise the errors of that fix stay. `exercise create` keeps the outer `exercise`, because its field names differ from those that `exercise get` prints.
- **A record that stands alone must be of the right kind,** because a workout and a routine both have `title` and `exercises`. A workout command needs `start_time` and `end_time` in it and refuses `folder_id`. A routine command refuses `start_time`, `end_time`, `routine_id`, `description` and `is_private`. In TOON the end mark has to name the right kind as well.
- **TOON is read strictly.** A list that holds more or fewer rows than it declares is an error, and so is a field given twice. An agent that adds a set corrects the number too.
- **What TOON allows but somebody would not mean is an error** too, because it changes a text without a word. `notes: First\nSecond` without quotes would save a backslash and an `n`, and the second line of a text that was written on two lines would be dropped as an unknown field. So a backslash outside quotes, a field name that Hevy cannot have, such as one with a space, and a field given twice in other capitals stop the command.
- **Three more things that TOON itself would lose or change without a word are refused (HEV-706),** each with a test through the command line:
  - **An unknown field in a TOON file is refused.** The second line of a text, such as `Rest: 90`, looks like one and would be dropped. For TOON files, K19 therefore moved from increment 7 into this one. The name has to fit its level: `reps` belongs to a set, not to an exercise. The read-only fields that `get` prints, such as `index` and `id`, and the end mark are accepted. A field beside the outer `routine` or `workout` is refused too.
  - **A line that starts with `#` after the first field is refused.** It is a comment in TOON and would not be sent, but it can be the second line of a text, or what an agent writes for the exercises it left out. Comments before the first field are allowed.
  - **A text in single quotes is refused,** because TOON keeps them as apostrophes. The library writes a text that really has them without double quotes, so the output adds those.
- **A value of the wrong type is an error, never a guess.** TOON reads an unquoted `100` as a number, so a title of `100` needs quotes, and so does an exercise ID made of digits. The error names the field and says to put the value in double quotes, and shows them: with single quotes, the title would get apostrophes. It does not show names from the Go code.
- **A whole number beyond 2^53 − 1 in a TOON file is an error** that names the field and says to use JSON.
- **The human view cannot be sent back.** The help of each command with `--file` says to start from `get` with `-o axi` or `-o json`.
- **The library** is `github.com/toon-format/toon-go`; [ADR-0004](adr/0004-read-and-write-toon-with-toon-go.md) has the reasons, its limits and the proof.

The end of a routine in `axi`:

```text
    sets[2]{index,type,weight_kg,reps}:
      0,warmup,60,10
      1,normal,102.5,8
end_of: routine
```

#### Where this plan leaves AXI on purpose

- **Long text is not cut, in any format.** AXI shortens it by default. Output from `get` is the starting point of an update, so shortened notes would be saved shortened, and the API has no way to bring the rest back.
- **TOON is not the default.** The maintainer wants the default to be for people. An agent sets its format once.
- **Short lists have up to 6 fields,** where AXI names 3 or 4. An agent needs the times to choose a workout, and the type of an exercise to know what a set of it holds.
- **No session hook.** AXI makes it optional. The agent skill in increment 10 does that job.

#### Error codes

| Situation                         | `code`            | Exit code     | What the agent does                                                 |
| --------------------------------- | ----------------- | ------------- | ------------------------------------------------------------------- |
| Bad flag, argument, value or file | `INVALID_INPUT`   | **2** (was 1) | Correct the command                                                 |
| `400` from the API                | **`API_REFUSED`** | 1             | Correct the content                                                 |
| `401`                             | `INVALID_API_KEY` | 3             | Ask the user for a key                                              |
| `403`                             | `FORBIDDEN`       | 1             | Tell the user: no Hevy Pro, or an account limit                     |
| `404`                             | `NOT_FOUND`       | 6             | Look the ID up again                                                |
| `409`                             | **`CONFLICT`**    | 1             | Update instead of create, or an account limit                       |
| `413`, `415`                      | **`BAD_IMAGE`**   | 1             | Use a smaller or different image                                    |
| `429`                             | `RATE_LIMITED`    | 4             | Wait up to 5 minutes, or up to 24 hours for new workouts and images |
| `5xx`                             | **`API_FAILED`**  | 1             | Try again later; after a write, check first whether it saved        |
| No usable answer                  | `NETWORK_ERROR`   | 5             | As for `5xx`                                                        |

The codes and exit codes are the same in every format. A file that is neither valid JSON nor valid TOON is `INVALID_INPUT`, and the message gives the line. This is built, and an error for a value of the wrong type names the field and its place, for JSON as for TOON (HEV-690).

Codes in bold are new and replace `API_ERROR` in those cases. The error also has a `status` field with the HTTP status when the API answered with an error or a redirect. An answer with a good status that hevycli cannot read (`DECODE_ERROR`) has none. `status` is built (HEV-690). `API_ERROR` stays for any other status. `DECODE_ERROR`, `REDIRECTED` and `GENERAL_ERROR` stay as they are.

### Folded-in work

| ID  | Item                                                               | Decision                                                                                                                                                                                                                                                                                                                                                                         |
| --- | ------------------------------------------------------------------ | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| F1  | Release v0.4.2, HEV-629, pull request #310                         | **First.** It stops hevycli from sending the API key to another host on a redirect. #310 is reviewed and approved                                                                                                                                                                                                                                                                |
| F2  | #143 by alewkinr: local days for `--since` and `--until`           | **Take.** Approved in review; only `CHANGELOG.md` conflicts. It fixes HEV-21, and exact times build on it                                                                                                                                                                                                                                                                        |
| F3  | #144 by alewkinr: weight and reps in the `routine get` table       | **Take.** Approved in review; only `CHANGELOG.md` conflicts. An agent does not need the table, but the work is finished, correct and useful to people                                                                                                                                                                                                                            |
| F4  | #145 by alewkinr: `pinned_notes` in JSON                           | **Take with changes.** It closes the most important read gap. Needs the changelog warning from its review and a rebase over #165, which changed the same type                                                                                                                                                                                                                    |
| F5  | #146 by alewkinr: an agent skill                                   | **Adapt, last.** The right idea, and the update recipes were tested. It describes workarounds and screens that this plan removes, and lacks the 12 new commands, so it is rewritten on top of alewkinr's commits once the commands are final                                                                                                                                     |
| F6  | Issue #142 by alewkinr, same as HEV-11: UTC times in three outputs | **Adapt.** `workout create`, `workout update` and `workout events -o plain` print local time with its offset, such as `2026-12-24T18:00:00-08:00`. That is the same instant, so a script that parses it still works. **The proposed `time_zone` setting is declined:** JSON stays in UTC and is what scripts should use, so the setting would add a second behaviour for no need |
| F7  | Issues #6 and #7 by ntonthat-easygo                                | **No work left.** Both are closed and fixed, by #14 and #9. The write suite keeps a check for each: `routine update` succeeds when the API answers with a list, and routines in a folder can be listed                                                                                                                                                                           |

| ID  | Known bug                                                           | Placed                                                                                                                 |
| --- | ------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------- |
| B1  | HEV-8: lint does not block a merge                                  | Increment 2. The formatting half is already done; what is left is removing `continue-on-error`                         |
| B2  | HEV-11: `workout create` and `update` print UTC                     | Increment 1, with F6                                                                                                   |
| B3  | HEV-21: UTC days in `--since` and `--until`                         | Increment 1, closed by F2                                                                                              |
| B4  | HEV-23: local-time code not covered by tests                        | Increment 1 for the workout list, the events table and the all-time period. Obsolete for the pickers                   |
| B5  | HEV-30: 24 lint findings                                            | Increment 2. The findings in `internal/tui` are obsolete, because the code goes. The rest are fixed                    |
| B6  | HEV-55: fields left out of JSON                                     | `pinned_notes` in increment 1, `media` and `thumbnail_url` in increment 4                                              |
| B7  | HEV-62: decimal `distance_meters` refused                           | Increment 7                                                                                                            |
| B8  | HEV-63: `"folder_id": null` dropped                                 | Increment 7                                                                                                            |
| B9  | HEV-318: no test that `routine get` and `workout get` pass on units | Increment 1, right after F3                                                                                            |
| B10 | HEV-319: does the API return `reps` and `rep_range` together        | Answered in increment 6. If it does, increment 7 makes `routine get` show the range                                    |
| B11 | HEV-643: four corrections to api-parity.md                          | Increment 4. One adds a gap: `"notes": null` on `routine update` is dropped like `folder_id`, which K10 already covers |

## Order

An arrow means "has to be finished first". Increments without an arrow between them can run at the same time.

```mermaid
flowchart TD
    BASE["First step: repository baseline"]
    I0["0: Release v0.4.2"]
    I1["1: Outside contributions"]
    I2["2: Remove the screens"]
    I3["3: Agent contract"]
    I4["4: Complete the existing reads"]
    I5["5: New read commands"]
    STEP(["STEP: maintainer creates the test account"])
    I6["6: Write suite and open questions"]
    I7["7: Fix the existing writes"]
    I8["8: Notes and measurements"]
    I9["9: Images"]
    I10["10: Agent skill and documents"]

    I0 --> I1
    I1 --> I2
    BASE --> I3
    I2 --> I3
    I3 --> I4
    I3 --> I5
    I3 --> I6
    STEP --> I6
    I4 --> I7
    I6 --> I7
    I5 --> I8
    I6 --> I8
    I8 --> I9
    I7 --> I10
    I9 --> I10
```

Why this order:

- **The baseline first.** The maintainer decided on 2026-12-28 that hevycli meets the xRepo repository baseline before new work starts. Increments 0 and 1 were already under way then, and the maintainer had the screens removed at the same time instead of afterwards.
- **Contributions before the removal.** Three pull requests are finished or nearly so. Removing the screens first would make the contributor redo them.
- **Removal before the agent contract.** Otherwise the contract has to be built into code that is about to go.
- **Contract before new commands.** The 12 new commands are then written once, in the final shape.
- **The test account can be made at any time.** The earlier it exists, the less increment 6 waits.

## Releases

| Release      | After increments | Holds                                                                                                                                                                     |
| ------------ | ---------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| v0.4.2       | 0                | The security fix and everything merged since v0.4.1                                                                                                                       |
| v0.5.0       | 1 and 2          | Contributions, local times, the check for notes that disagree, screens removed. Also the repository baseline, with signed releases. **A breaking release**                |
| v0.5.1       | Part of 3        | Incomplete files are refused, `--file -`, records without their outer name, the complete human view, and the fixes for `--no-color` and for output that cannot be written |
| Not numbered | 3                | The agent contract. **A second breaking release**, because it changes the lists and errors of existing commands                                                           |
| v0.6.0       | 4 and 5          | Complete reads                                                                                                                                                            |
| v0.7.0       | 7 and 9          | Complete writes: all 28 operations                                                                                                                                        |
| v0.8.0       | 10               | The agent skill                                                                                                                                                           |

The maintainer decided on 2026-12-30 to publish v0.5.0 without increment 3, knowing that this means two breaking releases instead of one. That decision did not approve increment 3; the one of 2026-12-31 does. On 2027-01-01 the maintainer decided to publish v0.5.1 with the parts of increment 3 that were built and in use on that day. Publishing the release that completes it still needs the maintainer's word. The numbers after v0.5.0 are proposals from before it: increment 3 comes before 4 and 5, so they can move.

What people and scripts notice in the release of increment 3, which its notes list:

- **With the default output:** lists gain columns, a count line and next steps, titles are no longer cut, and errors show their code. v0.5.1 already shows every field in `get`, `create` and `update`. `--quiet` leaves out the count line, as today, and the next steps. Errors stay on stderr.
- **With `-o json`:** lists are short unless `--full` is given. Errors move from stderr to stdout. `help`, `page`, `page_count` and `has_more` are new fields; `--quiet` leaves out `help`. `version` and `config set` print JSON instead of text. Everything else keeps its name and place.
- **With `-o plain`:** results keep their lines. Exit codes and the text of some errors change.
- **In every format:** `exercise search` matches the words of the query in any order, so it can find more. A wrong flag, argument, value or file exits with 2 instead of 1, and some errors have new codes.
- **In input files:** TOON is read as well as JSON, and a workout or routine without its outer name is accepted. What v0.5.1 already has for JSON files is not new in this release: incomplete records are refused (K21, HEV-695), and `--file -` and a record without its outer name are read (HEV-690). The notes of v0.5.1 say so.

Increment 7 makes some input files an error that were accepted before (K5, K6, K9, K19). The notes of its release list them. K20 does the same in v0.5.0.

## Increments

### First step: Repository baseline

- **Scope:** every file, command and setting that the xRepo repository baseline asks for: the documents under `docs/`, `CONTRIBUTING.md`, `SECURITY.md` and `CODEOWNERS`; the commands in the Makefile; secret scanning on GitHub and in CI; private vulnerability reports. AGENTS.md describes the repository, and the rules for contributing move to CONTRIBUTING.md. PRD.md becomes [PRD-0001](prd/PRD-0001-hevycli.md).
- **Out of scope:** any change to what hevycli does. The controls that cannot be met yet are [exceptions](policy/repository-policy.md#exceptions).
- **Depends on:** no other increment. It merges after increment 2, because both change the same documents.
- **Requirements touched:** D1.
- **Exit evidence:**
  - Test method: `make build`, `test`, `lint`, `scan`, `package`, `smoke`, `version` and `docs` pass in a fresh clone, and CI runs them. The secret scan was shown to fail on a made-up key, and the document check on a missing file, a broken link and a template marker.
  - GitHub reports secret scanning, push protection and private vulnerability reports as enabled, and no error in `CODEOWNERS`.
  - Every unmet control has an exception with an owner, a task and an end date.
- **Status:** done, HEV-651. The controls that are not met are exceptions.

### Increment 0: Release v0.4.2

- **Scope:** merge pull request #310, tag v0.4.2, publish.
- **Out of scope:** any other change. The screens are still in this release.
- **Depends on:** no other increment. Choice 1.
- **Requirements touched:** F1.
- **Exit evidence:**
  - Test method: `make e2e-live` passes on the tagged commit, except for the known local-day failure (HEV-21).
  - The GitHub release has every archive and the checksums. Homebrew and Scoop serve 0.4.2. `hevycli version` prints 0.4.2 after a Homebrew upgrade.
- **Status:** done, HEV-629. v0.4.2 was published on 2026-12-27.

### Increment 1: Outside contributions

- **Scope:** merge #143 and #144, then #145 with its changes. Build the check for notes that disagree (K20) before the next release. Answer issue #142 and build the local times. Add the missing tests (HEV-23, HEV-318). Tell alewkinr on GitHub what this plan means for #146.
- **Out of scope:** `media`, `thumbnail_url`, exact times in `--since`, #146 itself.
- **Depends on:** increment 0.
- **Requirements touched:** K1, K2, K4, K7 and K8 (the `pinned_notes`, local day and table parts), K20, F2, F3, F4, F6, B2, B3, B4, B6 (`pinned_notes`), B9, D1.
- **Exit evidence:**
  - Test method: tests with `TZ` set to Tokyo, Los Angeles and UTC, and raw JSON from a fake server. Each new test is shown to fail without its change.
  - `get`, edit only `notes`, `update` stops with an error and sends nothing, for a workout and a routine. The same file without the edit is sent. The live suite checks, by reading only, that the notes the API returns agree by this rule.
  - `make e2e-live` passes completely, including `workout list` for one local day, which fails today.
  - #143, #144, #145 and #142 are closed, with alewkinr as author of the merged commits.
- **Status:** done. Its release is v0.5.0.
  - Done: #143, #144 and #145 are merged with alewkinr as author, #142 is answered and closed, the local times are built (HEV-11), the missing tests are added (HEV-23, HEV-318), and K20 is built for `workout update` and `routine update` (HEV-663) and for `workout create` and `routine create` (HEV-676).
  - Checked on the real account, by reading only, on 2026-12-30: every exercise with pinned notes agrees by the rule of K20. None has more than one note, so how the API joins several is still not shown. The live suite now has this check, and the complete suite passed with it on 2026-12-30.
  - alewkinr was told on GitHub on 2026-12-29 what this plan means for #146.

### Increment 2: Remove the screens

- **Scope:** delete X1 to X6. Make lint block a merge. Update PRD.md (goal 4, section 8, roadmap phase 4 and the webhook lines), README.md, the lint row in AGENTS.md, `e2e/guard.go` and the `internal/tui` path in `ci.yaml`. Move the pseudo-terminal test helper `internal/tui/ttytest` out of `internal/tui` first, because the test below needs it. Close the tasks and pull requests under [What the removal makes obsolete](#what-the-removal-makes-obsolete).
- **Out of scope:** new output formats or error codes.
- **Depends on:** increment 1. Choice 5.
- **Requirements touched:** X1 to X6, E1, K11 (no screen), B1, B4 (pickers obsolete), B5, D1.
- **Exit evidence:**
  - Test method: one test runs every command in the tree in a pseudo-terminal without arguments and fails if it does not end by itself within a few seconds.
  - `internal/tui` is gone, and `go.mod` names neither `bubbletea` nor `bubbles`.
  - The lint job has no `continue-on-error` and is green. A pull request with a deliberate finding was shown to fail.
  - `make e2e-live` passes.
- **Status:** done, HEV-650. Its release is v0.5.0.

### Increment 3: Agent contract

- **Scope:** E2 to E13 for all existing commands: the three formats, a complete human view, short lists, page counts, errors, exit codes, rate limit text, next steps, help, `--json-help`, TOON input and stdin. Refusing incomplete records (K21) in TOON files as well; for JSON it is built (HEV-695). Also the local changes to `exercise list` and `exercise search`: `--custom` and matching words in any order.
- **Out of scope:** API fields that hevycli does not print in JSON today, new commands, and refusing unknown file fields (increment 7, because it changes writes). Any change to `-o plain`.
- **Depends on:** increment 2, and the fix for HEV-691, a bug fix outside the increments. Choices 2 and 3, both decided.
- **Requirements touched:** E2 to E12, E13 (flags, arguments and values), D1, and K1, K7, K11 and K14 (page counts), K2, K4 and K8 (every field in the human view), K3, K15, K16, K17, K18, K21.
- **One increment, one release, several pull requests.** Split into two increments, it would either release a format that is not equal yet or break scripts twice. The order inside it keeps `main` fit for release, in case a fix cannot wait:
  1. K21, on its own. Built for JSON files ahead of the rest (HEV-695). It makes some files an error, as the fix for HEV-691 does. A release that contains it says so.
  2. What only adds: the shared output code, the complete human view, help and next steps, and `axi` and TOON input, **both switched off**.
  3. What a script can prepare for: `page`, `page_count` and `has_more` in JSON, and `--full`, while lists are still long.
  4. Last and together: short lists, errors on stdout, the new error and exit codes, and `axi` and TOON input switched on.
- **The human view changes in two steps.** What only adds lines and columns is built. What moves or changes something that a script may read comes with the last pull request:
  - Every view with one row per record: the lists, `exercise search`, `workout events` and `stats records`. They get whole titles, the missing fields, page counts, a sentence when empty, and `--full`.
  - Further lines of notes and descriptions are indented. Notes that an exercise has separately are no longer shown a second time as one text.
  - The next steps below those views. Scripts that read the rows up to the count line would read them too. They are built and switched off.
  - `Created` and `Updated` of `routine get` and `folder get` show the time too, without `--verbose`.
  - The columns Weight, Reps and RPE are left out when no set has a value.
  - `stats summary` shows computed figures with one decimal. Some have none today.
  - With the setting `color: false`, tables keep the space around their cells, as they do with `--no-color`.
- **Switched off means refused.** Until the last pull request, `axi` is an unknown value for `--output`, `HEVYCLI_OUTPUT_FORMAT` and `config set`, a TOON file is an error, and help and documents mention neither. Only the tests build hevycli with both on. So no release can contain an `axi` that is not equal yet and changes later.
- **Exit evidence:**
  - Test method: **one table-driven test walks the whole command tree and runs every command in all three formats** against a fake server: a result, an empty result, a list with more pages, a list with `--full`, and an error. A command without a case fails the test, so one added later cannot leave a format out.
  - **`axi` against `json`:** read back, `axi` has the same values as `json`, apart from the end mark. Reading back loses the order of fields, so the order is tested on the text: the names in the headers and lines of `axi`, from top to bottom, are those of the JSON in its order. Some records with their complete `axi` text are in the test too, written by hand and not by the library.
  - **The human view against `json`, in both directions.** The test has one table that gives, for every field, its label and how its value is shown. A field without an entry fails.
    - _Nothing is missing:_ for every field of the JSON, the label is there with the value beside it. Label and value are looked for together, because a `yes`, a set type or a small number alone could belong to anything.
    - _Nothing is extra:_ every label and column in the human view is in the table, or is one of the computed figures named under [The three formats](#the-three-formats).
    - _Values that look different_ are compared by the rule in the table: a time as the same instant in the test's own time zone, which is not UTC; `true` and `false` as yes and no; an `index` as the position counted from 1; a computed figure after the same rounding. The test uses kilograms and compares stored weights exactly. One more test covers pounds and their rounding.
    - It runs with `--verbose`. A second run without it shows that only the three things named there are missing.
  - The exit code is the same in all three formats, and result and error are on the right stream with nothing else on stdout. With `--quiet`, `axi` and `json` lose only `help`, and the human view only the count line and the next steps. The help has examples and names the three formats, and `--json-help` lists the command.
  - **Round trip:** for `workout` and `routine`, a full record with notes, an empty list, a `null`, a rep range, a superset, decimals, and text that looks like a number is read with `get`, edited and sent back, once as TOON and once as JSON, from a file and from stdin, alone and wrapped. The fake server receives the same bytes each time. `exercise create` gets the same test with a file written by hand.
  - **Cut files:** a routine and a workout in TOON, alone and wrapped, with sets as a table and as a list, are cut after every line and after every byte. Every cut that loses more than the final line break is refused, and nothing is sent.
  - A workout given to a routine command is refused, and the other way round, alone, wrapped, as TOON and as JSON. A whole number of 2^53 is refused, and 2^53 − 1 comes through unchanged.
  - The format is the same with and without a terminal, and the flag, the variable and the config file each select it, in that order.
  - Output of `-o plain` is compared with recorded output of v0.5.0 and has not changed.
  - A fake server returns `400`, `401`, `403`, `404`, `409`, `413`, `415`, `429` and `500`; each gives the code and exit code in the table above, in all three formats.
  - An agent that is given only the binary and `--json-help` finds the last workout and one exercise's ID without a failed command, once with `axi` and once with `json`.
  - `make e2e-live` passes, with the suite adapted to the new output. It compares all three formats with the API.
  - The AXI checklist is filled in on the pull request, with only the deviations named in this plan.
- **Status:** approved by the maintainer on 2026-12-31, with the three formats and short lists. Under way. Built, for JSON files: K21 (HEV-695), and `--file -` and records without their outer name from E12 (HEV-690). Built and switched off: `axi` output of every command, equal to its JSON, and TOON files with their end mark; with the rules of HEV-706. Built and in use: the human view of every record and figure, except what the scope above keeps for the last pull request, with the test that compares it with JSON in both directions; `--no-color` for tables (HEV-710); and an error when the output cannot be written (HEV-708). All of that which is in use is in v0.5.1. Built and in use since then: next steps, except below lists in the human view (E10); the help of every command and `--json-help` (E11), for one command or group too (HEV-716); the rate limit text (E9), the `status` of an error, and the line or field in errors about a file; and `--custom` and words in any order in `exercise search` (K11, K17). Still to come from the local changes: 100 exercises by default (K11), and a search that says in words when more matches exist (K17). What is not in v0.5.1 comes in a later breaking release.

### Increment 4: Complete the existing reads

- **Scope:** print `media` and `thumbnail_url`. Accept an exact time in `--since` and `--until`. Correct api-parity.md (HEV-643).
- **Out of scope:** new commands, writes.
- **Depends on:** increment 3.
- **Requirements touched:** K1, K2, K4, K11, K12, B6 (`media`, `thumbnail_url`), B11, T1, D1.
- **Exit evidence:**
  - Test method: raw JSON from a fake server, and the live read-only suite. The suite's list of fields that hevycli leaves out is empty, and from now on a left-out field fails it.
  - `workout events --since <time of the newest event>` returns nothing older than that time, on the fake server and live.
- **Status:** not started.

### Increment 5: New read commands

- **Scope:** `user info`, `exercise history`, `exercise note list`, `measurement list`, `measurement get`, and what hevycli prints without a command.
- **Out of scope:** adding or changing notes and measurements.
- **Depends on:** increment 3.
- **Requirements touched:** N2, N3, N7, N8, N12, E14, E2 to E13 for the new commands, T1, D1.
- **Exit evidence:**
  - Test method: fake server for errors, paging and empty results; live read-only suite for real data. Each command is on the allowlist in `e2e/guard.go` and compared field by field with the API's answer.
  - Where the real account has no data, such as pinned notes, the pull request says so, and increment 8 covers it on the test account.
- **Status:** not started.

### Increment 6: Write suite and open questions

- **Scope:** the write suite against the test account, with its guards, as described under [Testing strategy](#testing-strategy). Run the existing write commands in it. Answer the open questions and record the answers in api-parity.md. Add the rules for the suite to CONTRIBUTING.md.
- **Out of scope:** fixing what it finds; that is increment 7.
- **Depends on:** increment 3, and the maintainer's STEP.
- **Requirements touched:** T2, T3, T4, B10, F7 (the two checks), D1.
- **Exit evidence:**
  - Test method: the guards are unit tested against a fake server. A wrong user name, a workout without the test prefix, or the key of the read-only suite each stop the suite before any request other than `GET`.
  - `make e2e-write` runs every existing write command and reads the result back.
  - Each open question in api-parity.md has an answer with a date, or the reason it cannot be answered.
- **Status:** blocked on the STEP.

### Increment 7: Fix the existing writes

- **Scope:** K5, K6, K9, K10, K13 and K19.
- **Out of scope:** new commands. Changing a single set without sending the whole workout, which the API does not offer.
- **Depends on:** increments 4 and 6. The round trip from `get` to `update` needs complete reads, and the answers decide some behaviour.
- **Requirements touched:** K5, K6, K8 (rep range, if B10 needs it), K9, K10, K13, K19, E13 (file fields), T2, D1, B7, B8, B10.
- **Exit evidence:**
  - Test method: write suite on the test account, plus a fake server that records the exact request.
  - `get`, then `update` with the unchanged output (plus the privacy setting for a workout), changes nothing except timestamps and note IDs. Tested with several notes, a superset, a rep range, a decimal distance and a custom metric.
  - A routine is moved out of its folder with `--folder none` and with `"folder_id": null`.
  - If open question 1 shows that leaving out `notes` deletes them, `routine update` refuses a file that does not mention `notes`, as `workout update` does for privacy.
- **Status:** blocked on increment 6.

### Increment 8: Notes and measurements

- **Scope:** `exercise note add`, `update` and `delete`; `measurement add` and `update`.
- **Out of scope:** images. Deleting a measurement, which the API does not offer.
- **Depends on:** increments 5 and 6. Choice 4.
- **Requirements touched:** N4, N5, N6, N9, N10, E2 to E13 for the new commands, T2, D1.
- **Exit evidence:**
  - Test method: write suite on the test account. Notes: add, list, update, delete, and list again to show it is gone. Measurements: add, add again and get `CONFLICT`, update one field, and read back that the others are unchanged.
  - Every measurement field is written and read back once.
- **Status:** blocked on increment 6.

### Increment 9: Images

- **Scope:** `workout image add` and `measurement image add`. The client sends a content type other than JSON for the first time.
- **Out of scope:** removing or reading back image files. Resizing before the upload.
- **Depends on:** increment 8.
- **Requirements touched:** N1, N11, E2 to E13 for the new commands, T2, D1.
- **Exit evidence:**
  - Test method: write suite on the test account with small generated JPEG, PNG and WebP files, never a photo of a person. A fourth image on a workout, a text file and a file over 10 MB each give the right error, the last two without a request.
  - The [coverage table](api-parity.md#coverage-at-a-glance) shows all 28 operations as covered.
- **Status:** blocked on increment 6.

### Increment 10: Agent skill and documents

- **Scope:** the skill from #146, rewritten for the final commands on top of alewkinr's commits. README.md and the product requirements describe the finished tool.
- **Out of scope:** new behaviour.
- **Depends on:** increments 7 and 9. Choice 6.
- **Requirements touched:** F5, D1.
- **Exit evidence:**
  - Test method: a test compares every command and flag named in the skill, README.md and the product requirements with the real command tree. An agent that is given only the skill then does four tasks on the test account: log a workout, raise the weights of a routine, record a body weight, and pin a note.
  - #146 is merged, or closed with a link to the merged version.
- **Status:** not started.

## Where each requirement lands

Every requirement appears here. Where one is split, the increment that finishes it is in bold.

| Requirement                                         | Increment                                           |
| --------------------------------------------------- | --------------------------------------------------- |
| K1 `workout list`                                   | 1, 3, **4**                                         |
| K2 `workout get`                                    | 1, 3, **4**                                         |
| K3 `workout count`                                  | **3**                                               |
| K4 `workout events`                                 | 1, 3, **4**                                         |
| K5 `workout create`                                 | **7**                                               |
| K6 `workout update`                                 | **7**                                               |
| K7 `routine list`                                   | 1, **3**                                            |
| K8 `routine get`                                    | 1, **3**; 7 if B10 needs it                         |
| K9 `routine create`                                 | **7**                                               |
| K10 `routine update`                                | **7**                                               |
| K11 `exercise list`                                 | 2, 3, **4**                                         |
| K12 `exercise get`                                  | **4**                                               |
| K13 `exercise create`                               | **7**                                               |
| K14 `folder list`                                   | **3**                                               |
| K15 `folder get`                                    | **3**                                               |
| K16 `folder create`                                 | **3**                                               |
| K17 `exercise search`                               | **3**                                               |
| K18 `stats`                                         | **3**                                               |
| K19 unknown fields refused                          | **7**; for TOON files **3** (HEV-706)               |
| K20 notes that disagree                             | **1**                                               |
| K21 incomplete records refused                      | **3**; built for JSON before it (HEV-695)           |
| N1 `workout image add`                              | **9**                                               |
| N2 `exercise history`                               | **5**                                               |
| N3 `exercise note list`                             | **5**                                               |
| N4 `exercise note add`                              | **8**                                               |
| N5 `exercise note update`                           | **8**                                               |
| N6 `exercise note delete`                           | **8**                                               |
| N7 `measurement list`                               | **5**                                               |
| N8 `measurement get`                                | **5**                                               |
| N9 `measurement add`                                | **8**                                               |
| N10 `measurement update`                            | **8**                                               |
| N11 `measurement image add`                         | **9**                                               |
| N12 `user info`                                     | **5**                                               |
| X1 to X6 screens and prompts                        | **2**                                               |
| E1 no prompts                                       | **2**                                               |
| E2 to E12 agent contract, existing commands         | **3**                                               |
| E13 unknown input refused, existing commands        | 3, **7** (file fields)                              |
| E2 to E13 agent contract, new commands              | 5, 8, **9**                                         |
| E14 no command given                                | **5**                                               |
| F1 v0.4.2                                           | **0**                                               |
| F2, F3, F4 pull requests #143, #144, #145           | **1**                                               |
| F5 pull request #146                                | **10**                                              |
| F6 issue #142                                       | **1**                                               |
| F7 issues #6 and #7                                 | None needed; checks kept in **6**                   |
| B1 HEV-8                                            | **2**                                               |
| B2 HEV-11                                           | **1**                                               |
| B3 HEV-21                                           | **1**                                               |
| B4 HEV-23                                           | **1**; pickers obsolete in 2                        |
| B5 HEV-30                                           | **2**                                               |
| B6 HEV-55                                           | 1, **4**                                            |
| B7 HEV-62                                           | **7**                                               |
| B8 HEV-63                                           | **7**                                               |
| B9 HEV-318                                          | **1**                                               |
| B10 HEV-319                                         | 6, **7**                                            |
| B11 HEV-643                                         | **4**                                               |
| T1 read-only suite covers every read                | 4, **5**                                            |
| T2 write suite                                      | 6, 7, 8, **9**                                      |
| T3 guards of the write suite                        | **6**                                               |
| T4 open questions answered                          | **6**                                               |
| D1 README, PRD, AGENTS and skill match the commands | 1 to 9, each for what it changes; **10** checks all |

## What the removal makes obsolete

The project manager closes these when increment 2 merges. Nobody works on them before that.

**Pull requests:** close both without merging.

| Pull request | About                                                             | Task    |
| ------------ | ----------------------------------------------------------------- | ------- |
| #308         | `routine builder` shows the number of exercises twice             | HEV-621 |
| #311         | The closing summary of `workout start` disappears from the screen | HEV-624 |

**Tasks:** 27 are open. The fix for 4 of them is already merged, so those can close as done today. The other 23 close as obsolete.

| Task    | Screen                              | About                                                  | Closes as            |
| ------- | ----------------------------------- | ------------------------------------------------------ | -------------------- |
| HEV-521 | All screens                         | Text of exactly 256 bytes not shown until the next key | Done, #264 merged    |
| HEV-522 | All screens                         | A key cut at the read buffer acts as typed text        | Obsolete             |
| HEV-527 | All screens                         | A late terminal colour reply is typed into the screen  | Obsolete             |
| HEV-576 | `workout start`                     | Fewer exercises shown in a taller terminal             | Done, #297 merged    |
| HEV-584 | `routine builder`                   | Stray `…` below a list title                           | Obsolete             |
| HEV-589 | `routine builder`                   | Item count cut without `…`                             | Obsolete             |
| HEV-591 | Search-and-select prompt            | Title and count cut without `…`                        | Done, #306 merged    |
| HEV-599 | Select prompt                       | Only one option in a short terminal                    | Obsolete             |
| HEV-607 | `workout start`                     | Empty rows when a long name wraps                      | Obsolete             |
| HEV-609 | Select prompt                       | Stray `…` below its title                              | Obsolete             |
| HEV-611 | Search-and-select prompt            | "No items." cut without `…`                            | Obsolete             |
| HEV-614 | Exercise search screen              | Page marker cut without `…`                            | Done, #309 merged    |
| HEV-615 | Exercise search screen              | Fewer exercises shown in a taller terminal             | Obsolete             |
| HEV-616 | Select and search-and-select prompt | Fewer options shown in a taller terminal               | Obsolete             |
| HEV-618 | Text prompt                         | Placeholder cut without `…`                            | Obsolete             |
| HEV-621 | `routine builder`                   | Number of exercises shown twice                        | Obsolete, close #308 |
| HEV-622 | `workout start`                     | Closing summary drops its top lines                    | Obsolete             |
| HEV-623 | `workout start`                     | "Workout cancelled." cut without `…`                   | Obsolete             |
| HEV-624 | `workout start`                     | Closing summary disappears                             | Obsolete, close #311 |
| HEV-627 | Exercise search screen              | "1 exercises found"                                    | Obsolete             |
| HEV-628 | `routine builder`                   | "No items." cut without `…`                            | Obsolete             |
| HEV-633 | Select and search-and-select prompt | Page marker cut without `…`                            | Obsolete             |
| HEV-634 | `routine builder`                   | Page marker cut without `…`                            | Obsolete             |
| HEV-635 | Select prompt                       | Key help cut without `…`                               | Obsolete             |
| HEV-636 | Text prompt                         | Bottom line of its box lost on closing                 | Obsolete             |
| HEV-637 | Text prompt                         | Part of an earlier frame stays after a resize          | Obsolete             |
| HEV-640 | Search-and-select prompt            | Search box placeholder cut without `…`                 | Obsolete             |

Four review tasks are also still open although their pull requests are merged: HEV-535 (#264), HEV-605 (#297), HEV-630 (#306) and HEV-639 (#309). They close as done. HEV-638, the review of #310, has given its verdict and closes with increment 0.

## Testing strategy

### The real account is read-only, forever

The maintainer's Hevy account is personal training history. **Nothing is ever created, updated or deleted on it**, by a test, a script or a command run by hand. Most of what a write leaves there could never be removed, because the API can delete only pinned notes.

### Three levels

| ID  | Level                | Runs against                 | Proves                                                    | When                                                      |
| --- | -------------------- | ---------------------------- | --------------------------------------------------------- | --------------------------------------------------------- |
|     | Unit and fake server | `httptest` with raw JSON     | What hevycli sends, and what it does with each answer     | Every pull request, in CI                                 |
| T1  | Live, read-only      | The real account, `GET` only | That every read command matches the API                   | Review of any change to API calls or output, and releases |
| T2  | Live, writes         | The test account             | That every write does what it reports, by reading it back | Review of any change to a write, and releases             |

- **All three formats get the same tests** at every level. A check that reads only one format does not count for the others.
- **T1 exists:** `make e2e-live`, described in [CONTRIBUTING.md](../CONTRIBUTING.md#live-read-only-tests). It takes the key from 1Password through `op run`, and its allowlist stops anything that is not a read. New read commands join the allowlist, and write commands never do.
- **T2 is new:** `make e2e-write`. No change to what a write sends merges before it has passed there. A fake server cannot show what Hevy does with a request.

### Guards of the write suite

T3. All of these are checked before the first write, and any failure stops the suite:

- **Its own variables.** It reads `HEVYCLI_TEST_API_KEY` and `HEVYCLI_TEST_USERNAME`, never `HEVYCLI_API_KEY` and never a config file. If the test key and `HEVYCLI_API_KEY` are the same, it stops.
- **The right account.** `GET /v1/user/info` has to return the expected user name.
- **Only test data in it.** The 10 newest and the 10 oldest workouts all have titles that start with `hevycli-test`. A real account fails this even if both variables were filled in wrongly.
- **Its own build tag,** so that `go test ./...` and `make e2e-live` can never start it.

What it creates cannot be deleted, so it creates little: one workout, routine, folder and custom exercise per run. Everything else updates those. Workouts are private. Measurements use the next past date without an entry. A run stays far below the tightest limits, 20 routine updates and 20 new folders in 5 minutes.

### What the maintainer has to do

**STEP.** An agent cannot do this, because it needs a new identity and a payment.

1. Create a second Hevy account with an email address that the real account does not use. Set its profile to private and its units to kilograms and centimetres.
2. Subscribe that account to Hevy Pro. The API needs it. The price was not checked for this plan.
3. Signed in as the **test** account, create an API key at [Hevy's developer settings](https://hevy.com/settings?developer).
4. Save the key in 1Password as a new item next to the existing key, named `Hevy Test API Key`: the key as password, the account's user name as user name.
5. Log nothing in it by hand. The suite stops if it finds a workout that it did not make.
6. Later, once, during increment 6: open the Hevy app as the test account and answer four short questions about what it shows. The session prepares the data and asks all four together.

**Waiting on it:** increments 6, 7, 8 and 9 in full, and 10 because it follows them. Increments 0 to 5 do not wait.

### How the open questions get answered

T4. The numbers are those in [api-parity.md](api-parity.md#open-questions). "Raw" means a request sent by the suite itself, because hevycli refuses to send it.

| No. | Question                                             | How                                                                                                                                               | Needs a look in the app |
| --- | ---------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------- |
| 1   | Does `routine update` without `notes` delete them?   | Create two routines with notes, update one without `notes`, compare. Also with `"notes": null`                                                    | Yes                     |
| 2   | Do rep ranges from the API show as blank?            | Create a routine with `rep_range` only, and one with `reps` too                                                                                   | Yes                     |
| 3   | Are `reps` and `rep_range` returned together?        | Read back both routines from question 2                                                                                                           | No                      |
| 4   | What does `"exercises": null` do?                    | Raw create and update of a test workout and routine, then read back                                                                               | No                      |
| 5   | Does `workout update` keep images?                   | Upload a generated image, update the workout, read back `media`                                                                                   | No                      |
| 6   | What does an update without `is_private` do?         | Raw update of a private workout. The status shows whether it fails; the app shows whether it became public                                        | Yes                     |
| 7   | Is the routine limit `403` or `409`?                 | **Cannot be answered there.** The limit is for free accounts, and the API key needs Pro. hevycli handles both: the text of either names the limit | No                      |
| 8   | Does creating an exercise return a number or a UUID? | Create one custom exercise and look at the raw answer                                                                                             | No                      |
| 9   | Which unit do waist, hips and the others use?        | Write a value through the API, compare it with what the app shows in centimetres                                                                  | Yes                     |
| 10  | Will `/v1/webhook-subscription` stay?                | **Not needed.** hevycli gets no webhooks, and no test can predict it                                                                              | No                      |

The same runs settle three details this plan depends on: whether a decimal `distance_meters` is accepted after all, whether the API joins several `pinned_notes` into `notes` with white space only, as K20 assumes, and whether a measurement update really clears what is left out (N10).

## Choices for the maintainer

Approving the plan accepts the recommendations. Each can also be changed on its own. **Choices 1 and 5 are carried out as recommended:** v0.4.2 is published, and `config init` is removed. **Choices 2 and 3 are decided since 2026-12-31**, 2 differently from what was recommended. **Choices 4 and 6 are open.**

1. **When to release v0.4.2.** Recommended: **now, before the rest of the plan is discussed.** It is a security fix, it is approved, and nothing else here changes it. Waiting leaves users with a version that can send their key to another host.
2. **The default output.** Decided by the maintainer on 2026-12-31: **human friendly by default, AXI (TOON) for agents, JSON third, and all three supported equally.** The recommendation was JSON by default without TOON; it is replaced. The cost: an agent that does not set its format gets the human view, so the help tells it how, and every command is built and tested in three formats. See [ADR-0003](adr/0003-three-equal-output-formats.md).
3. **Short lists.** Decided with the same approval, which named it: **yes, with `--full` for whole records.** `workout list` then prints ID, title, times and the number of exercises and sets instead of every set of 10 workouts. The cost: scripts that read sets from a list need `--full`.
4. **`measurement update`.** Recommended: **read first and change only the fields given.** The API itself clears everything left out, so recording only a new weight would erase that day's other measurements. Clearing a field stays possible by giving it as `null` in a file. The cost: one more request, and hevycli does more than the bare API call.
5. **`config init`.** Recommended: **remove it.** It consists only of prompts. `config set` already creates the file, and `config set api-key -` will read the key from stdin, which keeps it out of the shell history. The cost: setup instructions elsewhere that name `config init` stop working; the error says what to use.
6. **What the agent skill says about writes.** Recommended: **ask the user before a write, unless the user has given standing permission.** #146 asks before every write, which stops an unattended trainer. Never asking is risky, because most writes cannot be deleted.
