# 0016 - The run history records everything mrm changes

- Status: accepted (2026-10-24)
- Recorded: 2026-12-23, from git history and the spec

## Context
`$XDG_STATE_HOME/mrm/runs.jsonl` (a file with one JSON object per line) first recorded only syncs and fetches. Reason not recorded beyond the commit message, which says it now records everything mrm changes.

## Decision
One line per change, whichever front end made it: each sync and fetch (dry runs included), repos moved to the trash with where each went, branches deleted by `prune`, `exec` runs (the command and ok or failed per repo), timers installed or removed by `schedule` and the config written by `config init` or `edit`. The web Activity page shows every kind with a detail line and lists the last 50 entries, up from 30.

## Considered
Not recorded.

## Consequences
- Anything that changes the machine has to be added to the history in the same change.
- The history is the one place to see what mrm did, including where each trashed folder went.
