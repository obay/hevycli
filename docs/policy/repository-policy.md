# Repository policy

What is **actually enforced** in this repository, by what, and what is only written down. A rule in a document and a rule that blocks a merge are different things, and this page keeps them apart.

It is measured against the xRepo repository baseline, version 1, an internal standard of the maintainer that is not public. Its parts that matter here are repeated here, so this page can be read without it.

## Enforced by local validation

These fail when you run them. Nothing makes you run them before a push, but CI runs all of them again.

| Rule                                                                                                      | Command                      |
| --------------------------------------------------------------------------------------------------------- | ---------------------------- |
| The program builds and every test passes, also with colour forced on                                      | `make build`, `make test`    |
| No commit of the branch holds something that looks like a key. Known test values are in `.gitleaksignore` | `make scan-secrets`          |
| The code calls no function with a known vulnerability                                                     | `make scan-vulnerabilities`  |
| Markdown is formatted and passes the lint rules                                                           | `make docs`                  |
| The required files exist, relative links and headings resolve, no template marker is left                 | `make docs`                  |
| The commands in the product requirements match the program                                                | `make test`                  |
| Every command is on the live suite's list, as allowed or as never run                                     | `make test`                  |
| The packages match their checksums, and the one for this machine starts and reports its version           | `make package`, `make smoke` |

## Enforced in the pipeline

CI runs on every pull request to `main` and on every push to it (`.github/workflows/ci.yaml`):

| Job               | What it runs                                                                                                                                                                              | Required to merge?                 |
| ----------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------- |
| `test`            | The secret scan first, before any code of the change runs. Then `go build ./...`, `go test -race ./...`, and the tests that compare text again with colour forced on (`CLICOLOR_FORCE=1`) | Yes                                |
| `lint`            | `golangci-lint`, with `continue-on-error`                                                                                                                                                 | Yes, but it never fails: see below |
| `markdown`        | `make docs`, on every Markdown file except those ignored in `.markdownlint-cli2.yaml`                                                                                                     | Yes                                |
| `vulnerabilities` | `make scan-vulnerabilities`                                                                                                                                                               | No                                 |
| `package`         | `make package` and `make smoke`                                                                                                                                                           | No, exception E4                   |

- **The required checks are matched by job name.** Renaming or removing a job in `ci.yaml` blocks every pull request until the ruleset is changed to match.
- **`lint` reports success even when it finds problems**, because of `continue-on-error`. Requiring it only makes the merge wait for it, until that line is removed.
- **`vulnerabilities` can fail without a fault in the change**, when a vulnerability is published. That is why it does not block. A failure still needs a task.

The Release workflow runs on a pushed `v*` tag. It stops before it publishes anything when `CHANGELOG.md` has no section for the tag.

## Enforced by the platform

The `main: required checks` ruleset applies to everyone, administrators too. `gh api repos/obay/hevycli/rules/branches/main` shows the rules in force.

| Setting                                  | Value                                                                                                                                    |
| ---------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------- |
| Pull request required for `main`         | Yes, since 2026-12-28. No approving review is required: exception E1                                                                     |
| Required checks                          | `test`, `lint` and `markdown`, on the latest commit. A missing or unfinished check blocks like a failed one                              |
| Force-push to `main`, deletion of `main` | Refused, since 2026-12-28                                                                                                                |
| Who can bypass the rules                 | Nobody. An administrator can change the ruleset                                                                                          |
| Merge methods                            | Rebase only, so that nobody can rewrite a contributor's commit messages. Squash merges and merge commits are off, for administrators too |
| Secret scanning and push protection      | On, since 2026-12-28. GitHub refuses a push that holds a known kind of key                                                               |
| Private vulnerability reports            | On, since 2026-12-28                                                                                                                     |
| Dependency alerts                        | Off: exception E4                                                                                                                        |
| `CODEOWNERS`                             | GitHub requests the review. It does not wait for it: exception E1                                                                        |
| Token of the workflows                   | Read-only by default. Only the Release workflow can write, and it runs only for a tag                                                    |

`gh api repos/obay/hevycli --jq '{allow_rebase_merge, allow_squash_merge, allow_merge_commit}'` shows the merge methods; only the first is `true`. An administrator can turn the others back on: do not, because step 4 of the [merge procedure](../../CONTRIBUTING.md#merge-procedure) depends on it.

## Declared but not enforced

These hold because the people and sessions who work here follow them. The maintainer owns every row.

| Rule                                                                        | Why nothing enforces it                                        | Exception or task |
| --------------------------------------------------------------------------- | -------------------------------------------------------------- | ----------------- |
| An independent reviewer approves each change, and never its author          | One GitHub account cannot approve its own pull request         | E1                |
| The branch is up to date with `main` before the merge                       | GitHub does not check it; the reviewer does                    | E1                |
| The live read-only suite runs before a release and for changes to API calls | It needs a key to a real account, which CI must not have       | None planned      |
| No test or person writes to a real Hevy account                             | `e2e/guard.go` checks the suite, nothing checks a person       | None planned      |
| The linter finds nothing                                                    | `continue-on-error`, see above                                 | HEV-30            |
| Tests come before the change they prove                                     | The reviewer looks at the commits                              | E1                |
| Mermaid diagrams render                                                     | Checked by hand                                                | E4                |
| `CODEOWNERS` has no errors                                                  | Checked by hand: `gh api repos/obay/hevycli/codeowners/errors` | E4                |
| A material change has its requirements, design or decision record           | The reviewer decides                                           | E1                |
| Links to other sites work                                                   | They fail for reasons outside this repository                  | None planned      |
| Documents are attested every quarter                                        | No reminder exists                                             | E6                |

## Exceptions

Controls of the baseline that this repository does not meet. **None is approved yet: the maintainer has to approve each one, and the end dates are proposals.** The owner of all of them is the maintainer, [@obay](https://github.com/obay). The tasks are in the maintainer's private tracker.

| ID  | Control not met                                                                                                                            | Reason                                                                                                             | Protection meanwhile                                                                                                      | Task    | Ends       |
| --- | ------------------------------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------------- | ------- | ---------- |
| E1  | An approved review is required before a merge, and the platform merges on a green gate                                                     | Only one account has access, and GitHub does not let it approve its own pull requests. The reviewer merges by hand | The [merge procedure](../../CONTRIBUTING.md#merge-procedure): a separate session reviews and names the commit it approved | HEV-652 | 2027-03-31 |
| E2  | Business owner, technical owner and `CODEOWNERS` are durable groups                                                                        | The repository belongs to a personal account, which has no groups. Both owners are the same person                 | None for the case that the maintainer is unavailable. The code is public under the MIT license, so others can continue it | HEV-652 | 2027-03-31 |
| E3  | Releases are signed and carry a dependency inventory (SBOM) and a provenance statement. The build is reproducible from recorded inputs     | Not built yet. The Go version of a release is "the latest" and is recorded only in the workflow log                | Archives have SHA-256 checksums, which Homebrew and Scoop check. The same commit and Go version give the same binaries    | HEV-653 | 2027-03-31 |
| E4  | Every applicable check blocks, and dependencies are watched                                                                                | `package` is new, and branches without it would be blocked. The rest is not built                                  | `package` and `vulnerabilities` run on every pull request, and the reviewer sees them                                     | HEV-654 | 2027-03-31 |
| E5  | `SECURITY.md` names supported versions and a response time                                                                                 | The maintainer has not decided them                                                                                | It says so openly, and the private channel works                                                                          | HEV-655 | 2027-01-29 |
| E6  | Onboarding is verified by somebody without the maintainer's setup, the rollback is exercised, and the documents are attested every quarter | Nobody has done it yet                                                                                             | Both documents say so. CI repeats the build, tests, scan and packaging from a clean checkout                              | HEV-656 | 2027-03-31 |

## Changing this page

Change it in the same pull request as a check, a setting or an approval rule. When a check turns out not to work as described, that is a change too.
