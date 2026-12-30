# Attestations

At least every quarter, the owner of the documents says that they are still true. Checks can find a broken link or a missing file, but not a procedure that nobody can follow any more. The owner is the maintainer, [@obay](https://github.com/obay).

## What is attested

| Document                                                     | Question                                                                 |
| ------------------------------------------------------------ | ------------------------------------------------------------------------ |
| [README.md](../../README.md), [CODEOWNERS](../../CODEOWNERS) | Are the owners, the support links and the state right?                   |
| [Architecture](../architecture.md)                           | Does it describe the program and the release as they are?                |
| [Runbook](../runbook.md)                                     | Would the commands work today, and does somebody still have the access?  |
| [Onboarding](../onboarding.md)                               | Do the tools, versions and expected outputs still match a clean machine? |

## How to attest

1. Read the documents and correct what is wrong, through a pull request.
2. Add a line at the top of the table under [Record](#record), in the same pull request or a new one: the date, who attests, the commit that was read, and what was found. If there is no table yet, replace the sentence there with one that has the columns `Date`, `By`, `Commit` and `Result`.
3. Close the reminder issue when the line is on `main`.

**Only the owner adds a line.** A session may prepare the corrections, but no workflow or session writes a date on the owner's behalf.

## The reminder

The [Attestation workflow](../../.github/workflows/attestation.yaml) reads the record every Monday. From two weeks before the newest date is three months old, or while the record is empty, it opens an issue and assigns it to the owner. It does not open a second one while the first is open. A date that it cannot read, or one in the future, makes the workflow fail.

GitHub turns off scheduled workflows in a public repository after 60 days without activity. This command shows whether it is `active`, and `gh workflow enable attestation.yaml` turns it on again:

```bash
gh workflow list --repo obay/hevycli --all
```

To run it without waiting for Monday:

```bash
gh workflow run attestation.yaml --repo obay/hevycli
```

## Record

The owner has not attested the documents yet.
