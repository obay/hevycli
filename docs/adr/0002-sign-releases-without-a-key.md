---
adr-id: ADR-0002
status: accepted
date: "2026-12-30"
decision-makers:
  - "The project manager, in a line of work that the maintainer (@obay) approved"
consulted: []
informed: []
service-id: "github.com/obay/hevycli"
work-record: HEV-653
supersedes: null
superseded-by: null
---

# Sign releases without a key

## Context and problem statement

Up to v0.4.2 a release has checksums, but nothing shows who made them. Somebody who can replace an archive can replace `checksums.txt` too.

What signs a release, so that a user can tell that it comes from this repository?

## Decision drivers

- One person maintains hevycli. A key that has to be kept, renewed and withdrawn is work, and a loss nobody else can repair.
- A user must be able to check a release with public tools, and without asking the maintainer for anything.
- A stolen secret must not be enough to sign.

## Considered options

- **Keyless: the identity of the release workflow, through Sigstore**
- **A Cosign key pair in the repository's secrets**
- **A GPG key in the repository's secrets**

## Decision outcome

Chosen option: **keyless**, because there is no key to keep or to lose. GitHub gives each run of the workflow a short-lived identity, Sigstore issues a certificate for it that lasts some minutes, and Cosign signs with it. The user checks that the certificate names this repository's `release.yaml` and the tag.

The provenance attestation uses the same identity.

### Consequences

- Good, because no secret exists that could leak or expire.
- Good, because a signature names the workflow and the tag, not only a person.
- Bad, because `.github/workflows/release.yaml` in `obay/hevycli` becomes part of what users check. Renaming the file or moving the repository breaks their commands.
- Bad, because a release needs Sigstore to answer. When it is down, nothing can be released.
- Bad, because whoever can push a tag can sign. The signature proves which workflow built a file, not that the code is good.
- Neutral, because each signature is in Sigstore's public log for good: the repository, the workflow, the tag and the commit, all of them public already.

### Confirmation

`make test` fails when the release does not sign with the workflow's identity, or when the README names another one. After each release, [the runbook](../runbook.md#release-verification) verifies the published files. v0.5.0 was the first, and passed: [its release run](https://github.com/obay/hevycli/actions/runs/52897749576) signed the checksums and attested the provenance with the workflow's identity.

## Pros and cons of the options

### Keyless

- Good, because the public log shows every signature made in the name of this workflow.
- Bad, because the user needs Cosign or the GitHub CLI.

### A Cosign key pair

- Good, because it can work without Sigstore's services.
- Bad, because the private key and its password have to be kept, and whoever reads them can sign anything, anywhere.
- Bad, because a user has to get the public key from somewhere they trust.

### A GPG key

- Good, because `gpg` is installed on many Linux systems.
- Bad, for the same reasons as a Cosign key pair, and the key usually names a person and an email address.

## More information

The maintainer approved the line of work on 2026-12-30. The project manager chose the keyless method inside it.

The design is in [TDD-0001](../tdd/TDD-0001-signed-releases.md). Revisit when the repository moves, or when Sigstore no longer offers its public service.
