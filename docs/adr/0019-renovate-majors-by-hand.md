# 0019 - Major dependency updates are merged by hand

- Status: accepted (2026-11-13)
- Supersedes: [0018 - Renovate automerges every dependency update once CI passes](0018-renovate-automerge-everything.md)
- Recorded: 2026-12-23, from git history and README-dev

## Context
[0018](0018-renovate-automerge-everything.md) let every update merge by itself. The first major update, tcell v3, merged and then could not build with tview, whose primitives take a tcell v2 screen, so the merge was reverted on 2026-10-25 and tcell was held on v2 until tview moves to v3.

## Decision
Renovate still automerges everything else once CI passes, but major updates are opened as pull requests and merged by hand. A single release is skipped with an `allowedVersions` rule and a module is held with `enabled: false`. Each rule in `renovate.json` carries a `description` saying why and since when and is removed once it no longer applies. The Dependency Dashboard issue is switched off (2026-10-26) so that pull requests are the only output. Indirect modules are not touched by Renovate and are updated by hand.

## Considered
Not recorded beyond keeping the previous behaviour for everything except majors.

## Consequences
- A major update waits for a person and closing its pull request means Renovate does not offer that major again.
- The tcell hold on v2 ties to [0008](0008-tview-on-tcell.md), because tview's primitives take a tcell v2 screen.
