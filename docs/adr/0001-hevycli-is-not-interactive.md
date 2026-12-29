---
adr-id: ADR-0001
status: accepted
date: "2026-12-26"
decision-makers:
  - "The maintainer (@obay)"
consulted: []
informed: []
service-id: "github.com/obay/hevycli"
work-record: HEV-650
supersedes: null
superseded-by: null
---

# hevycli is not interactive

## Context and problem statement

hevycli started with two audiences, people at a terminal and AI agents. For people it had full-screen views, such as a workout session and a routine builder, and it asked for missing arguments. The [product requirements](../prd/PRD-0001-hevycli.md) named this as a goal.

Who is hevycli for, and does it keep these screens?

This record was written on 2026-12-28 from the maintainer's decisions of 2026-12-26 and 2026-12-28, which the [build plan](../plan.md#direction) quotes in part.

## Decision drivers

- hevycli is the gateway that an AI agent, for example one acting as a personal trainer, uses to fill in the Hevy app for its user.
- An agent cannot answer a prompt or use a screen. A command that waits for a person hangs.
- The screens caused much of the maintenance: 27 of the open tasks were about them when the build plan was written.

## Considered options

- **Remove every screen and prompt**
- **Keep them beside the commands**

The records that exist name no other option.

## Decision outcome

Chosen option: **remove every screen and prompt**, because hevycli is not an interactive tool. A missing argument is an error that says what is missing.

On 2026-12-28 the maintainer decided to do this at once instead of later in the plan.

### Consequences

- Good, because no command can wait for input that never comes.
- Good, because the code, the dependencies and the open tasks of the screens go away.
- Bad, because people lose the guided workout session, the routine builder and the setup dialogue. They use the Hevy app, JSON files and `config set` instead.
- Bad, because scripts and instructions that name the removed commands stop working.
- Neutral, because tables stay as an output format for people.

### Confirmation

A test runs every command in a terminal without arguments and fails if one does not end by itself. It is part of the exit evidence of [increment 2](../plan.md#increment-2-remove-the-screens).

## Pros and cons of the options

### Remove every screen and prompt

- Good, because every command behaves the same with and without a terminal.
- Bad, because it is a breaking change.

### Keep them beside the commands

- Good, because nothing changes for people who use them.
- Bad, because each command then has two behaviours to build and test, one of which its main user cannot use.

## More information

Revisit when the maintainer wants hevycli to serve people at a terminal again.
