# 0018 - Renovate automerges every dependency update once CI passes

- Status: superseded by [0019](0019-renovate-majors-by-hand.md) (2026-11-13)
- Recorded: 2026-12-23, from git history and README-dev

## Context
Renovate is a bot that opens pull requests for dependency updates. It was set up on 2026-10-24 together with the weekly releases in [0017](0017-weekly-automatic-releases.md). Reason not recorded beyond the commit message.

## Decision
Renovate automerges every update once CI passes, after the upstream release is 3 days old (`minimumReleaseAge`, because a bad or hijacked release is usually pulled sooner). Go minor and patch updates arrive in one pull request.

## Considered
Not recorded.

## Consequences
- A major version update could merge without a person looking at it.
- The update to tcell v3 merged this way and had to be reverted on 2026-10-25 (see [0019](0019-renovate-majors-by-hand.md)).
