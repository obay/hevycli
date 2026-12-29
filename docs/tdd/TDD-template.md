---
id: TDD-NNNN
title: "{{FILL: what is being built}}"
status: draft
date: "{{FILL: YYYY-MM-DD}}"
owner: "{{FILL: accountable technical owner}}"
service: "{{FILL: affected service}}"
satisfies: ["PRD-NNNN-FR-01"]
decisions: ["ADR-NNNN"]
reviewers: []
supersedes: null
superseded-by: null
---

# {{FILL: what is being built}}

## Context and design objective

What is being solved, and against which approved requirements.

## Scope and non-goals

## Current and proposed architecture

Both states, drawn separately. Mermaid, with a narrative.

```mermaid
flowchart LR
  A["{{FILL: current}}"] --> B["{{FILL: proposed}}"]
```

## Interfaces and contracts

Every interface added, changed, or removed, and its compatibility story.

## Data design and migration

Schema changes, the migration path, and how it rolls back.

## Security and privacy design

Trust boundaries touched, authentication and authorisation, data classification, and what the change obliges.

## Reliability, observability, and operations

Failure modes, what it emits, what alerts on it, and what the runbook will need to say.

## Technology support and transition

Where this introduces, retains, upgrades, replaces, or retires a major technology: its support position and the transition plan.

## Deployment and transition

Sequence, feature flags, and how the change is made safe while partially deployed.

## Validation strategy

What proves it works, including test data and how it is obtained. Where behaviour must be preserved, say how that is demonstrated rather than assumed.

## Options considered

| Option   | Pros     | Cons     | Verdict  |
| -------- | -------- | -------- | -------- |
| {{FILL}} | {{FILL}} | {{FILL}} | {{FILL}} |

Material choices become decision records rather than staying buried here.

## Implementation plan

Increments, their order, and the exit criteria for each.

## Risks, open questions, approval, and change history

An open question that could invalidate the implementation blocks approval.
