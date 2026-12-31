# hevycli: facts for automated contributors

What this repository is and where things are. How to change it is in [CONTRIBUTING.md](CONTRIBUTING.md): read it before the first commit, because every pull request goes through the [merge procedure](CONTRIBUTING.md#merge-procedure) there. This file does not repeat those rules.

## What this repository is

hevycli is a command-line gateway between an AI agent, a script or a person and the [Hevy](https://www.hevyapp.com/) fitness app. It reads and writes the account that an API key belongs to, through Hevy's public API, and prints JSON, tables or plain text.

**Outside its boundaries:**

- It is not interactive: no screens and no prompts ([ADR-0001](docs/adr/0001-hevycli-is-not-interactive.md)).
- It has no command that passes a raw request through to the API.
- It is not a server and receives no webhooks.
- It has no service, database or telemetry of its own. The Hevy API is the only thing it talks to.

What gets built next, and what does not, is in the [build plan](docs/plan.md).

## Commands

Run these, not something inferred from the build files. CI runs the same ones.

| Command         | Does                                                                                                    |
| --------------- | ------------------------------------------------------------------------------------------------------- |
| `make build`    | Builds `./hevycli`                                                                                      |
| `make test`     | Runs every test, then those of the commands again with colour forced on and with `axi` in place of JSON |
| `make lint`     | Runs golangci-lint, also on the live suite                                                              |
| `make scan`     | Looks for secrets in every commit of the branch, and for known vulnerabilities that are used            |
| `make package`  | Builds unsigned release archives in `dist/`, without publishing. Needs GoReleaser and Syft              |
| `make smoke`    | Checks the archives in `dist/` and starts the one for this machine                                      |
| `make version`  | Prints the version, derived from the Git tag                                                            |
| `make docs`     | Checks the documents: formatting, lint, required files, links, template markers, diagrams               |
| `make e2e-live` | Reads a real Hevy account. Only as described in [Live read-only tests][live]                            |

Two more are for CI: `make scan-new-vulnerabilities` looks only for vulnerabilities that the branch adds to `origin/main`, and `make codeowners` asks GitHub for errors in `CODEOWNERS` at a pushed commit.

[live]: CONTRIBUTING.md#live-read-only-tests

## Component map

| Path                    | Owns                                                                                                                                         |
| ----------------------- | -------------------------------------------------------------------------------------------------------------------------------------------- |
| `main.go`, `cmd/`       | The command tree, one package per group. `cmd/root.go` holds the global flags, error output, exit codes                                      |
| `internal/api/`         | The only code that talks to Hevy: requests, one retry for reads, redirects, API types, error codes                                           |
| `internal/cmdutil/`     | What commands share: loading the configuration, making the client, paging, checking IDs and titles, printing the result in the chosen format |
| `internal/config/`      | The config file and the `HEVYCLI_*` variables                                                                                                |
| `internal/output/`      | JSON, table, plain and `axi` output, units, and removing control characters from stored text. `axi` is switched off: [plan](docs/plan.md)    |
| `internal/toon/`        | TOON to JSON and back, the only user of the TOON library. Switched off for now: [plan](docs/plan.md)                                         |
| `e2e/`                  | The live, read-only test suite. `e2e/guard.go` lists every command and says which ones the suite may run                                     |
| `scripts/releasenotes/` | Takes a version's section out of `CHANGELOG.md` for the release                                                                              |
| `scripts/doccheck/`     | The document check behind `make docs`                                                                                                        |
| `scripts/mermaidcheck/` | The check of the Mermaid diagrams, also behind `make docs`, with its npm packages                                                            |
| `scripts/newvulns/`     | The comparison behind `make scan-new-vulnerabilities`                                                                                        |
| `scripts/attestation/`  | Says when the owner has to attest the documents again, for the Attestation workflow                                                          |
| `scripts/codeowners.sh` | The check behind `make codeowners`                                                                                                           |
| `scripts/smoke.sh`      | The check behind `make smoke`                                                                                                                |
| `docs/`                 | [Architecture](docs/architecture.md), runbook, onboarding, policy and records                                                                |

Tests in `cmd/` read `docs/prd/PRD-0001-hevycli.md`: its command reference and examples have to match the program.

## Prohibited paths and actions

- **Never create, update or delete anything on a real Hevy account.** Most of it cannot be deleted again through the API.
- **Never publish a release, push a tag or move one** unless the maintainer asked for exactly that. A pushed `v*` tag publishes to GitHub, Homebrew and Scoop at once.
- **Never rename or remove a CI job.** The ruleset of `main` matches the required ones by name, so every pull request would be blocked. The [repository policy](docs/policy/repository-policy.md#enforced-in-the-pipeline) says which ones they are.
- **Never edit `dist/` or `hevycli`:** they are build output and not in Git. `go.sum` is written by the `go` command only. Nothing in the repository is vendored, and no source file is generated.
- **Never edit the template files** in `docs/prd/`, `docs/tdd/` and `docs/adr/` to write a record. Copy them.

What a merge sets off: CI on `main`, and nothing else. It releases nothing.

## Data and secrets

- **The repository is public**, with everything in it: code, documents, commit messages and pull requests.
- **Never put an API key, token or password** into a file, a commit, a command line or an output that is kept.
- **Workout, routine and body data of a real account is personal.** It does not go into tests, documents, issues or pull requests. Fixtures are made up.
- **The maintainer's email and postal addresses are not published.** Security reports go through GitHub, as [SECURITY.md](SECURITY.md) says.

## Network and tools

- Building and testing need the Go module proxy and the npm registry. The tests use local fake servers and need no Hevy account.
- `make scan` also needs the Go vulnerability database, `vuln.go.dev`.
- The Hevy API allows [1,000 requests in 5 minutes per IP address](docs/api-parity.md), so sessions on one machine share the limit. Do not run the live suite in two sessions at once.

## Attribution

New commits from the maintainer and the maintainer's sessions carry no AI trailers. What applies to outside contributors is under [AI trailers](CONTRIBUTING.md#ai-trailers-in-outside-contributions). An automated contributor never adds `Signed-off-by`.

## Where decisions are recorded

- Material decisions: [docs/adr/](docs/adr/README.md), one per file.
- Requirements: [docs/prd/](docs/prd/README.md). Technical designs: [docs/tdd/](docs/tdd/README.md).
- What the Hevy API offers and what hevycli covers: [docs/api-parity.md](docs/api-parity.md).
- What is enforced, and every exception: [docs/policy/repository-policy.md](docs/policy/repository-policy.md).

## Honesty

- A fact that the repository cannot answer is marked as open, with an owner. It is never filled with a guess.
- A command that was not run has no result to report, and a check that was skipped is reported as skipped.
