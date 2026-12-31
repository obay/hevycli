# Decision records

One material decision per file. The code shows what was chosen. A record says **why**, what was rejected, and what it costs.

## When a decision needs a record

When it has a lasting effect on architecture, interfaces, data, security, operation or cost, or on what can be changed later. The test: would somebody who arrives in a year have to guess the reason, or reopen the debate?

Write it when the decision is made. Afterwards the rejected options are forgotten.

## Local process

1. Copy [`adr-template.md`](adr-template.md) to `NNNN-short-title.md` with the next number. Numbers are never reused.
2. Open it as `proposed` in a pull request. The maintainer decides, and it becomes `accepted` or `rejected`. A rejected record is kept.
3. Add it to the index.
4. An accepted record is not changed to say something else. A new record supersedes it, and the two link to each other.

Statuses: `proposed`, `accepted`, `rejected`, `deprecated`, `superseded`.

## Index

| ID       | Title                                                                        | Status   | Date       |
| -------- | ---------------------------------------------------------------------------- | -------- | ---------- |
| ADR-0000 | [Record architecture decisions using MADR](0000-use-madr.md)                 | accepted | 2026-12-28 |
| ADR-0001 | [hevycli is not interactive](0001-hevycli-is-not-interactive.md)             | accepted | 2026-12-26 |
| ADR-0002 | [Sign releases without a key](0002-sign-releases-without-a-key.md)           | accepted | 2026-12-30 |
| ADR-0003 | [Three equal output formats](0003-three-equal-output-formats.md)             | accepted | 2026-12-31 |
| ADR-0004 | [Read and write TOON with toon-go](0004-read-and-write-toon-with-toon-go.md) | accepted | 2026-12-31 |

## Decisions without a record

Two more decisions of 2026-12-26, no raw `api` command and no webhooks, are in the [build plan](../plan.md#direction). Choices from before that date, such as Go and the libraries, have no record, and their rejected options are not known. The first change to one of them starts its record.
