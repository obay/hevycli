# hevycli build plan

How hevycli gets from today's code to a complete gateway between an AI agent and Hevy. Written 2026-12-26 against `main` at `9f1c7e5`. Nothing in it is built until the maintainer has approved it.

## Direction

The maintainer decided on 2026-12-26:

- **hevycli is not an interactive tool.** It is the gateway an AI agent, for example a cloud agent acting as a personal trainer, uses to fill in the Hevy app for its user. The interactive screens are removed.
- **It reflects the Hevy API correctly and completely.** Every operation in the API specification gets its own named, tested command.
- **No raw `hevycli api` command** that passes any request through.
- **No webhooks.** A command-line tool is not a server. `workout events --since` is how an agent notices a finished workout.

What the API offers, and every gap named below, comes from [api-parity.md](api-parity.md). Where the two disagree, that document is right about the API and this one about what gets built.

## Summary

- **Commands:** the 16 that call the API stay and get fixed, 12 are added, and all 28 operations are then covered. 3 screens and every prompt go.
- **First step:** [the repository baseline](#first-step-repository-baseline), added on 2026-12-28. It comes before every increment that is not finished, except the removal of the screens, which runs beside it.
- **Order:** 11 increments, 0 to 10. The security release goes first, then the outside contributions, then the removal, and only then new work.
- **Blocked on the maintainer:** increments 6 to 9 need a separate Hevy Pro test account, which only the maintainer can create. See [What the maintainer has to do](#what-the-maintainer-has-to-do).
- **Not blocked:** increments 0 to 5, which hold every read command.
- **Where it stands:** increments 0, 1 and 2 and the repository baseline are done. v0.5.0 holds increments 1 and 2. **Increment 3 and everything after it is not approved.**
- **To decide:** 4 of the 6 choices, each with a recommendation, under [Choices for the maintainer](#choices-for-the-maintainer). Choices 1 and 5 are carried out.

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
| K5  | `workout create`  | Accept a decimal `distance_meters`. Refuse a file without `start_time`, `end_time` or `exercises`, which today is sent as `""` or `null`. Refuse an `rpe` other than 6, 7, 7.5, 8, 8.5, 9, 9.5 or 10, and list those values in the error                                                                   |
| K6  | `workout update`  | As K5. Add `--private` and `--private=false`; only `create` has the flag today. Keep refusing an update that does not state the privacy                                                                                                                                                                    |
| K7  | `routine list`    | Print `pinned_notes`, `page` and `page_count`                                                                                                                                                                                                                                                              |
| K8  | `routine get`     | Print `pinned_notes`. Show weight, reps, rest time, distance and duration in the table                                                                                                                                                                                                                     |
| K9  | `routine create`  | Accept a decimal `distance_meters`. Refuse a file without `exercises`. Refuse `rpe` on a set, which the API does not allow and hevycli drops today                                                                                                                                                         |
| K10 | `routine update`  | As K9. Send `"folder_id": null` and `"notes": null` instead of dropping them. Add `--folder <id>` and `--folder none`. Do not lose the routine's own `notes` without saying so                                                                                                                             |
| K11 | `exercise list`   | Print `thumbnail_url`, `page` and `page_count`. Never open a screen. Show 100 by default, which is still one request. Add `--custom` for custom exercises only, filtered locally over every page                                                                                                           |
| K12 | `exercise get`    | Print `thumbnail_url`                                                                                                                                                                                                                                                                                      |
| K13 | `exercise create` | Add `--other-muscles`. Check type, equipment and muscle values before sending                                                                                                                                                                                                                              |
| K14 | `folder list`     | Print `page` and `page_count`                                                                                                                                                                                                                                                                              |
| K15 | `folder get`      | No API gap                                                                                                                                                                                                                                                                                                 |
| K16 | `folder create`   | No API gap                                                                                                                                                                                                                                                                                                 |
| K17 | `exercise search` | Stays local. Add `--custom` for custom exercises only. Say when more matches exist than were printed. Match the words of the query in any order: today `incline press` misses `Incline Bench Press (Dumbbell)`, and an agent that finds nothing may create a duplicate exercise that the API cannot delete |
| K18 | `stats` commands  | Stay local, with the same calculations. The help says that `exercise history` gives the exact sets of one exercise, while `stats` matches on part of the title                                                                                                                                             |

Two rules cover every write that takes a file:

- **K19, unknown fields:** a field name hevycli does not know stops the command. Today it is dropped and the command reports success. The read-only fields that `get` prints, such as `index` and `id`, are accepted and not sent, so output from `get` can be edited and sent back.
- **K20, notes that disagree:** once `get` prints `pinned_notes`, a file built from it holds both `notes` and `pinned_notes`, and the API ignores `notes`. An edit made only to `notes` would be lost. hevycli stops when the two disagree and says to edit `pinned_notes`, or to remove it from the exercise. They agree when `notes` holds the text of every pinned note, in order, with only white space between them. **This lands together with #145**, so no release prints `pinned_notes` without it. It needs no test account, because it only refuses a file and changes nothing that is sent.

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

These hold for **every** command, old and new. They were checked against the agent CLI standard the maintainer uses for such tools, AXI ([axi.md](https://axi.md)).

| ID  | Requirement                                                                                                                                                                                                     | AXI principle              | hevycli today                                                                                                       |
| --- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------- | ------------------------------------------------------------------------------------------------------------------- |
| E1  | Never prompts, never opens a screen, never waits for input unless told to read stdin                                                                                                                            | Never prompt               | Met since increment 2                                                                                               |
| E2  | JSON output for every command, `config set` and `version` included. Only `completion` prints a script. A field without a value is left out, not printed as `null`; README.md and `--help` say so                | One structured format      | `config set` and `version` print text only                                                                          |
| E3  | Structured output without having to ask for it                                                                                                                                                                  | Structured by default      | A table by default; see the choices                                                                                 |
| E4  | Lists are short by default, with `--full` for whole records                                                                                                                                                     | Short by default           | JSON lists print every set of every workout; see the choices                                                        |
| E5  | Lists give `count`, `page`, `page_count`, and whether more exists                                                                                                                                               | Totals included            | Only `workout events` gives pages                                                                                   |
| E6  | An empty result says so and exits 0                                                                                                                                                                             | Explicit "no results"      | Met in JSON (`count: 0`). `stats progress` without a matching exercise is a `GENERAL_ERROR`; it becomes `NOT_FOUND` |
| E7  | Errors are structured, in the same format and on the same stream as normal output                                                                                                                               | Structured errors          | Structured only with `-o json`, and on stderr                                                                       |
| E8  | An error's `code` and exit code are enough to decide what to do next, without reading the text; see [Error codes](#error-codes)                                                                                 | Exit codes                 | `400`, `409` and `5xx` share `API_ERROR` and exit 1                                                                 |
| E9  | A rate limit error says that the window is 5 minutes, or 24 hours for new workouts and images, and that Hevy sends no exact time to wait                                                                        | Actionable errors          | "Please try again later"                                                                                            |
| E10 | Lists, creates and errors end with a `help` list of the next commands to run. `get` does not, because its output is edited and sent back                                                                        | Next steps                 | None                                                                                                                |
| E11 | `--help` on every command has flags with defaults, 2 or 3 examples, the fields and allowed values of its input file, and the limits of the API that matter. `--json-help` prints the whole command tree as JSON | Consistent help            | Help exists, but file fields are mostly not described. No `--json-help`                                             |
| E12 | `--file -` reads stdin on every command that takes a file, and the help says so                                                                                                                                 | Usable with flags alone    | `--file /dev/stdin` works, undocumented                                                                             |
| E13 | Unknown flags, arguments, fields and values are refused, and the error lists the valid ones                                                                                                                     | Fail on unknown input      | Met for flags and arguments. Not for file fields (K19)                                                              |
| E14 | hevycli without a command prints the account, the number of workouts and the latest workout. Without a key it prints how to set one                                                                             | Live data, not a help page | Prints the help                                                                                                     |

**Where this plan leaves AXI on purpose:**

- **Long text is not cut.** AXI shortens it by default. Output from `get` is the starting point of an update, so shortened notes would be saved shortened.
- **JSON instead of TOON**, the compact format AXI prefers, if the choice below is approved. An update needs JSON.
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

Codes in bold are new and replace `API_ERROR` in those cases. The error also gets a `status` field with the HTTP status. `API_ERROR` stays for any other status. `DECODE_ERROR`, `REDIRECTED` and `GENERAL_ERROR` stay as they are.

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

| Release      | After increments | Holds                                                                                                                                                      |
| ------------ | ---------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------- |
| v0.4.2       | 0                | The security fix and everything merged since v0.4.1                                                                                                        |
| v0.5.0       | 1 and 2          | Contributions, local times, the check for notes that disagree, screens removed. Also the repository baseline, with signed releases. **A breaking release** |
| Not numbered | 3                | The agent contract. **A second breaking release**, because it changes the output and errors of existing commands                                           |
| v0.6.0       | 4 and 5          | Complete reads                                                                                                                                             |
| v0.7.0       | 7 and 9          | Complete writes: all 28 operations                                                                                                                         |
| v0.8.0       | 10               | The agent skill                                                                                                                                            |

The maintainer decided on 2026-12-30 to publish v0.5.0 without increment 3, knowing that this means two breaking releases instead of one. That decision does not approve increment 3. The numbers after v0.5.0 are proposals from before it: increment 3 comes before 4 and 5, so they can move.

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

- **Scope:** E2 to E13 for all existing commands: output format, short lists, page counts, errors, exit codes, rate limit text, next steps, help, `--json-help`, stdin. Also the local changes to `exercise list` and `exercise search`: `--custom` and matching words in any order.
- **Out of scope:** new API fields, new commands, and refusing unknown file fields (increment 7, because it changes writes).
- **Depends on:** increment 2. Choices 2 and 3.
- **Requirements touched:** E2 to E12, E13 (flags, arguments and values), D1, and K1, K7, K11 and K14 (page counts), K3, K15, K16, K17, K18.
- **Exit evidence:**
  - Test method: one table-driven test walks the whole command tree and checks each command for JSON output, a structured error, the right exit code, help with examples, and no unexpected text on stdout. A command added later without meeting the contract fails it.
  - A fake server returns `400`, `401`, `403`, `404`, `409`, `413`, `415`, `429` and `500`; each gives the code and exit code in the table above.
  - An agent that is given only the binary and `--json-help` finds the last workout and one exercise's ID without a failed command.
  - `make e2e-live` passes, with the suite adapted to the new output.
  - The AXI checklist is filled in on the pull request, with only the deviations named in this plan.
- **Status:** not started, and not approved. It is not in v0.5.0 and comes in a later breaking release.

### Increment 4: Complete the existing reads

- **Scope:** print `media` and `thumbnail_url`. Add rest time, distance and duration to the `routine get` table. Accept an exact time in `--since` and `--until`. Correct api-parity.md (HEV-643).
- **Out of scope:** new commands, writes.
- **Depends on:** increment 3.
- **Requirements touched:** K1, K2, K4, K11, K12, B6 (`media`, `thumbnail_url`), B11, K8 (rest time, distance and duration in the table), T1, D1.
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
| K2 `workout get`                                    | 1, **4**                                            |
| K3 `workout count`                                  | **3**                                               |
| K4 `workout events`                                 | 1, **4**                                            |
| K5 `workout create`                                 | **7**                                               |
| K6 `workout update`                                 | **7**                                               |
| K7 `routine list`                                   | 1, **3**                                            |
| K8 `routine get`                                    | 1, **4**; 7 if B10 needs it                         |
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
| K19 unknown fields refused                          | **7**                                               |
| K20 notes that disagree                             | **1**                                               |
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

Approving the plan accepts the recommendations. Each can also be changed on its own. **Choices 1 and 5 are carried out as recommended:** v0.4.2 is published, and `config init` is removed. The others are open.

1. **When to release v0.4.2.** Recommended: **now, before the rest of the plan is discussed.** It is a security fix, it is approved, and nothing else here changes it. Waiting leaves users with a version that can send their key to another host.
2. **The default output.** Recommended: **JSON, with `-o table` and `-o plain` for people.** An agent that forgets `-o json` today gets a table without most of the data. AXI prefers TOON, which is shorter, but updates need JSON, and one format for reading and writing is simpler. The cost: people who type commands by hand set `default-output table` once.
3. **Short lists.** Recommended: **yes, with `--full` for whole records.** `workout list` then prints ID, title, times and the number of exercises and sets instead of every set of 10 workouts. The cost: scripts that read sets from a list need `--full`.
4. **`measurement update`.** Recommended: **read first and change only the fields given.** The API itself clears everything left out, so recording only a new weight would erase that day's other measurements. Clearing a field stays possible by giving it as `null` in a file. The cost: one more request, and hevycli does more than the bare API call.
5. **`config init`.** Recommended: **remove it.** It consists only of prompts. `config set` already creates the file, and `config set api-key -` will read the key from stdin, which keeps it out of the shell history. The cost: setup instructions elsewhere that name `config init` stop working; the error says what to use.
6. **What the agent skill says about writes.** Recommended: **ask the user before a write, unless the user has given standing permission.** #146 asks before every write, which stops an unattended trainer. Never asking is risky, because most writes cannot be deleted.
