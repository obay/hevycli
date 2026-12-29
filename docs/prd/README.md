# Product requirements documents

What a material change must achieve, and how anyone can tell that it did. How it is built belongs in a [technical design](../tdd/README.md).

## When one is required

For a new capability, or a material change to what users and scripts see. Maintenance, fixes and dependency updates need none, as long as they change neither. The content of a change decides, never its size.

## Local process

1. Copy [`PRD-template.md`](PRD-template.md) to `PRD-NNNN-short-title.md` with the next number.
2. Open it as `draft`. It becomes `in-review` when it can be judged.
3. The maintainer approves it.
4. Add it to the index.
5. When it is delivered, mark it `delivered` and link the release.

Statuses: `draft`, `in-review`, `approved`, `implementing`, `delivered`, `cancelled`, `superseded`.

## Index

| ID       | Title                          | Status | Date    | Designs | Decisions                                                                      |
| -------- | ------------------------------ | ------ | ------- | ------- | ------------------------------------------------------------------------------ |
| PRD-0001 | [hevycli](PRD-0001-hevycli.md) | draft  | 2024-12 | None    | [ADR-0001](../adr/0001-hevycli-is-not-interactive.md) changed one of its goals |

The requirements of the current work are in the [build plan](../plan.md#requirements), each with an ID.
