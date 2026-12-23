# 0017 - CI on every PR and a weekly automatic release

- Status: accepted (2026-10-24)
- Recorded: 2026-12-23, from git history, README-dev and the roadmap (F9)

## Context
Releases had been made by hand (roadmap F9). Reason for automating them beyond that was not recorded.

## Decision
- CI (`ci.yml`) runs `task check`, `go mod tidy -diff` and builds the four release archives on every pull request and push to master.
- The Release workflow (`release.yml`) runs on Mondays at 08:00 UTC and releases whatever master gathered since the last tag. `release.py` picks the version from the CHANGELOG headings: Added, Changed, Deprecated or Removed gives a minor version, anything else a patch.
- A major version is never picked automatically. The workflow can also be run by hand with a version, to release early or to do a dry run.
- Go, Task and GoReleaser are pinned in `mise.toml` so that local work and CI use the same versions. Releases are no longer drafts.

## Considered
Not recorded.

## Consequences
- Every user-visible change needs a line under `[Unreleased]` in the CHANGELOG in the same commit, because the release is built from it.
- `task release:next` shows what Monday would ship.
- Later the checks were moved into a job that cannot write to the repository, see [0021](0021-release-checks-without-write-access.md).
