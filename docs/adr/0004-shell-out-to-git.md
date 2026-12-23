# 0004 - Run git as a subprocess instead of using a Go git library

- Status: accepted (2026-10-14)
- Recorded: 2026-12-23, from the spec's decisions table and git history

## Context
mrm has to read the state of and fetch into, many repositories that people have already set up with their own ssh keys, credential helpers and git configuration. It also runs unattended, so nothing may stop and wait for a password prompt.

## Decision
The engine is the only part of mrm that runs git and it does so by shelling out to `git -C <repo>`. Every call sets `GIT_TERMINAL_PROMPT=0` and `ssh -o BatchMode=yes` so that no prompt can appear and has a timeout per repo. This reuses the ssh-agent, credential helpers and git config already on the machine.

## Considered
- go-git (a pure Go implementation of git) - rejected because it is slower and its authentication would be separate work from what the user already has.

## Consequences
- mrm needs a git installation of a suitable version and `mrm doctor` reports the git version.
- Status is read with `git status --porcelain=v2 --branch --show-stash` plus `for-each-ref`, so parsing git's output is part of the code.
- The timeouts were tightened later, see [0015](0015-give-up-on-hung-fetches-sooner.md).
