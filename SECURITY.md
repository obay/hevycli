# Security policy

## Reporting a vulnerability

**Do not open a public issue, discussion or pull request.** Report it privately through GitHub:

**[Report a vulnerability](https://github.com/obay/hevycli/security/advisories/new)**

Only the maintainer and the people added to the report can read it. You need a GitHub account. There is no other private channel.

Please include the version (`hevycli version`), your operating system, what happens and how to repeat it. **Leave out your Hevy API key and your workout data.** If your key may have leaked, replace it first in [Hevy's developer settings](https://hevy.com/settings?developer).

## What happens next

1. **You get a first answer within 7 days**, in the report on GitHub.
2. The maintainer says in the report whether it is accepted.
3. An accepted problem is fixed, and the fix is published in a new version.
4. The new version's section in [CHANGELOG.md](CHANGELOG.md) names it under "Security", without details that would help an attacker against older versions.
5. The report is closed, and a GitHub advisory can be published from it.

The 7 days are for the first answer. No date is promised for a fix.

## Supported versions

**Only the [latest release](https://github.com/obay/hevycli/releases/latest) is supported.** Support for a version ends when the next one is released. Security fixes are published only as a new version, never for an older one, so update to get them.

## Data and secrets

- **Your API key gives full access to your Hevy data.** hevycli sends it only to the configured API address, and stops when that address redirects to another host.
- **The key is stored as plain text** in `~/.hevycli/config.yaml`, readable only by your user. To keep it out of files, use `HEVYCLI_API_KEY`.
- **Nobody's key or training data belongs in this repository**, its tests, issues or pull requests. GitHub refuses a push that contains a known kind of key, and CI scans every commit.

## Dependencies

CI checks on every pull request whether the change makes hevycli call code with a known vulnerability, and on `main` whether hevycli calls any. GitHub's dependency alerts tell the maintainer about vulnerable dependencies, also those that hevycli does not call. There is no fixed schedule for updates.

## Escalation

The maintainer, [@obay](https://github.com/obay), is the only security contact. There is no security team behind the project.

## Open items

The maintainer owns this one. It is exception E5 in the [repository policy](docs/policy/repository-policy.md#exceptions).

- When a reporter may publish the details of a vulnerability, and whether every fixed one gets a GitHub advisory.

This file is reviewed at least once a year, and whenever one of the facts above changes. Last reviewed: 2026-12-30.
