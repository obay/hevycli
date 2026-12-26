# AGENTS.md

Local facts for anyone, person or agent, changing hevycli. General engineering practice lives elsewhere; this file records only what is specific to this repository.

## Merge procedure

Every change reaches `main` through a pull request. Nothing is pushed to `main` directly, and nothing merges on CI alone.

The same path applies to every pull request, whether it comes from an outside contributor or from the maintainer's own working sessions:

1. **The author opens the pull request and gets CI green.** The author does not merge it.
2. **A fresh reviewer session reviews it independently.** The reviewer is never the session or person that wrote the change. It checks:
   - **Code**: it is correct and does what the pull request says.
   - **Tests**: a fix or a behaviour change comes with tests that fail without it.
   - **Trust**: new dependencies, network calls, credentials, and anything that reaches the user's Hevy account.
   - **Behaviour**: any change that users or scripts will notice.
   - **Documents**: they still match what the code does.
   - **Live read-only suite**: run for any change to API calls, decoding or output, as described in [Live read-only tests](#live-read-only-tests).
3. **The reviewer posts a verdict where the author will read it: APPROVE, or the changes needed.** The verdict names the commit it reviewed. If changes are needed, the author makes them and the pull request goes back to step 2. Where the verdict goes depends on who opened the pull request:
   - **The maintainer or one of the maintainer's sessions**: on the author's xTasks task, the maintainer's private task tracker, and not on GitHub.
   - **An outside contributor**: on the pull request, because they cannot see xTasks. The comment stands on its own: it lists every change needed and does not refer to a task for the details.
4. **On APPROVE, the reviewer merges it with a rebase merge, at the commit it reviewed.** CI must be green on that commit. `gh pr merge <N> --rebase --match-head-commit <sha>` refuses to merge if the branch has moved. If `main` has moved since the review, the pull request is rebased onto it first; the reviewer then checks the new commit and waits for its CI before merging.

**Nobody asks the maintainer whether to merge.** The independent review and the tests decide. This applies to outside contributions too.

### AI trailers in outside contributions

An outside contributor's commit messages are their own statement about how the change was made. Trailers such as `Co-Authored-By: Claude …` or a `Claude-Session:` link are accepted as written:

- **The reviewer does not ask for them to be removed or added**, and does not block a pull request because of them.
- **The merge does not rewrite them.** The rebase merge keeps each commit message as the contributor wrote it; nobody squashes or edits a contributor's message to drop a trailer.
- **They change nothing about review.** The person who opens the pull request owns the change, and an AI-assisted change gets the same review as any other.

New commits from the maintainer and the maintainer's sessions carry no AI trailers; that rule binds them, not outside contributors. Commits already on `main` stay as they are: published history is never rewritten.

## What CI checks, and what enforces it

CI runs on every pull request to `main` (`.github/workflows/ci.yaml`):

| Job        | What it runs                                                                                                                   | Required to merge?                 |
| ---------- | ------------------------------------------------------------------------------------------------------------------------------ | ---------------------------------- |
| `test`     | `go build ./...`, `go test -race ./...`, and `go test ./cmd/... ./internal/tui/...` with colour forced on (`CLICOLOR_FORCE=1`) | Yes                                |
| `lint`     | `golangci-lint`, with `continue-on-error`                                                                                      | Yes, but it never fails: see below |
| `markdown` | `markdownlint-cli2` on every Markdown file except those ignored in `.markdownlint-cli2.yaml`                                   | Yes                                |

**The `main: required checks` ruleset enforces this on GitHub, for administrators too.** A pull request merges only when `test`, `lint` and `markdown` have passed on its latest commit. A missing or unfinished check blocks it like a failed one, and so does a direct push to `main` of a commit without passing checks. `gh api repos/obay/hevycli/rules/branches/main` shows the rules in force.

- **The required checks are matched by job name.** Renaming or removing a job in `ci.yaml` blocks every pull request until the ruleset is changed to match.
- **`lint` reports success even when it finds problems**, because of `continue-on-error`. Requiring it only makes the merge wait for it, until that line is removed.
- **Rebase is the only merge method GitHub accepts.** Squash merges and merge commits are turned off in the repository settings, for administrators too, so the merge button and `gh pr merge` cannot rewrite a contributor's commit messages. `gh api repos/obay/hevycli --jq '{allow_rebase_merge, allow_squash_merge, allow_merge_commit}'` shows the settings; only the first is `true`. An administrator can turn the others back on: do not, because step 4 of the merge procedure depends on it.
- **GitHub does not enforce the rest of the procedure.** It does not require the independent review, or that the branch is up to date with `main`. Those hold because the people and sessions merging follow them.

## Live read-only tests

`make e2e-live` builds hevycli and runs its read commands against the real Hevy API, as JSON and as human output, then compares the output with what the API returns. CI does not run it: it needs an API key, and without one it skips and tests nothing.

**Run it before each release, and in the review of any change to API calls, decoding or output.** Put the result on the pull request or its task. A failure blocks unless the same test also fails on `main` and already has a task.

```bash
HEVYCLI_API_KEY=<key> make e2e-live                          # this checkout
HEVYCLI_API_KEY=<key> make e2e-live REPO=/path/to/checkout   # another checkout, such as a pull request
```

- **`RUN INVALID` means Hevy's rate limit did not lift, not that hevycli is broken.** The suite waits out a limit for up to 10 minutes in total. After that it skips what it could not check and fails with that message. Run it again later, and do not record the run as a result.
- **One network failure is tried again, a repeated one fails the check.** A timeout or a dropped connection gets one more try, at most 5 times in a run, and each is logged as `network failure`. A check that still fails with `NETWORK_ERROR` or exit code 5 points at the network first: run the suite again before blaming hevycli.
- **Do not run it twice in a row or in two sessions at once.** The limit seems to apply to the whole machine, so runs slow each other down.
- **Keep the key out of files and shell history.** With 1Password: `HEVYCLI_API_KEY='op://<vault>/<item>/<field>' op run -- make e2e-live`.
- **The account is somebody's real training history, so only read commands run.** `e2e/guard.go` holds the allowlist and refuses anything else before the binary starts. Never add a command that writes; prove writes with `httptest` and raw JSON fixtures.
- **The guard checks the command line, not the code behind it.** Before running it on an outside pull request, read the diff: that code runs on your machine with your API key.
- **A new command needs an entry in `e2e/guard.go`**, in `ReadCommands` or `NotRun`. A normal `go test ./...` fails until it has one.
- **Failures name fields and positions, never values**, so the output is safe to share. To see the values, run the command by hand.
