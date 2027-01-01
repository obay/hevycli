# Hevy API parity

What the Hevy API offers, what hevycli covers, and what is missing. The API and hevycli were both read on 2026-12-26. This document records findings only; it is not a plan.

hevycli is judged as the interface an AI agent (a personal trainer) uses to read, monitor, create and change workouts and routines. The interactive screens (`workout start`, `routine builder`, `exercise interactive` and the pickers) are being removed and are not assessed.

## Summary

- **The specification has 28 operations. hevycli calls 16 and does not call 12.**
- **Missing completely:** exercise history (1), user info (1), body measurements (5), pinned notes on exercise templates (4), workout images (1).
- **Webhooks exist but are not in the specification.** Hevy documents them on its developer portal, where they are set up by hand. An endpoint that manages them answers on the live API and is undocumented.
- **The 16 covered operations have gaps too.** The ones that matter most to an agent:
  1. `workout get` and `routine get` leave out `pinned_notes`, so get, edit, update merges an exercise's separate notes into one.
  2. `routine update` drops `"folder_id": null` and reports success, so a routine cannot be moved out of its folder.
  3. A file with a decimal `distance_meters` is refused, although `get` can print one.
  4. `workout events --since` takes a date, not a time, so an agent cannot resume from its last check.
  5. List commands do not say how many pages exist, so a first page looks like the whole list.
- **Two limits are in the API itself and hevycli cannot remove them:** it never returns a routine's own `notes` or a workout's `is_private`, and an update can lose or change both.
- **The API cannot delete workouts, routines, folders, exercise templates or body measurements.** Pinned notes are the only thing its specification can delete.

## Sources

Every fact below carries one of these marks.

| Mark     | Source                                                                                                                                                                                                                                                                                            | Read       | Status                         |
| -------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------- | ------------------------------ |
| [spec]   | [OpenAPI specification](https://developers.hevy.com/openapi.json): OpenAPI 3.0.0, `info.version` 0.0.1, 49,523 bytes, SHA-256 `a1e560a1e2626b74eb0cd633289e79056596f874df957b5b7826148d96c886e3`                                                                                                  | 2026-12-26 | Official                       |
| [portal] | [Hevy Developers](https://developers.hevy.com/): the overview, authentication, rate limits, API key and webhooks, OAuth apps, and terms pages. `https://api.hevyapp.com/docs/` now redirects there. The page file is dated 2026-12-21                                                             | 2026-12-26 | Official                       |
| [help]   | [How to Access and Use the Hevy API](https://help.hevyapp.com/hc/en-us/articles/44834585028375-How-to-Access-and-Use-the-Hevy-API)                                                                                                                                                                | 2026-12-26 | Official, search extracts only |
| [mcp]    | [Hevy MCP documentation](https://mcp.hevy.com/docs), Hevy's own server for AI assistants                                                                                                                                                                                                          | 2026-12-26 | Official, machine summary only |
| [live]   | The real API with a personal key. GET requests only. It proves what reads return, never what writes do                                                                                                                                                                                            | 2026-12-26 | Observed                       |
| [code]   | hevycli `main` at `2269381`. Every `file:line` below refers to that commit                                                                                                                                                                                                                        | 2026-12-26 | Own code                       |
| [fake]   | The hevycli binary from that commit, run against a local fake server to see exactly what it sends                                                                                                                                                                                                 | 2026-12-26 | Observed                       |
| [coach]  | furkantanyol/hevy-coach at `158ec31`: [probe notes of 2026-09-09](https://github.com/furkantanyol/hevy-coach/blob/158ec3120b/docs/api/probes-2026-09-09.md) and [2026-10-29](https://github.com/furkantanyol/hevy-coach/blob/158ec3120b/docs/api/probes-2026-10-29.md), which include real writes | 2026-12-26 | Unofficial                     |
| [mcp-ts] | chrisdoc/hevy-mcp: issues [#261](https://github.com/chrisdoc/hevy-mcp/issues/261) and [#1048](https://github.com/chrisdoc/hevy-mcp/issues/1048), and pull request [#1279](https://github.com/chrisdoc/hevy-mcp/pull/1279)                                                                         | 2026-12-26 | Unofficial                     |

`info.version` has stayed at 0.0.1 while the content changed ([mcp-ts] #1279), so compare the SHA-256, not the version, to find out whether the specification moved. Hevy publishes no changelog for the API that this research found.

## Facts that apply to every endpoint

### Access

- **Base URL:** `https://api.hevyapp.com`, paths under `/v1` [spec]. hevycli: `internal/api/client.go:21`.
- **Personal API key:** sent in the `api-key` header. It needs Hevy Pro and acts as the whole account [portal]. hevycli uses this one: `internal/api/client.go:56`.
- **OAuth:** for apps that other people connect. Authorize at `https://hevy.com/oauth/authorize`, exchange and refresh at `https://hevy.com/api/token`. An access token lasts one hour; each refresh token works once [portal]. hevycli has no OAuth.
- **OAuth scopes:** `read-` and `modify-` for `workout`, `routine`, `exercise` and `body-measurement`, plus `read-profile` [portal]. A personal key has no scopes, so an agent holding one can write.
- **Terms:** the developer terms do not apply to a personal key that only reads and writes the account that created it [portal].

### Rate limits

All from [portal]:

| Request                                  | Limit               | Counted per  |
| ---------------------------------------- | ------------------- | ------------ |
| Every request                            | 1,000 per 5 minutes | IP address   |
| `POST /v1/workouts`                      | 1,000 per 24 hours  | Hevy account |
| `POST /v1/routines`                      | 40 per 5 minutes    | Hevy account |
| `PUT /v1/routines/{routineId}`           | 20 per 5 minutes    | Hevy account |
| `POST /v1/routine_folders`               | 20 per 5 minutes    | Hevy account |
| `POST /v1/pinned_notes`                  | 100 per 5 minutes   | Hevy account |
| `POST /v1/workouts/{workoutId}/images`   | 100 per 24 hours    | Hevy account |
| `PUT /v1/body_measurements/{date}/image` | 100 per 24 hours    | Hevy account |

- Each limit is a fixed window that starts with the first request. The two image uploads share one limit [portal].
- Over the limit, the API answers `429` with an empty body and no `Retry-After` [portal]. Normal replies carry no rate limit headers either [live].
- hevycli reports `RATE_LIMITED` with exit code 4 (`handleResponse` in `internal/api/client.go`, `ErrRateLimited` in `internal/api/errors.go`). It does not wait. The error says to wait up to 5 minutes, or up to 24 hours for new workouts and images (HEV-690).
- **Agent use: medium.** A cloud agent can share its IP address, and so its limit, with others. It needs to know to wait up to 5 minutes. Rewriting a program of more than 20 routines reaches the `PUT` limit.

### Pagination

- List endpoints take `page` and `pageSize`, and return `page`, `page_count` and the items [spec].
- The largest `pageSize` is 10, or 100 for `exercise_templates` and `pinned_notes` [spec] [live]. A larger one gives `400` [live].
- `page=0`, `page=x` and `pageSize=0` give `200` with defaults, not an error. A page past the end gives `200` with an empty list [live]. hevycli refuses bad values itself: `internal/cmdutil/paging.go:83`.
- `exercise_history` has no pages: it returns everything and ignores `page` and `pageSize` [live].
- **Gap:** `-o json` from the list commands prints `count`, the number of items printed, but not `page` or `page_count` (`cmd/workout/list.go:261`, `cmd/exercise/list.go:162`, and the same in the routine and folder lists). `workout events` does print them (`cmd/workout/events.go:130`).
- **Agent use: high.** Without `--all`, an agent cannot tell a first page from a complete list, and may reason from partial history.

### Errors

| Status | When                                                                                      | Body                                                                                      | hevycli result                              |
| ------ | ----------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------- | ------------------------------------------- |
| `400`  | Invalid body, page size or date [spec]                                                    | `{"error": "..."}` [live]                                                                 | `API_ERROR`, exit 1, body in the message    |
| `401`  | Key missing or wrong                                                                      | Text `InvalidApiKey`; for a bad bearer token `{"message": "..."}` [live]                  | `INVALID_API_KEY`, exit 3                   |
| `403`  | A free account's limit: 4 routines or 7 custom exercises [spec]                           | `{"error": code, "message": text}` [spec]                                                 | `FORBIDDEN`, exit 1, with the API's message |
| `404`  | Unknown ID                                                                                | JSON for routines and measurements, plain text for workouts, templates and folders [live] | `NOT_FOUND`, exit 6                         |
| `409`  | A measurement already exists for the date [spec]; also seen for the routine limit [coach] | `{"error": "..."}` [spec]                                                                 | `API_ERROR`, exit 1: no code of its own     |
| `413`  | Image over 10 MB [spec]                                                                   | Not stated                                                                                | No image upload in hevycli                  |
| `415`  | Image type not supported [spec]                                                           | Not stated                                                                                | No image upload in hevycli                  |
| `429`  | Rate limit                                                                                | Empty [portal]                                                                            | `RATE_LIMITED`, exit 4                      |
| `500`  | Internal error; also seen for a folder ID that is not a number [live]                     | Empty [live]                                                                              | `API_ERROR`, exit 1                         |

The mapping is in `internal/api/client.go:342`. **Agent use: medium.** `400`, `409` and `5xx` share the code `API_ERROR` and exit code 1, so an agent has to read the status out of the message text to know whether to correct the input, update instead of create, or try later. `409` becomes important once body measurements exist.

## Coverage at a glance

| Operation                                         | hevycli command                    | Status                                           |
| ------------------------------------------------- | ---------------------------------- | ------------------------------------------------ |
| `GET /v1/workouts`                                | `workout list`                     | Partial: fields and page count left out          |
| `POST /v1/workouts`                               | `workout create`                   | Partial: decimal distance refused                |
| `GET /v1/workouts/count`                          | `workout count`                    | Complete                                         |
| `GET /v1/workouts/events`                         | `workout events`                   | Partial: `since` takes a date only               |
| `GET /v1/workouts/{workoutId}`                    | `workout get`                      | Partial: `pinned_notes` and `media` left out     |
| `PUT /v1/workouts/{workoutId}`                    | `workout update`                   | Partial: decimal distance refused                |
| `POST /v1/workouts/{workoutId}/images`            | None                               | Missing                                          |
| `GET /v1/routines`                                | `routine list`                     | Partial: `pinned_notes` and page count left out  |
| `POST /v1/routines`                               | `routine create`                   | Partial: decimal distance refused                |
| `GET /v1/routines/{routineId}`                    | `routine get`                      | Partial: `pinned_notes` left out                 |
| `PUT /v1/routines/{routineId}`                    | `routine update`                   | Wrong: `"folder_id": null` dropped               |
| `GET /v1/exercise_templates`                      | `exercise list`, `exercise search` | Partial: `thumbnail_url` and page count left out |
| `POST /v1/exercise_templates`                     | `exercise create`                  | Partial: no flag for `other_muscles`             |
| `GET /v1/exercise_templates/{exerciseTemplateId}` | `exercise get`                     | Partial: `thumbnail_url` left out                |
| `GET /v1/routine_folders`                         | `folder list`                      | Partial: page count left out                     |
| `POST /v1/routine_folders`                        | `folder create`                    | Complete                                         |
| `GET /v1/routine_folders/{folderId}`              | `folder get`                       | Complete                                         |
| `GET /v1/exercise_history/{exerciseTemplateId}`   | None                               | Missing; `stats progress` overlaps               |
| `GET /v1/user/info`                               | None                               | Missing                                          |
| `GET /v1/body_measurements`                       | None                               | Missing                                          |
| `POST /v1/body_measurements`                      | None                               | Missing                                          |
| `GET /v1/body_measurements/{date}`                | None                               | Missing                                          |
| `PUT /v1/body_measurements/{date}`                | None                               | Missing                                          |
| `PUT /v1/body_measurements/{date}/image`          | None                               | Missing                                          |
| `GET /v1/pinned_notes`                            | None                               | Missing                                          |
| `POST /v1/pinned_notes`                           | None                               | Missing                                          |
| `PUT /v1/pinned_notes/{noteId}`                   | None                               | Missing                                          |
| `DELETE /v1/pinned_notes/{noteId}`                | None                               | Missing                                          |
| Webhooks (not in the specification)               | None                               | Missing                                          |

## Workouts

### Workout fields

Returned by every workout read and write.

| Field         | Type [spec]    | hevycli JSON                                        |
| ------------- | -------------- | --------------------------------------------------- |
| `id`          | string         | Yes                                                 |
| `title`       | string         | Yes                                                 |
| `routine_id`  | string or null | Yes; left out when null                             |
| `description` | string or null | Yes; left out when empty                            |
| `start_time`  | ISO 8601       | Yes                                                 |
| `end_time`    | ISO 8601       | Yes                                                 |
| `created_at`  | ISO 8601       | Yes                                                 |
| `updated_at`  | ISO 8601       | Yes                                                 |
| `media[]`     | list           | **No**: not in the type, `internal/api/types.go:15` |
| `exercises[]` | list           | Yes                                                 |

- **Media:** `type` (`image` or `video`), `url`, and `thumbnail_url` for videos only [spec].
- **Exercise:** `index`, `title`, `notes` (deprecated: all pinned notes joined), `pinned_notes[]`, `exercise_template_id`, `superset_id` and `sets[]` [spec]. hevycli reads the content of `pinned_notes` but never prints it: `internal/api/types.go:60`.
- **Pinned note on an exercise:** `id`, `content`, `created_at`. The ID changes each time the workout or routine is updated [spec].
- **Set:** `index`, `type` (`warmup`, `normal`, `failure`, `dropset`), `weight_kg`, `reps`, `distance_meters`, `duration_seconds`, `rpe` and `custom_metric` (floors or steps) [spec]. hevycli prints all of them, leaves out nulls, and rounds a decimal `reps` or `duration_seconds`: `internal/api/types.go:99`.
- **`is_private` is never returned** [spec] [live], although it can be written.

### Workout request fields

The body is `{"workout": {...}}`, the same for create and update [spec].

| Field         | Type [spec]              | Required | hevycli                                                                               |
| ------------- | ------------------------ | -------- | ------------------------------------------------------------------------------------- |
| `title`       | string                   | Yes      | File or `--title`; an empty one is refused before sending                             |
| `description` | string or null           | No       | File                                                                                  |
| `start_time`  | string                   | Yes      | File; a missing one is sent as `""` [fake]                                            |
| `end_time`    | string                   | Yes      | File; a missing one is sent as `""` [fake]                                            |
| `is_private`  | boolean, default `false` | No       | Create: file or `--private`. Update: required by hevycli, `cmd/workout/update.go:153` |
| `exercises[]` | list                     | Yes      | File; a missing list is refused before sending [fake]                                 |

- **Exercise:** `exercise_template_id`, `superset_id`, `notes` (deprecated, ignored when `pinned_notes` is sent), `pinned_notes[]` with `content` of 1 to 10,000 characters, and `sets[]` [spec]. hevycli sends all of them: `internal/api/types.go:367`.
- **Set:** as above without `index`. `distance_meters`, `reps` and `duration_seconds` are integers here. `rpe` must be 6, 7, 7.5, 8, 8.5, 9, 9.5 or 10; there is no 6.5 [spec]. hevycli sends all of them (`internal/api/types.go:384`) and does not check `rpe` [fake].

### `GET /v1/workouts`

- **Parameters:** `page` (default 1), `pageSize` (default 10, maximum 10) [spec]. **No date filter.**
- **Response:** `page`, `page_count`, `workouts[]`. **Errors:** `400` [spec].
- **hevycli:** `workout list` with `--page`, `--limit`, `--all`, `--since`, `--until`.
- **Missing:** `media`, `pinned_notes`, and the page count.
- **Wrong:** `--since` and `--until` mean UTC days, while the table shows local days (`cmd/workout/list.go:114` and `:121`). Tracked as HEV-21; pull request #143 changes it.
- **Agent use: high.** This is the main read. The wrong day boundary puts evening workouts on the wrong date for "what did I do yesterday".

### `POST /v1/workouts`

- **Response:** `201` with `{"workout": [Workout]}`, a list of one [spec]. hevycli also accepts a single object: `internal/api/types.go:488`. **Errors:** `400` [spec].
- **hevycli:** `workout create --file` with `--title` and `--private`. `--file /dev/stdin` works, so no temporary file is needed [fake]. Since HEV-690, `--file -` does the same, and the help says so.
- **Wrong:** a decimal `distance_meters` stops with `INVALID_INPUT` (`internal/api/types.go:388`) [fake]. Tracked as HEV-62.
- **Missing:** the API has no `routine_id` in the request [spec], so a workout an agent logs cannot be linked to the routine it followed.
- **Silent:** field names hevycli does not know are dropped without a warning [fake], so a misspelled field disappears and the command reports success.
- **Agent use: high.** The dropped fields matter most: an agent cannot notice that part of its workout was not saved unless it reads it back.

### `GET /v1/workouts/count`

- **Response:** `{"workout_count": integer}` [spec].
- **hevycli:** `workout count`. Complete. **Agent use:** no gap.

### `GET /v1/workouts/events`

- **Parameters:** `page`, `pageSize` (default 10, maximum 10), `since` (ISO 8601, default `1970-01-01T00:00:00Z`) [spec].
- **Response:** `page`, `page_count`, `events[]`, newest first: `{"type": "updated", "workout": Workout}` or `{"type": "deleted", "id", "deleted_at"}` [spec]. A new workout also arrives as `updated` [coach]. **Errors:** `500` [spec]; `400` for an invalid `since` [live].
- **The specification is wrong about the default:** without `since` the API returns no events [live]. hevycli sends 1970 itself: `internal/api/client.go:589`.
- **hevycli:** `workout events` with `--since`, `--all`, `--page`, `--limit`, `--type`.
- **Partial:** `--since` accepts only `YYYY-MM-DD` and reads it as UTC (`cmd/workout/events.go:98`). The API accepts an exact time.
- **Missing:** `media` and `pinned_notes` in the workout, as in the other reads.
- **Agent use: high.** This is how an agent notices a new, edited or deleted workout. With a date only, it fetches the whole day again and has to filter out what it already saw.

### `GET /v1/workouts/{workoutId}`

- **Response:** the workout itself, not wrapped. **Errors:** `404` [spec].
- **hevycli:** `workout get <id>`.
- **Missing:** `pinned_notes` and `media`. Pull request #145 adds `pinned_notes`; HEV-55 covers the rest.
- **Agent use: high for `pinned_notes`**, because an update built from this output merges separate notes into one. **Low for `media`.**

### `PUT /v1/workouts/{workoutId}`

- **Request:** the same body as create. **Response:** `200` with the workout itself. **Errors:** `400` [spec]. The specification lists no `404`.
- **Replaces the workout:** `pinned_notes` replaces all of an exercise's notes, and an empty list removes them [spec].
- **An omitted `is_private` is `false`** [spec], which makes a private workout public. A user reported `500` instead ([mcp-ts] #1048). hevycli refuses such a file, so neither can happen.
- **hevycli:** `workout update <id> --file` with `--title`. There is no `--private` flag, unlike create.
- **Partial:** decimal `distance_meters`, as for create.
- **Agent use: high.** The agent cannot read the current privacy setting, so it has to ask or keep its own record. To change one set it must send the whole workout.

### `POST /v1/workouts/{workoutId}/images`

- **Request:** the raw image as the body, `image/jpeg`, `image/png` or `image/webp`, up to 10 MB and 50 megapixels. Hevy converts it to JPEG within 800x800 pixels [spec].
- **Response:** `201` with the updated workout. A workout holds at most 3 images and videos. **Errors:** `400`, `404`, `413`, `415` [spec].
- **There is no way to remove an image through the API** [spec].
- **hevycli:** missing. The client also sends JSON as the content type on every request: `internal/api/client.go:58`.
- **Agent use: low.** Training decisions do not depend on it.

## Routines

### Routine fields

| Field         | Type [spec]    | hevycli JSON            |
| ------------- | -------------- | ----------------------- |
| `id`          | string         | Yes                     |
| `title`       | string         | Yes                     |
| `folder_id`   | number or null | Yes; left out when null |
| `created_at`  | ISO 8601       | Yes                     |
| `updated_at`  | ISO 8601       | Yes                     |
| `exercises[]` | list           | Yes                     |

- **Exercise:** as in a workout, plus `rest_seconds` (integer or null) [spec]. hevycli prints `rest_seconds` and leaves out `pinned_notes`: `internal/api/types.go:60`.
- **Set:** as in a workout, plus `rep_range` (`start`, `end`), and without `rpe` [spec]. hevycli prints all of them.
- **The routine's own `notes` are never returned** [spec] [live], although they can be written.

### Routine request fields

The body is `{"routine": {...}}` [spec]. The schema marks no field as required.

| Field         | Type [spec]    | hevycli create                         | hevycli update                             |
| ------------- | -------------- | -------------------------------------- | ------------------------------------------ |
| `title`       | string         | File or `--title`                      | File or `--title`                          |
| `folder_id`   | number or null | File or `--folder`; always sent        | File; **`null` is dropped**; no `--folder` |
| `notes`       | string         | File                                   | File; `null` is dropped [fake]             |
| `exercises[]` | list           | File; a missing list is refused [fake] | File; a missing list is refused [fake]     |

- **Exercise:** `exercise_template_id`, `superset_id`, `rest_seconds`, `notes` (deprecated), `pinned_notes[]`, `sets[]` [spec]. hevycli sends all of them: `internal/api/types.go:428`.
- **Set:** `type`, `weight_kg`, `reps`, `distance_meters`, `duration_seconds`, `custom_metric`, `rep_range` [spec]. hevycli sends all of them: `internal/api/types.go:440`.
- **There is no target RPE.** The API refuses `rpe` on a routine set with `400` [coach]. hevycli drops it without a warning [fake], so an agent can believe it saved a target.

### `GET /v1/routines`

- **Parameters:** `page`, `pageSize` (default 10, maximum 10) [spec]. **No folder filter.** **Errors:** `400` [spec].
- **hevycli:** `routine list` with `--page`, `--limit`, `--all`, `--folder`. `--folder` reads every page and filters in hevycli.
- **Missing:** `pinned_notes` and the page count.
- **Agent use: high**, for the reasons under [Pagination](#pagination) and [`GET /v1/routines/{routineId}`](#get-v1routinesroutineid).

### `POST /v1/routines`

- **Response:** `201` with `{"routine": Routine}` [spec]; hevycli also accepts a list of one, which the API has returned: `internal/api/types.go:521`.
- **Errors:** `400`; `403` `routine-limit-exceeded` on a free account with 4 routines [spec]. The same limit was seen as `409` [coach], which hevycli reports as `API_ERROR` [fake].
- **hevycli:** `routine create --file` with `--title` and `--folder`.
- **Partial:** decimal `distance_meters` is refused: `internal/api/types.go:444`. Unknown fields are dropped without a warning.
- **Titles are not unique:** creating the same routine twice makes two [coach], and neither can be deleted through the API.
- **Rep ranges may not show in the app.** A user reported in February 2026 that a routine written with `rep_range` shows blank reps, because the API refuses the field that switches the display ([mcp-ts] #261). See [Open questions](#open-questions).
- **Agent use: high.** Building the program is the agent's main write, and rep ranges are normal in one.

### `GET /v1/routines/{routineId}`

- **Response:** `{"routine": Routine}` [spec]. **Errors:** the specification says `400`; an unknown ID gives `404` [live].
- **hevycli:** `routine get <id>`.
- **Missing in JSON:** `pinned_notes` (pull request #145 adds it).
- **Missing in the table and plain output:** weight, reps, rep range and rest time; only set number and type are shown (`cmd/routine/get.go:113`). Pull request #144 adds weight and reps.
- **Agent use: high for JSON.** It is the starting point of every routine change. **Low for the table**, which an agent does not need.

### `PUT /v1/routines/{routineId}`

- **Response:** `200` with `{"routine": Routine}`. **Errors:** `400`, `404` [spec].
- **`folder_id`:** `null` moves the routine to the default "My Routines" folder [spec]. Leaving it out keeps the current folder [coach].
- **hevycli:** `routine update <id> --file` with `--title`.
- **Wrong:** `"folder_id": null` is removed from the request and the command reports success (`internal/api/types.go:464`) [fake]. Tracked as HEV-63.
- **Partial:** no `--folder` flag. Decimal `distance_meters` is refused.
- **Risk:** the API does not return the routine's `notes`, so an update built from `routine get` leaves them out, and hevycli gives no warning. Pull request #146 says that this deletes them; that was not confirmed here.
- **Agent use: high.** Progressing a program means updating routines every week, so each of these is hit repeatedly.

## Exercise templates

### Template fields

| Field                       | Type [spec]    | hevycli JSON                                         |
| --------------------------- | -------------- | ---------------------------------------------------- |
| `id`                        | string         | Yes                                                  |
| `title`                     | string         | Yes                                                  |
| `type`                      | string         | Yes                                                  |
| `primary_muscle_group`      | string         | Yes                                                  |
| `secondary_muscle_groups[]` | list of string | Yes; left out when empty                             |
| `equipment`                 | string         | Yes                                                  |
| `is_custom`                 | boolean        | Yes                                                  |
| `thumbnail_url`             | string or null | **No**: not in the type, `internal/api/types.go:153` |

**The types that are returned are not the types that can be created.** Built-in templates also use `bodyweight_weighted`, `bodyweight_assisted`, `floors_duration` and `steps_duration` [live]. None of these is in the specification's list for creating one, and the list's `bodyweight_reps` and `bodyweight_assisted_reps` were not seen on any returned template.

### `GET /v1/exercise_templates`

- **Parameters:** `page`, `pageSize` (default 100, maximum 100) [spec]. **No search or filter.** **Errors:** `400` [spec].
- **hevycli:** `exercise list` with `--page`, `--limit`, `--all`, `--custom`, and `exercise search <query>` with `--muscle`, `--equipment`, `--custom`, `--limit`. Search and `--custom` read the pages and filter in hevycli: `cmd/exercise/search.go`.
- **Missing:** `thumbnail_url` and the page count. `exercise list` shows 10 by default, although one request can return 100.
- **Missing:** `search` does not say in words when more matches exist than `--limit`. It only names the command with a higher limit as a next step.
- **Agent use: medium.** Search is what an agent needs to find IDs. A cut-off result can lead it to create a duplicate custom exercise. `thumbnail_url` is low.

### `POST /v1/exercise_templates`

- **Request:** `{"exercise": {...}}` with `title`, `exercise_type`, `equipment_category`, `muscle_group`, `other_muscles[]` [spec].
  - `exercise_type`: `weight_reps`, `reps_only`, `bodyweight_reps`, `bodyweight_assisted_reps`, `duration`, `weight_duration`, `distance_duration`, `short_distance_weight`.
  - `equipment_category`: `none`, `barbell`, `dumbbell`, `kettlebell`, `machine`, `plate`, `resistance_band`, `suspension`, `other`.
  - `muscle_group`: `abdominals`, `shoulders`, `biceps`, `triceps`, `forearms`, `quadriceps`, `hamstrings`, `calves`, `glutes`, `abductors`, `adductors`, `lats`, `upper_back`, `traps`, `lower_back`, `chest`, `cardio`, `neck`, `full_body`, `other`.
- **Response:** `200` with only `{"id": integer}` [spec]. Custom templates have UUIDs when read [live], so the integer is probably a mistake in the specification. hevycli accepts both: `internal/api/types.go:681`.
- **Errors:** `400`; `403` `exceeds-custom-exercise-limit` on a free account with 7 [spec].
- **hevycli:** `exercise create` with `--file`, or `--title`, `--type`, `--muscle`, `--equipment`.
- **Partial:** `other_muscles` can only be given in a file (`cmd/exercise/create.go:61`). Values are not checked before sending; only a file without a type, equipment or muscle is refused.
- **Agent use: low.** The file covers it.

### `GET /v1/exercise_templates/{exerciseTemplateId}`

- **Response:** the template itself. **Errors:** `404` [spec].
- **hevycli:** `exercise get <id>`. Missing only `thumbnail_url`. **Agent use: low.**

## Routine folders

Fields: `id` (number), `index` (number, the order), `title`, `created_at`, `updated_at` [spec]. hevycli prints all of them: `internal/api/types.go:144`.

### `GET /v1/routine_folders`

- **Parameters:** `page`, `pageSize` (default 10, maximum 10). **Errors:** `400` [spec].
- **hevycli:** `folder list` with `--page`, `--limit`, `--all`. Missing only the page count. **Agent use: medium**, as under [Pagination](#pagination).

### `POST /v1/routine_folders`

- **Request:** `{"routine_folder": {"title": string}}`. The new folder goes first and the others move down. **Response:** `201` with the folder. **Errors:** `400` [spec].
- **hevycli:** `folder create <title>`. Complete. **Agent use:** no gap, but a folder cannot be renamed, reordered or deleted through the API.

### `GET /v1/routine_folders/{folderId}`

- **Response:** the folder itself. **Errors:** `404` [spec].
- **hevycli:** `folder get <id>`. Complete. **Agent use:** no gap.

## Endpoints hevycli does not use

### `GET /v1/exercise_history/{exerciseTemplateId}`

- **Parameters:** `start_date` and `end_date`, optional, ISO 8601 date-time [spec]. A plain date also works; an invalid one gives `400` [live].
- **Response:** `exercise_history[]`, **one entry per set**, newest workout first [live]: `workout_id`, `workout_title`, `workout_start_time`, `workout_end_time`, `exercise_template_id`, `weight_kg`, `reps`, `distance_meters`, `duration_seconds`, `rpe`, `custom_metric`, `set_type` [spec].
- **Limits:** no pages; everything comes in one reply [live]. An unknown ID gives `200` with an empty list, not `404` [live].
- **hevycli:** missing. `stats progress` and `stats records` answer similar questions by downloading every workout, one request per 10 (`cmd/stats/stats.go:38`), and match on part of the title, not on the ID (`cmd/stats/progress.go:191`). "Bench Press" therefore mixes barbell, dumbbell and incline in one series.
- **Agent use: high.** "What did I lift last time" is the question before every progression decision. This endpoint answers it exactly, in one request, set by set.

### `GET /v1/user/info`

- **Response:** `{"data": {...}}` with `id`, `username`, `name`, `url`, `weight_unit` (`kg` or `lbs`), `distance_unit` (`kilometers` or `miles`), `is_pro` [spec] [live]. **Errors:** `404` [spec].
- **hevycli:** missing. Its units come only from its own `units` setting, and `config` checks a key by listing one workout (`internal/api/client.go:88`).
- **Agent use: medium.** It confirms which account the key belongs to before a write, and which unit to speak in.

### Body measurements

Fields, all number or null [spec]:

- **With a unit in the name:** `weight_kg`, `lean_mass_kg`, `neck_cm`, `shoulder_cm`, `chest_cm`, `left_bicep_cm`, `right_bicep_cm`, `left_forearm_cm`, `right_forearm_cm`.
- **Percent:** `fat_percent`.
- **Without a unit in the name:** `abdomen`, `waist`, `hips`, `left_thigh`, `right_thigh`, `left_calf`, `right_calf`. The specification does not state the unit; its examples fit centimeters.
- **Also:** `date` (`YYYY-MM-DD`, required on create) and `picture_url` (read-only).
- **Undocumented:** replies also hold `id` and `created_at`, and leave out fields without a value instead of sending `null` [live].

| Operation                                | Request                                                                                                                  | Success                       | Errors                                  |
| ---------------------------------------- | ------------------------------------------------------------------------------------------------------------------------ | ----------------------------- | --------------------------------------- |
| `GET /v1/body_measurements`              | `page`, `pageSize` (default 10, maximum 10)                                                                              | `200`, a page of measurements | `400`                                   |
| `POST /v1/body_measurements`             | The measurement itself, not wrapped                                                                                      | `201`, empty body             | `400`, `409` if the date has one        |
| `GET /v1/body_measurements/{date}`       | None                                                                                                                     | `200`, the measurement        | `404`; `400` for an invalid date [live] |
| `PUT /v1/body_measurements/{date}`       | The measurement without `date`. **Overwrites every field: what is left out becomes null**                                | `200`                         | `400`, `404`                            |
| `PUT /v1/body_measurements/{date}/image` | The raw image: JPEG, PNG or WebP, up to 10 MB and 50 megapixels, converted to JPEG within 900x1200. Replaces the picture | `200`, the measurement        | `400`, `404`, `413`, `415`              |

All [spec] unless marked. There is no date filter and no way to delete an entry.

- **hevycli:** all five missing.
- **Agent use: high for the first four.** Body weight and measurements show whether a program works, and relate to bodyweight exercises. A plain `PUT` with only a new weight wipes the other measurements of that day, which an agent will do unless it reads the entry first.
- **Agent use: low for the picture.**

### Pinned notes on exercise templates

A note pinned to an exercise itself. Hevy shows it on that exercise in workouts, routines and the exercise details [spec]. These are separate from the `pinned_notes` inside a workout or routine.

Fields: `id` (UUID), `exercise_template_id`, `content` (1 to 10,000 characters), `created_at` [spec].

| Operation                          | Request                                                               | Success                     | Errors       |
| ---------------------------------- | --------------------------------------------------------------------- | --------------------------- | ------------ |
| `GET /v1/pinned_notes`             | `page`, `pageSize` (default 100, maximum 100), `exercise_template_id` | `200`, a page, oldest first | `400`        |
| `POST /v1/pinned_notes`            | `{"pinned_note": {"exercise_template_id", "content"}}`                | `201`, the note             | `400`        |
| `PUT /v1/pinned_notes/{noteId}`    | `{"pinned_note": {"content"}}`                                        | `200`, the note             | `400`, `404` |
| `DELETE /v1/pinned_notes/{noteId}` | None                                                                  | `204`                       | `404`        |

All [spec]. An unknown `exercise_template_id` in the filter gives an empty list, not an error [live].

- **hevycli:** all four missing.
- **Agent use: high.** This is where standing coaching instructions belong ("stop at shoulder height, left side is injured"): written once, shown in every workout, and removable.

### Webhooks

Not in the specification. Documented on the portal.

**Personal webhook** (Hevy Pro, set on the API key page) [portal]:

- Hevy sends `POST` with `{"workoutId": "..."}` every time the user saves a new workout.
- An optional `Authorization` header value is sent with each request, so the receiver can check the sender.
- The receiver must answer `200` within 5 seconds. Anything else is tried again after 1, 5 and 15 minutes, then Hevy removes the webhook and sends an email. Redirects are not followed.
- It fires for new workouts only. Edits and deletions come only through `GET /v1/workouts/events`.

**App webhook** (OAuth apps) [portal]: the body is `{"type": "workout.created", "workoutId", "userId"}`, signed in the `Hevy-Signature` header with HMAC-SHA256 and the client secret.

**Undocumented management endpoint**, `/v1/webhook-subscription`:

- `GET` answers `404` with "Webhook subscription not found" when there is none; a path that does not exist answers differently [live].
- `POST` with `{"url", "authToken"}` gives `201` and replaces the current one. `GET` then returns `{"url", "auth_token"}`. `DELETE` gives `200` [coach].

- **hevycli:** left out on purpose, because a command-line tool is not a server.
- **Agent use: medium.** A webhook lets a cloud agent react when a workout is saved. Receiving it needs a public server, which a command-line tool is not, and setup by hand is needed once. Polling `workout events` works without one.

### Fields hevycli does not print

| Field                        | Where                              | Agent use                         |
| ---------------------------- | ---------------------------------- | --------------------------------- |
| `exercises[].pinned_notes[]` | Workouts, routines, events         | High: lost separation on update   |
| `page`, `page_count`         | Every list except `workout events` | High: partial data looks complete |
| `media[]`                    | Workouts, events                   | Low                               |
| `thumbnail_url`              | Exercise templates                 | Low                               |

hevycli also leaves out nullable fields without a value instead of printing `null`. **Agent use: low**, as long as it is documented.

## What hevycli does that the API does not

These are computed in hevycli. None is wrong because of that, but none can be compared with an API result.

| Feature                                                       | How                                                                |
| ------------------------------------------------------------- | ------------------------------------------------------------------ |
| `stats summary`, `stats progress`, `stats records`            | Downloads every workout: `cmd/stats/stats.go:38`                   |
| `workout list --since` and `--until`                          | Pages newest first and filters: `cmd/workout/list.go:170`          |
| `workout events --type`                                       | Filters what was fetched; with `--page`, only that page            |
| `routine list --folder`                                       | Reads every page and filters                                       |
| `exercise search` with `--muscle` and `--equipment`           | Reads the library and filters: `cmd/exercise/search.go:193`        |
| `--all` on every list                                         | Reads every page, starts again once if the number of pages changes |
| Pounds in tables                                              | Converts from kilograms; JSON is always kilograms                  |
| A second try for a read that got no answer; never for a write | `internal/api/retry.go:11`                                         |
| `is_private` required on `workout update`                     | Stricter than the API, on purpose: `cmd/workout/update.go:150`     |

hevycli has no command that calls an endpoint the API lacks.

## What the API does not offer

An agent will be asked for these, and no hevycli change can provide them through the documented API:

- Delete a workout, routine, folder, exercise template or body measurement.
- Rename or reorder a folder.
- Read a workout's `is_private` or a routine's own `notes`.
- Link a new workout to a routine.
- Set a target RPE on a routine.
- Schedule a routine on a day.
- Edit a custom exercise.
- Remove an image from a workout.

Hevy also runs its own server for AI assistants at `https://mcp.hevy.com/mcp`, with OAuth sign-in. Its documentation lists reading workouts, routines, folders, preferences and exercise history, searching exercises, and creating or updating routines, folders, plans and custom exercises. It lists no tool that logs or edits a workout, and none for body measurements or pinned notes [mcp].

## Open work that already touches these gaps

| Item                      | Covers                                                                              | Leaves open                                                                                   |
| ------------------------- | ----------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------- |
| Pull request #143, HEV-21 | Local days for `workout list --since`/`--until` and `workout events --since`        | Exact times in `--since`                                                                      |
| Pull request #144         | Weight and reps in the `routine get` table                                          | Rest time, distance, duration                                                                 |
| Pull request #145         | `pinned_notes` in workout and routine JSON                                          | `media`, `thumbnail_url`                                                                      |
| Pull request #146         | An agent skill that documents the gaps and workarounds. It depends on #143 and #145 | Its table of exercise types lists types to create, not the four other types that are returned |
| HEV-55                    | Which left-out fields to print                                                      |                                                                                               |
| HEV-62                    | Decimal `distance_meters` in update                                                 | The same refusal in create                                                                    |
| HEV-63                    | `"folder_id": null` in `routine update`                                             | A `--folder` flag                                                                             |
| HEV-319                   | Whether the API returns both `reps` and `rep_range`                                 |                                                                                               |

No open task covers exercise history, user info, body measurements, pinned notes on templates, workout images, webhooks, page counts, dropped unknown fields or the shared `API_ERROR` code.

## Open questions

Write behaviour could not be tested, because the only account available is real training data.

1. **Does `routine update` without `notes` delete the routine's notes?** Pull request #146 says so. The API never returns them, so only a write followed by a look in the app can show it.
2. **Do rep ranges written through the API still show as blank in the Hevy app?** The report is from February 2026, and the specification has changed since. It needs a test routine and a look in the app.
3. **Does the API return `reps` and `rep_range` together?** The specification's example has both. No routine that could be read here has a rep range.
4. **What does the API do with `"exercises": null`?** hevycli no longer sends it: it refuses a file without `exercises` (HEV-695). Version 0.5.0 and older did. A refusal by the API was harmless; an empty workout or routine was not.
5. **Does `workout update` keep the workout's images?** The request has no `media` field and the specification does not say.
6. **What does an update without `is_private` do today?** The specification says it becomes public; one user reported `500`. hevycli never sends such a request.
7. **Is the routine limit `403` or `409`?** The specification says `403`; [coach] saw `409` in September 2026.
8. **Does creating an exercise return an integer or a UUID?** The specification says integer. Templates that are read have UUIDs.
9. **Which unit do `abdomen`, `waist`, `hips`, thighs and calves use?** Probably centimeters. It needs a value entered in the app and read back.
10. **Will `/v1/webhook-subscription` stay?** It is undocumented, so Hevy can change or remove it without notice.

## Not covered

- **No write was sent to the real API.** Everything about creates, updates and deletes comes from the specification, from [coach], or from the fake server.
- **Hevy's help center and `hevyapp.com` pages refuse automated reads.** The help article was read only as search extracts, and Hevy's page about its assistant connectors and its community updates were not read. An API announcement there could have been missed.
- **The other open-source clients were not all read.** GitHub lists dozens. Seven were downloaded and searched for API behaviour, not read in full; the two cited here are the ones with evidence from real requests or user reports.
- **OAuth was not tried**, because hevycli uses a personal key.
