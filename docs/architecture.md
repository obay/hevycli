# Architecture

How hevycli works **today**. What it will become is in the [build plan](plan.md), and only there.

## Purpose and quality attributes

_What is it for, and which qualities is it built to hold?_

hevycli lets an AI agent, a script or a person read and write a Hevy account from the command line. The qualities it is built to hold, in this order:

- **The API key goes nowhere else.** hevycli sends it to the configured address only, and does not follow a redirect to another host or from `https` to `http`.
- **No write happens twice, and none is reported wrongly.** A create or update is never sent again after a failure. When its outcome is unknown, the error says so.
- **Output is predictable for programs.** With `-o json`, results and errors are JSON, and exit codes tell the kinds of failure apart.
- **It never waits for a person** ([ADR-0001](adr/0001-hevycli-is-not-interactive.md)).

There is no availability or latency target, because nothing runs permanently. A single request ends after 30 seconds at most.

## Context

_Who and what does it talk to?_

An agent, a script or a person starts hevycli as a process. It reads its settings, calls the Hevy API over HTTPS, prints the result and ends.

```mermaid
flowchart LR
    U["AI agent, script or person"] -->|"command, JSON file or input"| H["hevycli process"]
    C["Config file and HEVYCLI_* variables"] -->|"API key, settings"| H
    H -->|"HTTPS, api-key header"| A["Hevy API"]
    H -->|"stdout, stderr, exit code"| U
    A --- D[("Hevy account")]
```

The boundary of this repository is the hevycli process. The Hevy API and the account behind it belong to Hevy.

## Components

_What are the parts, and what does each one own?_

```mermaid
flowchart TD
    M["main.go"] --> CMD["cmd: command tree, global flags, exit codes"]
    CMD --> U["internal/cmdutil: setup, paging, input checks, view of a record"]
    CMD --> O["internal/output: JSON, table, plain, axi, units"]
    CMD --> API["internal/api: requests, retry, types, errors"]
    CMD --> CFG["internal/config: file and variables"]
    U --> API
    U --> CFG
    U --> O
    CFG --> O
    U -. "switched off" .-> T["internal/toon: JSON to TOON and back"]
    O -. "switched off" .-> T
    API --> H["Hevy API"]
```

An arrow means "uses". No command of a build converts anything over the dotted ones until [increment 3](plan.md#increment-3-agent-contract) is complete. Two boundaries matter:

- **Only `internal/api` talks to Hevy.** It sends the key, tries a read a second time over a new connection, refuses unsafe redirects and turns API answers into error codes.
- **Only `cmd` decides what a command does.** `cmd/stats` calculates its numbers locally from the whole workout history, because the API has no statistics.

`e2e` and `scripts` are not part of the program. They test it and help to release it.

## Runtime and deployment topology

_Where does it run, and how does it get there?_

hevycli is one executable without a runtime or a server. It runs on the user's machine: macOS and Linux on amd64 and arm64, Linux on 386, and Windows on amd64 and 386. There are no environments such as test or production.

```mermaid
flowchart LR
    T["Tag v*"] --> R["Release workflow: GoReleaser"]
    R --> G["GitHub release: archives, inventories, signed checksums"]
    R --> P["GitHub attestations: provenance"]
    R --> B["obay/homebrew-tap"]
    R --> S["obay/scoop-bucket"]
    G --> M["User's machine"]
    B --> M
    S --> M
    P -. "checked by the user" .-> M
```

The tap and the bucket hold only the address and checksum of the archives. `go install` builds from the source instead. How a release is signed is in [TDD-0001](tdd/TDD-0001-signed-releases.md).

## Trust boundaries

_Where does the trust level change, and what is enforced there?_

| Boundary                   | What crosses it        | What is enforced                                                                                                                                          |
| -------------------------- | ---------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------- |
| hevycli to the API address | API key, training data | Redirects to another host or to `http` stop with `REDIRECTED`. IDs are escaped, so they cannot change the address. A configured `http` address is allowed |
| API answer to the terminal | Text that anyone typed | Control characters are removed from table and plain output, so stored text cannot send commands to the terminal                                           |
| Disk to hevycli            | API key, settings      | The config file is written with mode `0600`. The key is stored as plain text                                                                              |
| Pull request to CI         | Code of anyone         | CI runs with a read-only token and no secrets                                                                                                             |
| Release to tap and bucket  | Package definitions    | A GitHub App token that lasts one hour and can write only to these two repositories                                                                       |
| Release to the user        | The program            | The checksums are signed with the identity of the release workflow. Nobody has to check it: Homebrew and Scoop compare only the checksum                  |

## Data ownership and flows

_Which data does it own?_

- **Workouts, routines, folders and exercises belong to Hevy.** hevycli reads and changes them there and keeps no copy or cache.
- **The config file, `~/.hevycli/config.yaml`, is the only data hevycli stores.** It holds the API key and display settings.
- hevycli sends nothing to its maintainer.

## External interfaces and dependencies

_What contracts exist, and how do they fail?_

- **To users and scripts:** the commands, the JSON output, the error codes and the exit codes, as [README.md](../README.md#exit-codes) lists them. [CHANGELOG.md](../CHANGELOG.md) names every change to them.
- **To Hevy:** the public API, version `v1`. [api-parity.md](api-parity.md) compares it with hevycli, operation by operation. Hevy gives no promise about it that this repository knows of.

## Resilience and recovery

_What fails, and what happens then?_

| Failure                         | Read                                    | Create or update                                         |
| ------------------------------- | --------------------------------------- | -------------------------------------------------------- |
| No answer or no connection      | Tried once more, then exit code 5       | Not tried again. The error says whether it may be saved  |
| Rate limit                      | Exit code 4                             | Exit code 4                                              |
| Answer that cannot be read      | `DECODE_ERROR`, exit code 1             | The same, and the error says that it may have been saved |
| Page count changes while paging | The fetch starts again once, then fails | Does not apply                                           |

Nothing has to be recovered on the user's side, because hevycli holds no data besides its settings.

## Technology stack and support position

The versions are in [README.md](../README.md#major-technology-versions). One fact shapes the design: hevycli is built without cgo, so one machine builds every platform.

## Known constraints and risks

- **The API cannot delete** workouts, routines, folders or exercises. A wrong write stays until someone removes it in the app.
- **The API makes a workout public** when an update leaves out `is_private`, and never returns the setting. `workout update` therefore refuses a file without it.
- **The API needs a Hevy Pro subscription.**
- **Fetching every page is not a snapshot.** Data that changes meanwhile can be missed.
- **The macOS binary has no Apple signature.** The Homebrew cask removes the quarantine flag, or macOS would stop it. The signature of the release does not help here, because macOS does not know it.

## Decisions

The [decision index](adr/README.md) lists the records.
