# Security policy

## Reporting a vulnerability

**Do not open a public issue, discussion or pull request.** Report it privately through GitHub:

**[Report a vulnerability](https://github.com/obay/hevycli/security/advisories/new)**

Only the maintainer and the people added to the report can read it. You need a GitHub account. There is no other private channel.

Please include the version (`hevycli version`), your operating system, what happens and how to repeat it. **Leave out your Hevy API key and your workout data.** If your key may have leaked, replace it first in [Hevy's developer settings](https://hevy.com/settings?developer).

## What happens next

1. The maintainer reads the report and says in it whether it is accepted.
2. An accepted problem is fixed, and the fix is published in a new version.
3. The new version's section in [CHANGELOG.md](CHANGELOG.md) names it under "Security", without details that would help an attacker against older versions.
4. The report is closed, and a GitHub advisory can be published from it.

**No response time is promised**, because the maintainer has not set one. See [Open items](#open-items).

## Supported versions

Fixes are published only as a new version. No older version has received one so far, so update to the [latest release](https://github.com/obay/hevycli/releases/latest). How long a version is supported has not been decided.

## Data and secrets

- **Your API key gives full access to your Hevy data.** hevycli sends it only to the configured API address, and stops when that address redirects to another host.
- **The key is stored as plain text** in `~/.hevycli/config.yaml`, readable only by your user. To keep it out of files, use `HEVYCLI_API_KEY`.
- **Nobody's key or training data belongs in this repository**, its tests, issues or pull requests. GitHub refuses a push that contains a known kind of key, and CI scans every commit.

## Dependencies

CI checks on every pull request whether hevycli calls code with a known vulnerability. There is no fixed schedule for updates. GitHub's own dependency alerts are off; turning them on is part of exception E4 in the [repository policy](docs/policy/repository-policy.md#exceptions).

## Escalation

The maintainer, [@obay](https://github.com/obay), is the only security contact. There is no security team behind the project.

## Open items

The maintainer owns both. They are exception E5 in the [repository policy](docs/policy/repository-policy.md#exceptions).

- How soon a report is acknowledged.
- Which versions are supported, and until when.

This file is reviewed at least once a year, and whenever one of the facts above changes. Last reviewed: 2026-12-28.
