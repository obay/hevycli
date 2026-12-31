# Repository policy

What is **actually enforced** in this repository, by what, and what is only written down. A rule in a document and a rule that blocks a merge are different things, and this page keeps them apart.

It is measured against the xRepo repository baseline, version 1, an internal standard of the maintainer that is not public. Its parts that matter here are repeated here, so this page can be read without it.

## Enforced by local validation

These fail when you run them. Nothing makes you run them before a push, but CI runs all of them again.

| Rule                                                                                                      | Command                         |
| --------------------------------------------------------------------------------------------------------- | ------------------------------- |
| The program builds and every test passes, also with colour forced on                                      | `make build`, `make test`       |
| The linter finds nothing                                                                                  | `make lint`                     |
| No commit of the branch holds something that looks like a key. Known test values are in `.gitleaksignore` | `make scan-secrets`             |
| The code calls no function with a known vulnerability                                                     | `make scan-vulnerabilities`     |
| The change adds no call to a function with a known vulnerability, compared with `origin/main`             | `make scan-new-vulnerabilities` |
| Markdown is formatted and passes the lint rules                                                           | `make docs`                     |
| The required files exist, relative links and headings resolve, no template marker is left                 | `make docs`                     |
| Every Mermaid diagram parses                                                                              | `make docs`                     |
| GitHub finds no error in `CODEOWNERS`, such as an owner without access. The commit has to be pushed       | `make codeowners`               |
| The commands in the product requirements match the program                                                | `make test`                     |
| Every command is on the live suite's list, as allowed or as never run                                     | `make test`                     |
| Packages match their checksums, have an SBOM and the right Go version, and this machine's one starts      | `make package`, `make smoke`    |

## Enforced in the pipeline

CI runs on every pull request to `main` and on every push to it (`.github/workflows/ci.yaml`):

| Job               | What it runs                                                                                                                                                                          | Required to merge? |
| ----------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------ |
| `test`            | The secret scan first, before the build and the tests. Then `go build ./...`, `go test -race ./...`, and the tests that compare text again with colour forced on (`CLICOLOR_FORCE=1`) | Yes                |
| `lint`            | `golangci-lint`, also on the live suite                                                                                                                                               | Yes                |
| `markdown`        | `make docs`, on every Markdown file except those ignored in `.markdownlint-cli2.yaml`. Then `make codeowners`                                                                         | Yes                |
| `vulnerabilities` | On a pull request `make scan-new-vulnerabilities`, compared with `main`. On `main` itself `make scan-vulnerabilities`                                                                 | Yes                |
| `package`         | `make package` and `make smoke`                                                                                                                                                       | Yes                |

- **The required checks are matched by job name.** Renaming or removing a job in `ci.yaml` blocks every pull request until the ruleset is changed to match.
- **`vulnerabilities` fails a pull request only for what the pull request adds:** a call to a vulnerable function that `main` does not have. What `main` has too is a warning. The baseline wants every applicable check to block, and a check can only block if its author can make it pass. A vulnerability that is published overnight would otherwise stop every open pull request, also the one that fixes something else.
- **A vulnerability that `main` already has fails the job on `main`.** That blocks no pull request, and it needs a task.

The Release workflow runs on a pushed `v*` tag. It stops before it publishes anything when:

- the code calls a function with a known vulnerability, checked with the Go version in `.go-version`, which builds the release;
- `CHANGELOG.md` has no section for the tag; or
- an archive gets no dependency inventory, or the checksums cannot be signed.

Its actions are pinned to a commit, and GoReleaser, Syft and Cosign to a version. `make test` checks that. The provenance is attested after the release is published, so a failure there does not stop it.

The Attestation workflow runs every Monday and opens an issue when the owner has to [attest the documents](attestations.md). It blocks nothing.

## Enforced by the platform

The `main: required checks` ruleset applies to everyone, administrators too. `gh api repos/obay/hevycli/rules/branches/main` shows the rules in force.

| Setting                                  | Value                                                                                                                                    |
| ---------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------- |
| Pull request required for `main`         | Yes, since 2026-12-28. No approving review is required: exception E1                                                                     |
| Required checks                          | The five jobs of CI, on the latest commit. A missing or unfinished check blocks like a failed one                                        |
| Force-push to `main`, deletion of `main` | Refused, since 2026-12-28                                                                                                                |
| Who can bypass the rules                 | Nobody. An administrator can change the ruleset                                                                                          |
| Merge methods                            | Rebase only, so that nobody can rewrite a contributor's commit messages. Squash merges and merge commits are off, for administrators too |
| Secret scanning and push protection      | On, since 2026-12-28. GitHub refuses a push that holds a known kind of key                                                               |
| Private vulnerability reports            | On, since 2026-12-28                                                                                                                     |
| Dependency alerts                        | On, since 2026-12-30, for the Go modules and the npm packages in `scripts/`. GitHub opens no pull requests for them                      |
| `CODEOWNERS`                             | GitHub requests the review. It does not wait for it: exception E1                                                                        |
| Token of the workflows                   | Read-only by default. Only the Release publishing job can write and sign, for a tag only, and Attestation can write issues               |

`gh api repos/obay/hevycli --jq '{allow_rebase_merge, allow_squash_merge, allow_merge_commit}'` shows the merge methods; only the first is `true`. An administrator can turn the others back on: do not, because step 4 of the [merge procedure](../../CONTRIBUTING.md#merge-procedure) depends on it.

## Declared but not enforced

These hold because the people and sessions who work here follow them. The maintainer owns every row.

| Rule                                                                        | Why nothing enforces it                                        | Exception or task |
| --------------------------------------------------------------------------- | -------------------------------------------------------------- | ----------------- |
| An independent reviewer approves each change, and never its author          | One GitHub account cannot approve its own pull request         | E1                |
| The branch is up to date with `main` before the merge                       | GitHub does not check it; the reviewer does                    | E1                |
| The live read-only suite runs before a release and for changes to API calls | It needs a key to a real account, which CI must not have       | None planned      |
| No test or person writes to a real Hevy account                             | `e2e/guard.go` checks the suite, nothing checks a person       | None planned      |
| Tests come before the change they prove                                     | The reviewer looks at the commits                              | E1                |
| Mermaid diagrams look right on GitHub                                       | CI only checks that they parse and not how GitHub renders them | None planned      |
| Somebody acts on a dependency alert or a vulnerability in `main`            | CI on `main` and GitHub only report it                         | None planned      |
| A material change has its requirements, design or decision record           | The reviewer decides                                           | E1                |
| Links to other sites work                                                   | They fail for reasons outside this repository                  | None planned      |
| Documents are attested every quarter                                        | A workflow reminds the owner, but nothing makes them do it     | E6                |

## Exceptions

Controls of the baseline that this repository does not meet. **The maintainer approved E1 and E2 on 2026-12-30. The others are not approved, and their end dates are proposals.** The owner of all of them is the maintainer, [@obay](https://github.com/obay). The tasks are in the maintainer's private tracker.

| ID  | Control not met                                                                                                                            | Reason                                                                                                                                                                                              | Protection meanwhile                                                                                                                                                                      | Task    | Ends       |
| --- | ------------------------------------------------------------------------------------------------------------------------------------------ | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------- | ---------- |
| E1  | An approved review is required before a merge, and the platform merges on a green gate                                                     | There is one maintainer and nobody else to review. Only one account has access, and GitHub does not let it approve its own pull requests. No second account is planned. The reviewer merges by hand | The [merge procedure](../../CONTRIBUTING.md#merge-procedure): a separate session reviews and names the commit it approved. The [required checks](#enforced-by-the-platform) block a merge | HEV-680 | 2027-03-31 |
| E2  | Business owner, technical owner and `CODEOWNERS` are durable groups                                                                        | There is one maintainer, who is both owners, and nobody to be the backup. The repository belongs to a personal account, which has no groups                                                         | Changes are protected as in E1. Nothing covers the case that the maintainer is unavailable. The code is public under the MIT license, so others can continue it                           | HEV-680 | 2027-03-31 |
| E3  | Releases are signed and carry a dependency inventory (SBOM) and a provenance statement                                                     | Built on 2026-12-30, but no published release has them yet. Only the next one can prove signature and provenance                                                                                    | v0.4.2 and older have SHA-256 checksums. Snapshot builds proved the inventories, and the signing step with a test key                                                                     | HEV-653 | 2027-03-31 |
| E5  | `SECURITY.md` has a disclosure policy: when a reporter may publish the details, and when an advisory is published                          | The maintainer has not decided it. Supported versions and the response time were decided on 2026-12-30                                                                                              | `SECURITY.md` lists it as open, and the private channel works                                                                                                                             | HEV-655 | 2027-01-29 |
| E6  | Onboarding is verified by somebody without the maintainer's setup, the rollback is exercised, and the documents are attested every quarter | Not met: the maintainer's session did the run. The rollback was only rehearsed on copies. No attestation yet                                                                                        | [Evidence](evidence/2026-12-30-onboarding-and-rollback.md) of the run and rehearsal. A weekly check opens an issue                                                                        | HEV-674 | 2027-03-31 |

**The approval of E1 and E2 ends on their end date.** The baseline allows no exception without one. By then the maintainer approves them again with a new date, or the control is met.

**E3 ends when the [release verification](../runbook.md#release-verification) of the next release passes.** The macOS and Windows programs have no Apple or Microsoft signature. The baseline asks for a signature on each artifact, which the signed checksums give, and does not name these two, so this is a known constraint and not an exception.

## Changing this page

Change it in the same pull request as a check, a setting or an approval rule. When a check turns out not to work as described, that is a change too.
