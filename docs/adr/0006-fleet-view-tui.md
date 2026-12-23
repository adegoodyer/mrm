# 0006 - The TUI is a fleet view that hands single repos to lazygit

- Status: accepted (2026-10-14)
- Recorded: 2026-12-23, from the spec's decisions table and git history

## Context
lazygit is an existing terminal tool that does single-repository git work (staging, committing, rebasing) well. mrm's own value is the view across all of a person's repositories at once.

## Decision
The TUI (terminal user interface) is a **fleet view**: one dense, grouped, live list with a command palette and filters. Pressing `enter` on a repo hands off to lazygit. Single-repo git work, rewriting history and resolving conflicts are out of scope for mrm.

## Considered
- lazygit-style fixed panels - rejected because lazygit already does one repo well and mrm is the view across all of them.

## Consequences
- The view needs one row per repo, so the list is a custom primitive (see [0008](0008-tview-on-tcell.md)).
- Bulk actions work on marked repos, while anything deeper happens in lazygit.
