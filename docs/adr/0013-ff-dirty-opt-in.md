# 0013 - Fast-forwarding a dirty repo is opt-in, per workspace

- Status: accepted (2026-10-22)
- Recorded: 2026-12-23, from git history, the spec and the roadmap (5.7)

## Context
[0003](0003-fast-forward-only-sync.md) skips any repo whose tree is dirty. The commit adding the option says a repo can be dirty only in files the update does not touch. Reason for the particular design beyond that was not recorded.

## Decision
A workspace can set `ff_dirty: true` (default `false`). When the default branch is dirty and strictly behind, mrm compares `git diff --name-only HEAD` with `git diff --name-only HEAD @{u}`. With no file in common it fast-forwards and the edits stay. Otherwise it skips and names the files. Dry runs report the same. Git's own check still backs it, so a refusal is a skip and not a failure.

## Considered
Not recorded.

## Consequences
- The safe behaviour stays the default and only people who ask get the more helpful one.
- The skip message names the overlapping files, so the reason is visible.
