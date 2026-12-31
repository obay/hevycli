# Technical design documents

How an approved requirement will be built, tested, released and undone, written before the code makes the design expensive to change.

Here **TDD means technical design document**, not test-driven development.

## When one is required

When a change touches an interface, stored data, a trust boundary or the release path, needs a migration or a fixed order of releases, or carries real operational risk. Maintenance and fixes that do none of this need none.

## Local process

1. Copy [`TDD-template.md`](TDD-template.md) to `TDD-NNNN-short-title.md` with the next number.
2. Name the requirements it satisfies.
3. The maintainer approves it.
4. Add it to the index.
5. When the implementation turns out differently, change the design before that pull request is approved.

Statuses: `draft`, `in-review`, `approved`, `implementing`, `delivered`, `cancelled`, `superseded`.

## Index

| ID       | Title                                          | Status    | Date       | Requirements               | Decisions                                              |
| -------- | ---------------------------------------------- | --------- | ---------- | -------------------------- | ------------------------------------------------------ |
| TDD-0001 | [Signed releases](TDD-0001-signed-releases.md) | delivered | 2026-12-30 | None: a baseline exception | [ADR-0002](../adr/0002-sign-releases-without-a-key.md) |

Work that is already planned is designed in the [build plan](../plan.md), with its scope and exit evidence for each increment. That file was written before this directory existed.
