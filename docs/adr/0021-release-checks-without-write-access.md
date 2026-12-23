# 0021 - Release checks run in a job that cannot write to the repository

- Status: accepted (2026-12-12)
- Recorded: 2026-12-23, from git history and README-dev

## Context
The release workflow ([0017](0017-weekly-automatic-releases.md)) runs `task check`, whose tests run code from mrm's dependencies. Because Renovate automerges updates ([0019](0019-renovate-majors-by-hand.md)), that code arrives without a person reading it. README-dev gives this as the reason for the separate job: the tests run the dependencies' code.

## Decision
`task check` runs first in a job that has no write access. The release job then builds the commit that passed and stops without pushing if master has moved since. On 2026-12-14 a vulnerability scan (`task vuln`, `govulncheck`) was added to every pull request and weekly on Fridays. It fails only on vulnerabilities that mrm's code can reach. A failed scan stops Renovate merging but does not stop a release.

## Considered
Not recorded.

## Consequences
- If the fixes for two vulnerabilities come in separate pull requests each fails on the other's, so they are merged by hand.
- Indirect modules are updated by hand with `go get <module>@<fixed version> && go mod tidy` and a Security line in the CHANGELOG.
