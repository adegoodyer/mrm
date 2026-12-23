# 0010 - Unpushed counts only work that exists only on this machine

- Status: accepted (2026-10-15)
- Recorded: 2026-12-23, from the spec's decisions table, git history and the Status section of the spec

## Context
mrm flags work at risk of being lost: unpushed commits, stashes and dirty trees. The first version counted a branch as unpushed when its upstream no longer existed. After the first `fetch --prune` that flagged 28 of 86 real repos as work at risk, all of them old `develop` branches that had been deleted on the VCS host after a merge.

## Decision
Unpushed counts commits on branches that were never pushed plus commits ahead of an upstream that still exists. A branch whose upstream is gone is **stale**, not unpushed, because its commits were pushed once. Stale branches are shown as a `stale-branches` flag and listed by `mrm prune`. A repo has one primary state chosen by precedence (error, conflict, diverged, dirty, unpushed, behind, clean) plus flags, because a list needs one glyph per row and the flags carry the detail.

## Considered
- Counting every branch without a live upstream as unpushed - the original behaviour, replaced because of the false alarms above.
- Many columns of booleans instead of one primary state - rejected in favour of the single glyph.

## Consequences
- A stale branch that gained commits after its last push cannot be told apart from a plain stale branch once it has been pruned.
- Untracked files alone are a flag and do not make a repo dirty.
