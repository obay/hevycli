# Runbook

For releasing hevycli, checking a release and finding out why the program or a release fails, when the person who built it is not available.

hevycli is a program on its users' machines, not a service. There is nothing to start, stop or restart, no dashboard, no alert and no data to back up. What can be operated is the release.

## Service and environments

| What          | Identifier                                                                                  | Holds                                       |
| ------------- | ------------------------------------------------------------------------------------------- | ------------------------------------------- |
| Source and CI | [obay/hevycli](https://github.com/obay/hevycli)                                             | Code, workflows, rules                      |
| Releases      | [GitHub releases](https://github.com/obay/hevycli/releases)                                 | Archives, inventories, checksums, signature |
| Provenance    | [GitHub attestations](https://github.com/obay/hevycli/attestations)                         | Which commit and run built a file           |
| Homebrew      | [obay/homebrew-tap](https://github.com/obay/homebrew-tap), `Casks/hevycli.rb`               | Address and checksum                        |
| Scoop         | [obay/scoop-bucket](https://github.com/obay/scoop-bucket), `hevycli.json`                   | Address and checksum                        |
| Hevy API      | `https://api.hevyapp.com/v1`, described at [api.hevyapp.com](https://api.hevyapp.com/docs/) | Belongs to Hevy, not to us                  |

## Support

- **Questions and ideas:** [Discussions](https://github.com/obay/hevycli/discussions).
- **Confirmed bugs:** [Issues](https://github.com/obay/hevycli/issues).
- **Security problems:** only as [SECURITY.md](../SECURITY.md) says.
- **Owner and only escalation point:** the maintainer, [@obay](https://github.com/obay). There is no on-call and there are no support hours.
- **Problems of the Hevy API itself:** Hevy. This repository knows no support contact for its API.

## Access prerequisites

| To do this                   | You need                                                                                                                                                               |
| ---------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Diagnose                     | Nothing special                                                                                                                                                        |
| Release, or undo a release   | Write access to this repository, and to the tap and the bucket. Only the maintainer has it                                                                             |
| Repair the token for the tap | Admin access to the `obay-tap-publisher` GitHub App and to this repository's Actions secrets `TAP_APP_CLIENT_ID` and `TAP_APP_PRIVATE_KEY`. Only the maintainer has it |

## Release

The steps are in [CONTRIBUTING.md](../CONTRIBUTING.md#release).

## Release verification

- **Precondition:** the tag is pushed.
- **Action:** watch the workflow, then check what users get. Replace the version.

```bash
gh run list --repo obay/hevycli --workflow release.yaml --limit 1
gh release view v1.0.0 --repo obay/hevycli --json assets --jq '.assets[].name'
brew update && brew upgrade --cask hevycli
hevycli version
```

- **Expected result:** the run is `completed success` (2 to 3 minutes up to v0.4.2; the scan and the signature came later and add to it). The release has 16 files: 5 `.tar.gz`, 2 `.zip`, an `.sbom.json` for each of these 7, `checksums.txt` and `checksums.txt.sigstore.json`. `hevycli version` prints the new version.
- **Then verify it as a user would:** run both commands in [Verify a download](../README.md#verify-a-download). Expected: `Verified OK`, and exit code 0 from `gh attestation verify`.
- **If that fails:** go to [the release workflow failed](#the-release-workflow-failed).
- **Escalate to:** the maintainer.

## Diagnostics by symptom

Start with the error code and the exit code. `-o json` shows both the code and the details:

```bash
hevycli workout count -o json; echo "exit code $?"
```

### Every command says that the API key is missing or invalid

Exit code 3, `INVALID_API_KEY`.

- **Action:** run `hevycli config show`. It shows whether a key is set, without printing it in full.
- **Expected result:** the key you expect. `HEVYCLI_API_KEY` wins over the config file, so an old variable hides a new key.
- **If that fails:** create a new key in [Hevy's developer settings](https://hevy.com/settings?developer). It needs Hevy Pro.
- **Escalate to:** Hevy, for the subscription.

### Commands stop with exit code 4

`RATE_LIMITED`. Hevy allows 1,000 requests in 5 minutes for one IP address, and fewer for some writes; see [api-parity.md](api-parity.md).

- **Action:** wait 5 minutes and run it again. Look for another program on the same network that uses the API.
- **Expected result:** the command works.
- **Escalate to:** nobody. The limit is Hevy's.

### Commands stop with exit code 5

`NETWORK_ERROR`.

- **Action:** check that the API answers at all. This sends no key:

```bash
curl -sS -o /dev/null -w "%{http_code}\n" https://api.hevyapp.com/v1/workouts/count
```

- **Expected result:** a number from 400 to 499. The API answers and refuses the request, because it has no key. Then run the command again.
- **If it was a create or update:** read the error's `details` before you repeat it. It may have been saved, and a workout cannot be deleted through the API.
- **If `curl` fails too:** the network or Hevy is down.

### Commands stop with `REDIRECTED`

The API address redirects to another host, or to `http`, so hevycli kept the key back.

- **Action:** run `hevycli config show` and look at the address. Reset it with `hevycli config set base-url ""`, and check `HEVYCLI_API_BASE_URL`.
- **Expected result:** the address is `https://api.hevyapp.com/v1`, and commands work.
- **If the default address redirects:** do not work around it. Escalate to the maintainer.

### Commands stop with `DECODE_ERROR`

The answer was not what hevycli expects. Either Hevy changed its API, or something else answered, such as a proxy.

- **Action:** check the address as above. Then, with a key for an account you may read, run the [live read-only tests](../CONTRIBUTING.md#live-read-only-tests).
- **Expected result:** the suite names the command and the field that differ.
- **Escalate to:** the maintainer, with the names of the fields and never their values.

### macOS stops hevycli after a Homebrew installation

The binary has no Apple signature. The cask removes the quarantine flag, but an installation from v0.4.0 or older, or by hand, does not.

- **Action:** `xattr -d com.apple.quarantine "$(which hevycli)"`
- **Expected result:** `hevycli version` prints the version.
- **Escalate to:** the maintainer.

### The release workflow failed

- **Action:** read the failed step with `gh run view --repo obay/hevycli --log-failed <run-id>`.

| Failed step                              | Cause                                                                                                           | What to do                                                                                         |
| ---------------------------------------- | --------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------- |
| govulncheck                              | The Go in `.go-version` or a dependency has a known vulnerability that hevycli is exposed to. Nothing is public | Update it through a pull request, then release it as the next version                              |
| Take the release notes from CHANGELOG.md | No section for the tag, or an empty one. Nothing is public                                                      | Add the section through a pull request, then release it as the next version                        |
| Get a token for the tap and the bucket   | The GitHub App's key or its access is gone. Nothing is public                                                   | Repair the App or the two secrets, then run the workflow again                                     |
| Run GoReleaser, at `signing artifacts`   | Sigstore did not answer or refused the workflow's identity. Nothing is public                                   | Check [Sigstore's status](https://status.sigstore.dev/), then run the workflow again               |
| Run GoReleaser, later                    | Look at the log. The GitHub release may already be public                                                       | If the release exists but the tap or the bucket does not have it, escalate before you run it again |
| Attest the provenance                    | The release is public and signed, but has no provenance                                                         | Do not run the workflow again: it would build and publish a second time. Escalate                  |

- **Never** move or reuse the tag.
- **Escalate to:** the maintainer.

## Known failure modes

- **2026-12-24, fixed in v0.4.1:** macOS stopped hevycli after a Homebrew installation, because the unsigned binary carried the quarantine flag. The cask now removes it.
- **2026-12-25, fixed in the release workflow:** GitHub releases did not contain the section of `CHANGELOG.md`, only the list of commits. The workflow now puts it on top and stops without one.
- **v0.4.1 and older:** a redirect could send the API key to another host. Users have to update to v0.4.2 or later.

## Rollback

A published version is not withdrawn. The preferred way is always to fix the problem and release the next version: expect the time of a pull request plus the release workflow, which took 2 to 3 minutes up to v0.4.2 and takes longer since the scan and the signature.

When a fix takes longer, take the version back from Homebrew and Scoop.

- **Precondition:** write access to the tap and the bucket. No release is running, because a release pushes to both.
- **Action:** replace the version and run this in an empty directory. It undoes the commit that the release made in each of them.

```bash
for repo in homebrew-tap scoop-bucket; do
  git clone "https://github.com/obay/$repo.git"
  git -C "$repo" revert --no-edit "$(git -C "$repo" log -1 --format=%H --grep='hevycli version v1.0.0$')"
  git -C "$repo" show --stat HEAD
done
```

- **Check before the push:** each repository has one new commit, which changes only `Casks/hevycli.rb` or `hevycli.json`. The `version` in that file is the previous one. Then push:

```bash
git -C homebrew-tap push origin main
git -C scoop-bucket push origin main
```

- **Then** mark the GitHub release as a pre-release, so that it is no longer the latest:

```bash
gh release edit v1.0.0 --repo obay/hevycli --prerelease
```

- **Expected result:** a new installation gives the previous version, and the table says what the others get.
- **If the revert stops with a conflict:** a newer commit changed the same file. Run `git revert --abort` in that repository and fix the problem with a new version.
- **Escalate to:** the maintainer.

| Installed with      | After the rollback                                                                                                                            |
| ------------------- | --------------------------------------------------------------------------------------------------------------------------------------------- |
| Homebrew            | `brew update` and `brew upgrade --cask hevycli` go back to the previous version                                                               |
| Scoop               | `scoop update hevycli` keeps the bad version and calls it the latest. `scoop uninstall hevycli` and `scoop install hevycli` give the previous |
| `go install`        | `@latest` still gives the bad version, because Go does not look at Homebrew, Scoop or pre-releases. Name the previous version instead         |
| A downloaded binary | Nothing changes. The user has to download the previous version                                                                                |

**Exercised on 2026-12-30** with v0.4.2 and v0.4.1, on private copies of the tap and the bucket. Not exercised: the push to the real repositories and the change of a real release. What was run is in the [evidence](policy/evidence/2026-12-30-onboarding-and-rollback.md#rollback).

## Backup, restore and recovery

- **hevycli keeps no user data.** Training data is with Hevy.
- **The source** is on GitHub and in every clone. No other backup is known.
- **The key of the GitHub App** can be created again by the maintainer. Nothing depends on the old one.

## Communications

A problem that users have to act on goes into `CHANGELOG.md` and the notes of the release that fixes it. The maintainer does not discuss a security problem in public before its fix is released, and then publishes a GitHub security advisory for it. The reporter may publish it once the fix is released, or 90 days after the report at the latest, as [SECURITY.md](../SECURITY.md#publishing-the-details) says.

## Evidence to retain

The number of the workflow run, its log, and the version and checksum of the affected archive go into the issue or task. GitHub deletes workflow logs after a while, so copy what matters.
