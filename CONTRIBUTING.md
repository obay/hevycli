# Contributing

How a change gets into hevycli, from the first edit to a release. What GitHub and CI enforce of this is in the [repository policy](docs/policy/repository-policy.md); what the repository is and where things live is in [AGENTS.md](AGENTS.md).

## Where to write

- **Questions and ideas,** also for a new command or different output: [Discussions](https://github.com/obay/hevycli/discussions).
- **Confirmed bugs,** which you can repeat: [Issues](https://github.com/obay/hevycli/issues). If you are not sure that it is a bug, ask in Discussions.
- **Security problems:** only the private report in [SECURITY.md](SECURITY.md), never a discussion, an issue or a pull request.

## Prerequisites

You need Git, Go, Node.js (for the document checks) and, for `make package` only, GoReleaser and Syft. No Hevy account is needed to build or test. [Onboarding](docs/onboarding.md) has the steps from a clean machine.

## Work records and branches

- **Outside contributors:** start a discussion first for a new command or a change to existing output, so that nobody builds what the [build plan](docs/plan.md) rules out. A small fix can go straight to a pull request. Any branch name on your fork is fine.
- **The maintainer and the maintainer's sessions:** every change has a task in xTasks, the maintainer's private tracker. Its key, such as `HEV-123`, goes into the branch name and the commits. Each task has its own branch and its own worktree, cut from `origin/main`.

Nobody pushes to `main` directly, force-pushes, or rewrites history that is already published.

## Commits

- One commit is one change. If the message needs "and", it is two commits.
- Messages follow [Conventional Commits](https://www.conventionalcommits.org/): `type(scope): description`, in the imperative, under 72 characters. The release notes leave out `docs`, `test`, `ci` and `chore` commits.
- Stage files by name, so that nothing unrelated gets in.
- Never commit a credential. See [Dependencies and security](#dependencies-and-security).

## Tests

- **Test first.** A fix or a change in behaviour starts with a test that fails without it, in a commit of its own before the change.
- **Test through the command line where possible.** Most tests in `cmd/` run the built binary against a fake server with raw JSON.
- **Never write to a real Hevy account**, by test, script or hand. Prove writes with `httptest` and raw JSON fixtures.

## Before you open a pull request

```bash
make build
make test
make lint
make scan
make docs
```

Each ends with exit code 0. [README.md](README.md#build-test-and-check) says what each one prints. Then rebase onto the current `main`; never merge `main` into your branch.

### Pull request checklist

- [ ] It says what changes for users and scripts.
- [ ] It names its issue, discussion or task.
- [ ] Only files that belong to the change are in it.
- [ ] The five commands above pass.
- [ ] Every document that the change makes wrong is corrected in the same pull request.
- [ ] A change that users will notice is described for the next version's section of `CHANGELOG.md`.
- [ ] It links the requirements, design and decision records it needs, or says `not required` and why.
- [ ] No secret is in any commit.

### When a record is required

The content of a change decides, never its size.

- **[Requirements](docs/prd/README.md):** a new capability, or a material change to what users and scripts see.
- **[Design](docs/tdd/README.md):** a change to an interface, stored data, a trust boundary or the release path, one that needs a migration, or one with real operational risk.
- **[Decision](docs/adr/README.md):** a choice with a lasting effect on any of those, or on what can be changed later.

Maintenance, fixes and dependency updates need none, as long as they do none of the above.

## Style

- **Go:** `gofmt`, and no findings from `make lint`.
- **Markdown:** one line per paragraph, never wrapped by hand; aligned tables; a language on every code block; Mermaid for diagrams. `make docs` checks formatting, links and that the diagrams parse. This command fixes the formatting:

```bash
npx --yes prettier@3.10.3 --prose-wrap never --print-width Infinity --write "**/*.md"
```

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

## Dependencies and security

- **Dependencies** are declared in `go.mod` and locked in `go.sum`. They come through the Go module proxy, checked against the Go checksum database. A new one needs a reason in the pull request, and the review checks it.
- **Known vulnerabilities:** `make scan` fails when the code calls a vulnerable function. On a pull request CI fails only for calls that `main` does not have, and warns about the others: `make scan-new-vulnerabilities` does the same. If `make scan` fails for something your change did not add, say so in the pull request.
- **Secrets:** `make scan` reads every commit of the branch. A made-up test value that looks like a key goes into `.gitleaksignore` with its fingerprint. A real one is revoked first and reported to the maintainer, because removing it from the branch does not make it secret again.
- **A vulnerability in hevycli** is never reported in a discussion, an issue or a pull request. [SECURITY.md](SECURITY.md) has the private way.

## Release

Only the maintainer, or a session the maintainer asked to, publishes a release.

1. Through a pull request, add a section for the version to `CHANGELOG.md`, with the tag and the date as its heading, such as `## v1.0.0 - 2027-01-31`. Set `.go-version` to the [latest Go](https://go.dev/dl/) if it is older: the release is built with exactly that version, and stops when it has a known vulnerability that hevycli is exposed to.
2. Run `make e2e-live` on the commit to be released, as described under [Live read-only tests](#live-read-only-tests).
3. Tag that commit and push the tag:

   ```bash
   git tag v1.0.0
   git push origin v1.0.0
   ```

4. The Release workflow scans for known vulnerabilities, builds the archives with their dependency inventories, signs the checksums, publishes the GitHub release and updates the Homebrew tap and the Scoop bucket. Last, it attests the provenance. It stops before it publishes anything if the changelog section is missing or empty, or if the scan or the signature fails.
5. Check the result as described in the [runbook](docs/runbook.md#release-verification).

**Do not rename or move `.github/workflows/release.yaml`.** Its path is part of the identity that signs, and users check it: see [ADR-0002](docs/adr/0002-sign-releases-without-a-key.md).

A pushed tag is never moved or reused. A mistake is corrected in a new version.

## Exceptions and emergency changes

A rule that cannot be met is recorded in the [repository policy](docs/policy/repository-policy.md#exceptions), with an owner, a reason, what protects the repository meanwhile, a task and an end date.

An emergency, such as a release that leaks API keys, may change the order of the steps but not skip the record. The checks on `main` cannot be bypassed, not even by an administrator, so an emergency fix is a pull request too. Whatever was left out, such as a test or a document, follows in its own pull request, and the runbook gets what was learned.
