# AGENTS.md

Local facts for anyone, person or agent, changing hevycli. General engineering practice lives elsewhere; this file records only what is specific to this repository.

## Merge procedure

Every change reaches `main` through a pull request. Nothing is pushed to `main` directly, and nothing merges on CI alone.

The same path applies to every pull request, whether it comes from an outside contributor or from the maintainer's own working sessions:

1. **The author opens the pull request and gets CI green.** The author does not merge it.
2. **A fresh reviewer reviews it independently.** The reviewer is never the session or person that wrote the change. It reviews the code, the trust questions (new dependencies, network calls, credentials, anything that reaches the user's Hevy account), and any behaviour change users or scripts will notice. It posts a verdict with a recommendation: merge, or the changes needed.
3. **The maintainer approves each merge.** A pull request merges only after the maintainer has approved it. A reviewer's recommendation alone is not approval.
4. **The pull request is rebased onto current `main` and merged with a rebase merge.** If the reviewer asked for changes, the author makes them and the pull request goes back to step 2.

## What CI checks, and what enforces it

CI runs on every pull request to `main` (`.github/workflows/ci.yaml`):

| Job    | What it runs                                                 | Blocks a merge?        |
| ------ | ------------------------------------------------------------ | ---------------------- |
| `test` | `go build ./...` and `go test -race ./...`                   | No, not yet: see below |
| `lint` | `golangci-lint`, with `continue-on-error`, so it never fails | No                     |

**Until required status checks are configured on `main`, nothing enforces any of this.** GitHub does not block a merge with red or missing checks, and does not require a review. The procedure above holds because the people and sessions merging follow it, not because the forge stops them. Check that CI is green on the pull request's latest commit before asking for review, and again before merging.
