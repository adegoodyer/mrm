# 0003 - Sync fetches and fast-forwards clean repos, nothing more

- Status: accepted (2026-10-14)
- Recorded: 2026-12-23, from the spec's decisions table and git history

## Context
Scripts that keep repos current usually check out a branch and run `git pull` whatever state the repo is in, which can lose or tangle work in progress. mrm runs unattended (from a timer, for example) over dozens of repos, so a sync must never change work someone has not finished.

## Decision
- `mrm sync` always fetches. It only moves a branch by a fast-forward (`git merge --ff-only`) and only when the working tree is clean and the branch is strictly behind its upstream.
- By default mrm never switches branch, stashes, resets, rebases or merges and it never deletes a branch or creates a merge commit during a sync.
- When a repo is on a branch other than the default one, the default branch is updated in place from the fetched remote ref with `git fetch . origin/<default>:<default>`. Git itself refuses a non-fast-forward, so the feature branch stays untouched and the default branch is already current for the next `git switch`.

## Considered
- Checkout plus pull - rejected because it changes branches and can merge into work in progress.
- Switching to the default branch and back to update it - rejected because it touches the working tree of a repo someone is using and the in-place update gives the same result without that.

## Consequences
- A skipped repo is left exactly as it was and the result names the reason (`dirty`, `diverged`, `default diverged`, `conflict`). Tests prove that a dirty tree is byte-identical after a sync.
- Opt-in policies exist for people who want more: `ff_current`, `switch_merged` and `ff_dirty` (see [0013](0013-ff-dirty-opt-in.md)).
- The in-place update is a local operation, so it costs no second network trip.
