# 0011 - The default branch comes from origin/HEAD, re-checked at most once a day

- Status: accepted (2026-10-15)
- Recorded: 2026-12-23, from the spec's decisions table, the roadmap (F3) and git history

## Context
mrm needs each repo's default branch, which is also its fast-forward target. `origin/HEAD` (the local record of the remote's default) is set when a repo is cloned and goes stale when the VCS host's default changes. This was seen on real repos, for example `develop` locally and `master` on the host. Refreshing it with `git remote set-head --auto` costs a second network round trip per repo. Doing it on every fetch made a sync of 86 repos take 31.9 s against a target of 30 s.

## Decision
The default branch is read from `origin/HEAD` and overridable per repo in the config. A fetch re-checks it with `git remote set-head --auto` at most once a day and the age of the ref file decides (it is touched after each check). When no `origin/HEAD` exists mrm falls back to `main` then `master` on the remote and `mrm doctor` flags a repo without one. A repo whose branch is overridden in config is not re-checked.

## Considered
- Configuring the default branch for every repo - rejected because it brings back the hand-kept list that [0002](0002-discover-repos.md) removes.

## Consequences
- The same sync of 86 repos took 15.6 s afterwards (roadmap F3, done 2026-10-15).
- With git 2.48 or later `remote.origin.followRemoteHEAD` could replace the check, which is noted as a possible follow-up.
