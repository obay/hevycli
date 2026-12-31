# Evidence of 2026-12-30: onboarding, rollback and reminder

**An AI session of the maintainer did all of this, not a person who is new to the repository.** The machines were new virtual machines with none of the maintainer's setup, keys or tokens, and were deleted afterwards.

**Decision of the independent review, 2026-12-30: the onboarding control is not met.** It asks for a clean environment and for someone without existing maintainer state. The machines were clean. The session was not new: it had read the repository first, ran the commands from scripts, and skipped step 1 and the fork. This stays open as [exception E6](../repository-policy.md#exceptions).

The code was commit `de029f2` of `main`, unless a section names another one.

## Onboarding

### First pass, with the page as it was

A new Ubuntu 24.04.4 machine on amd64. It had Git, but no Go, Make, Node.js, C compiler or GoReleaser. The page had commands for macOS only, so the tools came from Ubuntu's own packages.

| Step               | Result                                                                                                          |
| ------------------ | --------------------------------------------------------------------------------------------------------------- |
| 2. Tools           | **Failed.** No commands for Linux. `apt` gave Go 1.22.2, older than the 1.24.0 in `go.mod`, and Node.js 18.19.1 |
| 3. Code            | Passed                                                                                                          |
| 5. `make build`    | Passed. Go downloaded the newer version it needs by itself                                                      |
| 5. `version`       | Passed: `hevycli 0.4.2-26-gde029f2`                                                                             |
| 5. `make test`     | Passed                                                                                                          |
| 5. `make lint`     | Passed: `0 issues.`                                                                                             |
| 5. `make scan`     | Passed: `no leaks found`, `No vulnerabilities found.`                                                           |
| 5. `make docs`     | **Failed**, exit code 2: `SyntaxError: Invalid regular expression flags`. The Markdown linter needs Node.js 22  |
| 6. Safe change     | Passed: `ok`, then the failure with `5.6`, then `ok`                                                            |
| 7. Common failures | Four of the five symptoms appeared as described. `leaks found` was not provoked                                 |
| 8. Clean up        | **Failed.** The practice change was still in the working tree, now on `main`                                    |

### Second pass, with the corrected page

Another new machine from the same image. A script took the commands out of the page and ran them in order. The tools of step 2 had been installed on it a few minutes before with the same commands.

| Step           | Result                                                                         |
| -------------- | ------------------------------------------------------------------------------ |
| 2. Tools       | Git 2.43.0, Go 1.27.5, Make 4.3, Node.js 24.24.0, GoReleaser 2.20.7            |
| 3, 5 and 6     | Every command ended as the page says                                           |
| 8. Clean up    | `git status --short` printed nothing                                           |
| `make package` | Passed                                                                         |
| `make smoke`   | Passed: `smoke: hevycli_0.4.2-SNAPSHOT-de029f2_linux_amd64.tar.gz is in order` |

### Third pass, 2026-12-30, after Syft was added

`make package` on `main` now needs Syft, so the Ubuntu commands install it too. On a third new machine from the same image, a script took every command out of the corrected page and ran them in order, installation included. The code was commit `5abf80c` of `main`.

| Step           | Result                                                                                                                     |
| -------------- | -------------------------------------------------------------------------------------------------------------------------- |
| 2. Tools       | Passed. `sudo snap install syft --classic` gave Syft 1.58.0, the version that CI uses. Alan Pope publishes it, not Anchore |
| 3, 5, 6 and 8  | Every command ended as the page says                                                                                       |
| `make package` | Passed, with an inventory for each of the 7 archives                                                                       |
| `make smoke`   | Passed: `smoke: hevycli_0.4.2-SNAPSHOT-5abf80c_linux_amd64.tar.gz is in order`                                             |

The same run on a fourth new machine, with commit `397a30c`, also passed every step. `make docs` checks the Mermaid diagrams since then, and ended with `mermaidcheck: 6 diagrams parse`.

### Not run

Step 1 and the fork in step 3, because the machine had no GitHub account, and the macOS commands in step 2.

## Rollback

Nothing was pushed to the tap or the bucket, and no release, tag or package was changed. The rehearsal used a private copy of each repository on the test machine, and the package manager was pointed at that copy. v0.4.2 played the bad version and v0.4.1 the previous one.

### Homebrew

Homebrew 7.0.24 on the first Ubuntu machine.

| Action                                                                 | Result                            |
| ---------------------------------------------------------------------- | --------------------------------- |
| `brew install --cask obay/tap/hevycli`                                 | `hevycli 0.4.2`                   |
| Revert "Brew cask update for hevycli version v0.4.2", push to the copy | One file changed, no conflict     |
| `brew update`, `brew upgrade --cask hevycli`                           | `0.4.2 -> 0.4.1`, `hevycli 0.4.1` |
| Uninstall, then install again                                          | `hevycli 0.4.1`                   |

The runbook said that users who already updated stay on the bad version. For Homebrew that was wrong.

### Scoop

A new Windows Server 2025 machine.

| Action                                                                                | Result                                                  |
| ------------------------------------------------------------------------------------- | ------------------------------------------------------- |
| `scoop bucket add obay https://github.com/obay/scoop-bucket`, `scoop install hevycli` | `hevycli 0.4.2`                                         |
| Revert "Scoop manifest update for hevycli version v0.4.2", push to the copy           | One file changed, no conflict                           |
| `scoop update`, `scoop update hevycli`                                                | `hevycli: 0.4.2 (latest version)`: the user stays on it |
| `scoop uninstall hevycli`, `scoop install hevycli`                                    | `hevycli 0.4.1`                                         |

### Go

`go install github.com/obay/hevycli@latest` still installed v0.4.2 after both reverts. The runbook did not say so.

### Not exercised

- The push to the real tap and bucket, and whether the maintainer's access to them works.
- `gh release edit --prerelease` on a real release. Only the option was looked up in the help of `gh`.
- The preferred way, a new version with a fix.

## Reminder to attest

The workflow ran on GitHub from a trial branch, which differed only in a trigger for pushes to that branch. The branch is deleted.

| Action                                                                                     | Result                                                                                                            |
| ------------------------------------------------------------------------------------------ | ----------------------------------------------------------------------------------------------------------------- |
| [Run 52860993908](https://github.com/obay/hevycli/actions/runs/52860993908), first attempt | It opened [issue 326](https://github.com/obay/hevycli/issues/326) and assigned it to the owner. Closed as a trial |
| The same run, second attempt, with the issue still open                                    | Success, and no second issue                                                                                      |

The review then found that the workflow stayed green when it could not read the record, because a pipe hid the failure. That is fixed after this trial: `TestAttestationWorkflowFailsWhenTheRecordCannotBeRead` runs the step as GitHub does, and failed before the fix.

Not exercised: the weekly schedule itself. GitHub runs a schedule only from `main`, so the first Monday after the merge has to show it.
