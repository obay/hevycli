---
id: TDD-0001
title: "Signed releases"
status: delivered
date: "2026-12-30"
owner: "The maintainer (@obay)"
service: "github.com/obay/hevycli"
satisfies: []
decisions: ["ADR-0002"]
reviewers: []
supersedes: null
superseded-by: null
---

# Signed releases

## Context and design objective

A user of a release should be able to check where it comes from and what is in it, and anybody should be able to build it again. This closed exception E3 of the [repository policy](../policy/repository-policy.md#exceptions), which is no longer listed there. No product requirement asks for it, so `satisfies` is empty.

## Scope and non-goals

In scope: a signature, a dependency inventory (SBOM), a provenance attestation, and recorded versions of everything that builds a release.

Not in scope:

- **Apple and Microsoft signatures.** They need paid accounts and a private key, and the baseline does not name them.
- **Older releases.** v0.4.2 and older stay as they are.
- **Checking the signature in Homebrew and Scoop.** They compare the checksum.

## Current and proposed architecture

Up to v0.4.2, one job built with the latest Go and published archives and checksums. Now:

```mermaid
flowchart LR
  T["Tag v*"] --> V["Scan with the Go in .go-version"]
  V --> B["GoReleaser: build archives"]
  B --> S["Syft: inventory per archive"]
  S --> C["checksums.txt"]
  C --> K["Cosign: sign the checksums"]
  K --> P["Publish release, tap, bucket"]
  P --> A["Attest the provenance"]
```

A failure before "Publish" leaves nothing public.

## Interfaces and contracts

- **Added to a release:** `checksums.txt.sigstore.json`, and `<archive>.sbom.json` for each archive. `checksums.txt` also lists the inventories.
- **Unchanged:** the names and contents of the archives, the tap and the bucket.
- **New promise:** the path of `release.yaml` is part of the identity that users check. See [ADR-0002](../adr/0002-sign-releases-without-a-key.md).

## Data design and migration

None.

## Security and privacy design

- **Only the publishing job can sign.** `id-token: write` and `attestations: write` belong to that job, which runs only for a tag. The scan runs in a job that can only read.
- **Whatever runs in that job could sign too.** So its actions are pinned to a commit, and GoReleaser, Syft and Cosign to a version.
- **A pinned Go gets old.** CI scans with the latest Go and would miss a vulnerability in the pinned one, so the release scans with the pinned one first.
- **Public for good:** each signature is in Sigstore's public log. It holds nothing that the repository does not show already.

## Reliability, observability, and operations

The [runbook](../runbook.md#the-release-workflow-failed) says what to do when each step fails. A failed attestation is the one case where the release is already public: GoReleaser builds and publishes in one step, and publishing separately needs its paid version.

## Technology support and transition

Adds Syft, Cosign and the GitHub action `attest` to the release, and nothing to the program. `make package` needs Syft too, but not Cosign.

## Deployment and transition

It took effect with v0.5.0, published on 2026-12-31. Undoing it is a revert of the change; users then get releases without signatures again.

## Validation strategy

| What                                                                   | Proven by                                                                                                                                                                                                               |
| ---------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Every archive has an inventory that names its libraries and Go version | `make package` and `make smoke`, in CI for each pull request                                                                                                                                                            |
| Packages are built with the Go in `.go-version`                        | `make smoke`                                                                                                                                                                                                            |
| The same commit gives the same binaries                                | Two builds in different directories on 2026-12-30: all 7 were identical, byte for byte                                                                                                                                  |
| GoReleaser calls Cosign correctly, and a changed file is refused       | A snapshot on 2026-12-30, signed with a temporary key and without the public log                                                                                                                                        |
| The commands in the README work, and refuse another identity           | Run on 2026-12-30 against a release of GoReleaser, which is signed the same way                                                                                                                                         |
| The workflow keeps its permissions, its order and its pinned versions  | `make test`                                                                                                                                                                                                             |
| The workflow gets its identity, signs and attests                      | [The release run of v0.5.0](https://github.com/obay/hevycli/actions/runs/52897749576). The [release verification](../runbook.md#release-verification) of its files passed, and Cosign and `gh` both refused another tag |

The archives themselves are not identical between two builds, because they record when `LICENSE` and `README.md` were checked out. Neither are the inventories, which have a creation time.

## Options considered

| Option                                | Pros                           | Cons                                                               | Verdict  |
| ------------------------------------- | ------------------------------ | ------------------------------------------------------------------ | -------- |
| Sign the checksums                    | One signature covers all files | The user checks in two steps                                       | Chosen   |
| Sign each archive                     | One step for the user          | One more file for each archive and inventory                       | Rejected |
| Attestation only                      | No extra file and no Cosign    | It comes after publishing, and needs a GitHub account to check     | Rejected |
| Go version as `toolchain` in `go.mod` | No extra file                  | Makes everyone with an older Go download it, also to build or test | Rejected |
| Go version in `.go-version`           | Affects packages only          | One more file, which has to be updated before a release            | Chosen   |

The choice of a signature without a key is in [ADR-0002](../adr/0002-sign-releases-without-a-key.md).

## Implementation plan

One increment. It is complete: the verification of v0.5.0, built by [this run](https://github.com/obay/hevycli/actions/runs/52897749576), passed, and exception E3 is removed.

## Risks, open questions, approval, and change history

- **Risk, did not happen:** the first release with this could have failed at a step that could not be tried before. v0.5.0 passed every step.
- **Open:** nothing.
- **Approval:** the maintainer approved the line of work on 2026-12-30. The project manager chose signing without a key inside it.
- **2026-12-30:** first version.
- **2026-12-31:** delivered with v0.5.0.
