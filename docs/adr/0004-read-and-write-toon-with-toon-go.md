---
adr-id: ADR-0004
status: accepted
date: "2026-12-31"
decision-makers:
  - "The session that planned the change, on the maintainer's order"
consulted: []
informed: []
service-id: "github.com/obay/hevycli"
work-record: HEV-689
supersedes: null
superseded-by: null
---

# Read and write TOON with toon-go

## Context and problem statement

[ADR-0003](0003-three-equal-output-formats.md) makes TOON an output format equal to JSON. An agent edits what `get` printed and sends it back, so `--file` has to read TOON too, without losing a value, a type, an empty list or a `null`.

Which code writes and reads it?

## Decision drivers

- What is lost or changed between `get` and `update` is written to somebody's training history, where most things cannot be deleted.
- hevycli is maintained by one person. TOON is young: its specification is a working draft, at version 4.4 after 14 months.
- Every dependency is in the program that holds the API key.

## Considered options

- **`github.com/toon-format/toon-go`**
- **`github.com/alpkeskin/gotoon`**
- **Our own code**

## Decision outcome

Chosen option: **`toon-go`, version 1.0.1**, because it is the only one of the two libraries that also reads TOON, it comes from the organisation that owns the specification, and it passed everything below.

Five rules go with it:

- **One package of hevycli imports it.** Replacing it is then a change in one place.
- **TOON is always made from JSON, and turned into JSON when read.** hevycli's types never go to the library directly. It refuses hevycli's set type (`toon: unsupported value of type api.SetType`), and it writes a time that Hevy did not send as year 1 instead of leaving it out. Through JSON, both formats also have the same fields by construction.
- **The JSON is turned into the library's ordered object, `toon.Object`, field by field.** The library sorts the fields of a Go map by name when it writes, which would lose the order.
- **Whole numbers beyond 2^53 − 1 are an error, in both directions.** The library holds every number as a `float64` and changes larger ones without an error: a `folder_id` of 123456789012345678 came out as 123456789012345680.
- **It reads in strict mode, which is its default.** A list with a wrong number of rows and a field that appears twice are then errors.

Strict mode does not notice a file that was cut off, so [the build plan](../plan.md#input-files) adds an end mark: the last line of a TOON file has to be `end_of: routine`, or the name of the other record. Requiring only the fields that must be there was tried and is not enough, as the next table shows.

### What was checked

On 2026-12-31, in a scratch copy of hevycli at `22f0e04` that is not kept:

| Check                                                                                                                                | Result                                      |
| ------------------------------------------------------------------------------------------------------------------------------------ | ------------------------------------------- |
| The test cases of the TOON specification, version 4.4, run by the library's own tests                                                | All passed                                  |
| hevycli's own tests for commands and packages, with every input file and every JSON output sent through TOON and back                | All passed; 317 files and 242 outputs equal |
| Every JSON object in hevycli's tests and documents, 286 of them, to TOON and back                                                    | All equal                                   |
| Random documents full of quotes, control characters, emoji, numbers as text, empty lists and `null`                                  | 1,045,246, all equal                        |
| A routine with `null`, an empty list, half-empty rep ranges, a title `100` and exercise IDs such as `12345678`, as an update request | The same bytes as from JSON                 |
| A list with a row missing, a field given twice, an ID or title without its quotes                                                    | Each an error, nothing guessed              |

**Cut files,** tested on 2026-12-31 with a prototype of these rules on top of the fix for HEV-691 (`94a52aa`). A routine of 36 lines and a workout of 38, each alone and wrapped, were cut after every line and given to `routine update` or `workout update`. A local fake server counted the requests, which were the same alone and wrapped:

| Rules                                     | Different incomplete routines sent | Different incomplete workouts sent |
| ----------------------------------------- | ---------------------------------- | ---------------------------------- |
| Strict mode only                          | 10                                 | 5                                  |
| And the required fields (K21 in the plan) | 4                                  | 1                                  |
| And the end mark                          | **0**                              | **0**                              |

With all rules, the reading code also refused a cut after every single byte, up to the final line break. In the second row the last set was sent without its weight, reps or rep range.

Two more results need care when it is built. An empty file reads as an empty record without an error, and so can broken JSON read as TOON. The [rules for input files](../plan.md#input-files) cover both.

### Consequences

- Good, because hevycli does not follow the specification itself.
- Good, because the licence is MIT, as hevycli's is, and the library brings no other dependency. The program grows by 134 kB, 1.1 per cent.
- Bad, because the library is young: its first release was on 2026-10-02 and version 1.0 on 2026-10-08. An update is reviewed like any dependency, and hevycli's round-trip tests have to pass.
- Bad, because reading a list header with very deep nesting takes quadratic time ([issue 33](https://github.com/toon-format/toon-go/issues/33)). hevycli reads only a file that its user gives it, so nobody else can use this.
- Bad, because TOON has no end mark of its own. Ours is an extra line that a file written by hand needs, and that other TOON tools read as a field named `end_of`.
- Bad, because reading gives Go maps, which have no order. hevycli does not need the order of a file, but a test of the order in its output has to look at the text.
- Bad, because `axi` cannot show a whole number beyond 2^53 − 1, which `json` can. Hevy's IDs are far smaller today.
- Neutral, because TOON is not always shorter. A made-up workout of 6 exercises takes 2,236 bytes, against 4,188 as hevycli prints JSON today and 2,194 as JSON without spaces. A short list of 10 workouts takes 1,058, against 2,207 and 1,615. It gains most where all rows have the same fields.

### Confirmation

The round-trip test in the exit evidence of [increment 3](../plan.md#increment-3-agent-contract) sends each kind of record from `get` back through every command that takes a file, as TOON and as JSON, and compares the bytes a fake server receives. Another cuts a file after every line and byte and expects that nothing is sent. A test checks that only one package imports the library.

## Pros and cons of the options

### toon-go

- Good, because it reads and writes, and follows version 4.4 of the specification.
- Good, because it is about 2,400 lines without tests, which can be read in a review.
- Bad, because of its age, as above.

### gotoon

- Good, because it is MIT licensed too.
- Bad, because it only writes TOON.
- Bad, because its last change was on 2025-11-24, before most of the current specification.

### Our own code

- Good, because there is no dependency.
- Bad, because it means writing and maintaining about as much code as the library has, for a specification that had four minor versions between July and October 2026.
- Bad, because the difficult part, when text needs quotes, is exactly where a mistake changes somebody's data.

## More information

The format: [TOON specification 4.4](https://github.com/toon-format/spec/blob/v4.4.0/SPEC.md).

Revisit when the specification reaches a new major version, when the library is no longer maintained, or when hevycli needs TOON for something that does not go through JSON.
