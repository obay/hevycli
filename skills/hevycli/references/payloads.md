# hevycli request payloads

Files passed with `--file` must match these shapes exactly. They mirror the request structs in `internal/api/types.go`.

## Contents

- Workout create / update
- Routine create / update
- Sets: types and fields per exercise type
- Custom exercise
- Converting a `workout get` response into an update payload
- Routine updates
- Exercise notes in updates
- Distances that the update rounds
- Before you write

## Workout create / update

```json
{
  "workout": {
    "title": "Push Day",
    "description": "optional",
    "start_time": "2025-03-01T18:00:00Z",
    "end_time": "2025-03-01T19:05:00Z",
    "is_private": false,
    "exercises": [
      {
        "exercise_template_id": "79D0BB3A",
        "superset_id": null,
        "notes": "optional",
        "sets": [
          {"type": "warmup", "weight_kg": 60, "reps": 10},
          {"type": "normal", "weight_kg": 100, "reps": 8, "rpe": 8}
        ]
      }
    ]
  }
}
```

- `title`, `start_time`, `end_time`, `exercises` are required. Times are RFC 3339; use the user's timezone offset if known (`2025-03-01T18:00:00-08:00`) rather than guessing UTC.
- On `create`, `is_private` is optional (also settable with `--private`). `--title` overrides the file's title.
- `update` takes the same shape and replaces the whole workout. `is_private` is required on update: the API makes the workout public when it is omitted, and `workout get` does not return it, so ask the user.
- Exercises that share the same integer `superset_id` are a superset. Omit it otherwise.
- For several notes on one exercise, use `"pinned_notes": [{"content": "Elbows tucked"}, {"content": "Pause on the chest"}]`, in order. Hevy then ignores `notes`. On `update`, an empty list removes the notes. Routine exercises accept it too.

## Routine create / update

```json
{
  "routine": {
    "title": "Upper A",
    "folder_id": 123456,
    "notes": "optional",
    "exercises": [
      {
        "exercise_template_id": "79D0BB3A",
        "rest_seconds": 120,
        "notes": "optional",
        "sets": [
          {"type": "normal", "weight_kg": 80, "rep_range": {"start": 6, "end": 8}},
          {"type": "normal", "weight_kg": 80, "reps": 8}
        ]
      }
    ]
  }
}
```

- `folder_id` is a number (or omit / `null` for the default "My Routines" folder). On `create`, `--folder <id>` overrides it; `update` has no `--folder` flag.
- Routine sets have no `rpe`; they may use `rep_range` instead of `reps`.
- `update` takes `title`, `folder_id`, `notes` and `exercises`, and replaces the whole routine. A `folder_id` number moves the routine to that folder. `null` is dropped on update, so the routine stays in its current folder.

## Sets

`type` is one of `normal`, `warmup`, `dropset`, `failure`.

Which value fields to fill depends on the template's exercise type (see `exercise get <id> -o json` → `type`):

| Exercise type | Fields |
| --- | --- |
| `weight_reps` | `weight_kg`, `reps` |
| `reps_only` | `reps` |
| `bodyweight_reps` | `reps` (optionally `weight_kg` for added load) |
| `bodyweight_assisted_reps` | `weight_kg` (assistance), `reps` |
| `duration` | `duration_seconds` |
| `weight_duration` | `weight_kg`, `duration_seconds` |
| `distance_duration` | `distance_meters` (integer), `duration_seconds` |
| `short_distance_weight` | `distance_meters`, `weight_kg` |

Optional on workout sets: `rpe` (one of 6, 7, 7.5, 8, 8.5, 9, 9.5, 10; Hevy does not accept 6.5), `custom_metric`.

Units: `weight_kg` is kilograms even for imperial users. 225 lb → 102.06 kg. Round to two decimals.

## Custom exercise

Flags are usually easier than a file:

```bash
hevycli exercise create --title "Cable Fly (Low to High)" --type weight_reps \
  --muscle chest --equipment machine -o json
```

File form: `{"exercise": {"title": "...", "exercise_type": "weight_reps", "muscle_group": "chest", "equipment_category": "machine", "other_muscles": ["shoulders"]}}`.

Muscle groups: chest, shoulders, biceps, triceps, forearms, lats, upper_back, traps, lower_back, abdominals, quadriceps, hamstrings, glutes, calves, abductors, adductors, cardio, neck, full_body, other.
Equipment: none, barbell, dumbbell, kettlebell, machine, plate, resistance_band, suspension, other.

Search first, with a short query too (see "Exercise names" in `SKILL.md`): creating a duplicate of a built-in exercise splits the user's history.

## Converting a `workout get` response into an update payload

`workout get -o json` returns read-only fields that the update does not accept: `id`, `created_at`, `updated_at`, exercise `index` and `title`, the `id` and `created_at` of each note, set `index`. The recipe below removes them, removes null values, sets `is_private`, rounds `distance_meters` to whole meters (the update accepts only whole numbers), and wraps the result. It keeps `custom_metric`, and sends an exercise's notes as separate `pinned_notes` (see "Exercise notes in updates" below).

Before you use it, check these limits:

- `is_private` is required and `workout get` does not return it. Ask the user whether the workout is private and set `private` below to `true` or `false`. Never guess: `false` makes the workout public.
- The update replaces the full workout. Any exercise that is not in the file is deleted.

```bash
id="WORKOUT_ID"       # replace with the workout id
private="TRUE_OR_FALSE"  # replace with true or false; ask the user
src=$(mktemp); out=$(mktemp)
hevycli workout get "$id" -o json > "$src" || { echo "workout get failed" >&2; exit 1; }
jq --argjson private "$private" '{workout: ({
      title, description, start_time, end_time, is_private: $private,
      exercises: [.exercises[] | {
        exercise_template_id, superset_id,
        notes: (if (.pinned_notes // []) == [] then .notes else null end),
        pinned_notes: (.pinned_notes // [] | map({content}) | if . == [] then null else . end),
        sets: [.sets[] | del(.index)
               | if .distance_meters then .distance_meters |= round else . end
               | with_entries(select(.value != null))]
      } | with_entries(select(.value != null))]
    } | with_entries(select(.value != null)))}' "$src" > "$out" \
  && jq -e '.[].title | strings | length > 0' "$out" > /dev/null || { echo "could not build the payload" >&2; exit 1; }
```

Then:

1. Edit `$out`.
2. Show the user the change and get approval. List every distance that the recipe rounded (see below), so the user sees which values lose precision.
3. Check that nobody changed the workout since you fetched it (see "Before you write" below), then run `hevycli workout update "$id" --file "$out" -o json`.

## Routine updates

`routine get -o json` returns `rest_seconds`, exercise `pinned_notes`, `custom_metric` and `rep_range`, and the recipe below keeps them (for notes, see "Exercise notes in updates" below). It rounds `distance_meters` to whole meters, because the update accepts only whole numbers. It leaves out `folder_id`, so the routine stays in its current folder: resending the folder you read could move the routine back if it was moved since. Add `"folder_id": <id>` to `$out` only when the user asks to move the routine. If any set has a `rep_range`, warn the user before approval: an update reportedly makes the Hevy app show those sets with blank rep targets, and the API cannot set the display mode back (<https://github.com/chrisdoc/hevy-mcp/issues/261>). `routine get` does not return routine-level `notes`, so an update built from it deletes them. Ask the user whether the routine has routine notes. If it does, use one of these sources instead:

1. A full routine payload that you wrote earlier in this session. Only if nothing changed since: run the "Before you write" check against the snapshot you built it from.
2. A new full payload. Ask the user for every exercise, set, rest time, rep range and note.
3. The Hevy app. Ask the user to make the change there.

```bash
id="ROUTINE_ID"       # replace with the routine id
src=$(mktemp); out=$(mktemp)
hevycli routine get "$id" -o json > "$src" || { echo "routine get failed" >&2; exit 1; }
jq '{routine: ({
      title,
      exercises: [.exercises[] | {
        exercise_template_id, superset_id, rest_seconds,
        notes: (if (.pinned_notes // []) == [] then .notes else null end),
        pinned_notes: (.pinned_notes // [] | map({content}) | if . == [] then null else . end),
        sets: [.sets[] | del(.index)
               | if .distance_meters then .distance_meters |= round else . end
               | with_entries(select(.value != null))]
      } | with_entries(select(.value != null))]
    } | with_entries(select(.value != null)))}' "$src" > "$out" \
  && jq -e '.[].title | strings | length > 0' "$out" > /dev/null || { echo "could not build the payload" >&2; exit 1; }
```

Then edit `$out`, show the user the change and get approval. Check that nobody changed the routine since you fetched it (see "Before you write" below), then run `hevycli routine update "$id" --file "$out" -o json`. In the approval, list every distance that the recipe rounded (see below).

An update payload has `title`, `folder_id`, `notes` and `exercises`.

## Exercise notes in updates

An exercise can have several notes. `get` returns them separately in `pinned_notes`, oldest first, and joined into one string in `notes`. The recipes send only `pinned_notes`, because sending `notes` would merge them into one note. They send `notes` only when `get` returned no `pinned_notes`.

To change notes, edit the `pinned_notes` list in `$out`: change a `content`, or add or remove an entry. Do not add `notes` next to it, because Hevy ignores `notes` when `pinned_notes` is present. To remove all notes of an exercise, use `"pinned_notes": []`.

## Distances that the update rounds

Updates accept only whole meters, but `workout get` and `routine get` can return decimal `distance_meters`. The recipes round them, so even an update that does not touch a distance can change 125.25 m to 125 m. Before you ask for approval, list the values that will change and show them to the user:

```bash
jq -r '.exercises[] | .title as $ex | .sets[]
       | select(.distance_meters != null and .distance_meters != (.distance_meters | round))
       | "\($ex) set \(.index): \(.distance_meters) m -> \(.distance_meters | round) m"' "$src"
```

If the list is empty, no distance changes.

## Before you write

`get` rounds a decimal `reps` or `duration_seconds` to a whole number, so an update built from `get` writes the rounded value back, even when the user only changed other fields. Decimals are rare; if the user mentions one, warn them before the update.

The recipes edit a snapshot. If the user changed the same workout or routine in the Hevy app after you fetched it, the update overwrites that change. Right before the update, fetch it again and compare `updated_at` with the snapshot. This is a best-effort check: it fails on a missing (zero) timestamp, and it cannot catch an edit made in the seconds between this check and the update. Use `workout` or `routine` to match the update:

```bash
kind=routine   # or workout
hevycli "$kind" get "$id" -o json \
  | jq -e --slurpfile old "$src" '.updated_at as $now | ($now | startswith("0001-") | not) and $now == $old[0].updated_at' > /dev/null \
  || { echo "the $kind changed since you fetched it; start over" >&2; exit 1; }
```
