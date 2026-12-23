# 0002 - Repos are discovered, not declared

- Status: accepted (2026-10-14)
- Recorded: 2026-12-23, from the spec's decisions table and git history

## Context
Keeping many repositories current with a hand-rolled script usually means a hand-kept list. Such lists drift: repos get cloned and never added to the list and the branch noted for a repo stops being its default. mrm exists to remove that chore.

## Decision
mrm scans configured **roots** (folders) down to a `depth` of 3 for folders that contain `.git` and the configuration file only holds exceptions: a branch override, tags, an ignore pattern or `sync: false`. Discovery does not descend into a repo, so submodules and `.worktrees/` folders inside it are not listed separately. With no configuration file at all the current directory is the only root (depth 3), so the tool is useful on a first run and on a machine that has never been set up.

## Considered
- A declared list of repos - rejected because hand-kept lists drift in exactly the ways described above.
- Refusing to run without a configuration file - rejected because a first run on a new machine should show something useful.

## Consequences
- A newly cloned repo appears on the next scan (the TUI and web UI scan again on `r` and on page load, since 2026-10-23) and a deleted one drops off.
- The `drift` command reports config entries that match no repo and organisation repos that were never cloned. It only reports this and never clones anything.
- Folders under a root that are not repos are ignored silently.
