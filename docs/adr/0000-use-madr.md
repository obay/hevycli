---
adr-id: ADR-0000
status: accepted
date: "2026-12-28"
decision-makers:
  - "The maintainer (@obay)"
consulted: []
informed: []
service-id: "github.com/obay/hevycli"
work-record: HEV-651
supersedes: null
superseded-by: null
---

# Record architecture decisions using MADR

## Context and problem statement

The reasons behind hevycli's larger choices were spread over pull requests, a private task tracker and the build plan. The result can be seen in the code. The reasons and the rejected options cannot, and an outside contributor cannot read the tracker at all.

Which format does this repository use to record decisions?

## Decision drivers

- The maintainer decided on 2026-12-28 that hevycli follows the xRepo repository baseline, which requires pinned MADR.
- A record is public, lives beside the code and is reviewed with it.
- Writing one needs no tool.

## Considered options

- **Markdown Architectural Decision Records (MADR), pinned to a version**
- **A format of our own**
- **No records: rely on pull requests and the tracker**

## Decision outcome

Chosen option: **MADR, pinned**, because the baseline requires it, and because its format is widely known and needs no tool.

The pinned template is [`adr-template.md`](adr-template.md) in this directory, copied from the baseline on 2026-12-28. The baseline does not name the MADR release its template comes from, so the file itself is the pin.

### Consequences

- Good, because the reasons stay readable for everyone who can read the code.
- Good, because a rejected option is not proposed again without knowing why it was rejected.
- Bad, because each record costs time at the moment when the author wants to move on.
- Neutral, because the index is one more document that has to stay correct.

### Confirmation

The review of a pull request checks whether it needs a record. `make docs` fails when the index links to a record that does not exist. Nothing checks by machine that a record was written.

## Pros and cons of the options

### MADR, pinned to a version

- Good, because contributors from elsewhere may know it already.
- Bad, because some of its sections are too much for a small decision.

### A format of our own

- Good, because it would fit exactly.
- Bad, because every reader would have to learn it.

### No records

- Good, because it costs nothing now.
- Bad, because it is the situation described above.

## More information

Revisit when the baseline changes its template.
