---
adr-id: ADR-0003
status: accepted
date: "2026-12-31"
decision-makers:
  - "The maintainer (@obay): the three formats, their equality and the default"
  - "The session that planned the change, on the maintainer's order: everything else"
consulted: []
informed: []
service-id: "github.com/obay/hevycli"
work-record: HEV-689
supersedes: null
superseded-by: null
---

# Three equal output formats

## Context and problem statement

hevycli prints a table by default, and JSON or pipe-separated text on request. The JSON has every field; the table does not. The [build plan](../plan.md) recommended JSON as the default and left out TOON, the compact notation that AXI, the maintainer's standard for agent tools, uses for output.

On 2026-12-31 the maintainer decided otherwise: output is human friendly by default, AXI is the format for agents, JSON is the third, and all three are supported equally.

That leaves questions. How does an agent choose its format? Which rules of AXI hold in which format? What does "equally" mean for a view made for reading? What happens to the formats that exist?

## Decision drivers

- An agent must get its format reliably, without repeating a flag, and without a person's settings getting in the way.
- What one format has, all have. That must be testable, or it will not stay true.
- People and scripts that use the default or `-o json` today should notice only what the plan needs.
- Output of `get` is edited and sent back. Whatever is lost on the way out is lost in the Hevy account.

## Considered options

For how the format is chosen:

- **The human view always, unless a flag, a variable or the config file says otherwise**
- **The human view in a terminal, TOON or JSON when the output goes to a program**

For how the formats relate:

- **One result, written in three ways, and a test that compares them**
- **Each command builds its own output for each format, as today**

## Decision outcome

Chosen options: **an explicit choice only**, because the same command then always prints the same thing, and **one result written in three ways**, because only that keeps the formats equal when a command changes.

In detail:

- **The value is `axi`.** It names what the maintainer decided, and it stays right if AXI ever changes its notation. The error for a wrong value, such as `toon`, says that `axi` is TOON. One name is enough.
- **An agent sets it once.** `HEVYCLI_OUTPUT_FORMAT=axi` is the recommended way, because it holds only for the agent's own processes. `config set default-output axi` suits a machine that only an agent uses: on a shared one it would change the person's output too. The order stays as it is: flag, variable, config file, human view.
- **Short lists, counts, next steps, error codes and exit codes hold in every format.** They are about what is said, not how it is written.
- **Errors go to stdout in `axi` and `json`, and to stderr in the human view.** A program then reads one stream. A person's shell keeps working as it does.
- **Long text is never cut, in any format,** although AXI cuts it. A shortened note that is sent back is saved shortened.
- **A person gets every field from `get`, and from a list with `--full`.** The human view may add, order and label. It may not leave out, cut, or round a stored value. The [build plan](../plan.md#the-three-formats) names the few things that need `--verbose`.
- **`--quiet` removes the next steps in every format,** and in the human view also the line with counts and pages. In `axi` and `json` those are fields and stay.
- **`axi` stays switched off until it is equal.** A release made before that refuses it as an unknown value.
- **`table` stays the name of the human view, and the default.** `plain` stays exactly as it is and gains nothing. It is not one of the three, because fixed fields in fixed places are what it is for.

The rules, the fields of the short lists and the exit evidence are in the [build plan](../plan.md#the-three-formats).

### Consequences

- Good, because a script or an agent gets the same output from a terminal, a pipe, a job runner and a test.
- Good, because the existing default and the two existing settings stay, so nobody has to change a setting.
- Bad, because an agent that sets nothing gets the human view. It holds all the data, but it is longer and is not meant for parsing. The help has to tell the agent, and the agent skill in the plan will.
- Bad, because every command is built, documented and tested in three formats, for good.
- Bad, because JSON errors move from stderr to stdout, and JSON lists become short. Scripts that rely on either break once.
- Bad, because the human view gets longer: more columns, whole titles, next steps. `--quiet` removes the count line, as today, and the next steps.
- Neutral, because `plain` remains as a fourth value that has less than the others. The help says so.

### Confirmation

A test walks the command tree and runs every command in the three formats, with a result, an empty result, several pages and an error. It reads the TOON back and compares it with the JSON. It looks for every JSON field in the human view, label and value together, and for anything in the human view that the JSON lacks. A command without a case fails it. This is the exit evidence of [increment 3](../plan.md#increment-3-agent-contract). Until that increment is built, this record describes a decision, not the program.

## Pros and cons of the options

### An explicit choice only

- Good, because it can be explained in one sentence and tested without a terminal.
- Bad, because an agent has to know that it must choose.

### A choice by terminal

- Good, because an agent that sets nothing would usually get its own format.
- Bad, because `hevycli workout list | less` or `> file` would give a person TOON, and break every script that reads the table today.
- Bad, because some agents run commands in a pseudo-terminal. They would get the human view, and a different result from the same command elsewhere.
- Bad, because the difference shows only where nobody is looking: a command tried by hand behaves differently in the job.

### One result written in three ways

- Good, because a new field appears in every format, or a test fails.
- Bad, because every existing command has to be changed.

### Each command builds its own output

- Good, because nothing has to be rebuilt.
- Bad, because this is how the table came to lack rest times, distances and separate notes.

## More information

How TOON is read and written is in [ADR-0004](0004-read-and-write-toon-with-toon-go.md). [ADR-0001](0001-hevycli-is-not-interactive.md) still holds: output for people is not a screen or a prompt.

Revisit when AXI changes its output format, or when `plain` has no known users left.
