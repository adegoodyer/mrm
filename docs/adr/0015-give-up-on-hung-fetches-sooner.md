# 0015 - Give up on a stalled fetch after 30 seconds

- Status: accepted (2026-10-23)
- Recorded: 2026-12-23, from git history and the spec

## Context
The default timeout per git command was 2 minutes. A real sync of 138 repos spent 2 minutes on a single hung fetch from one VCS host, which held up the whole run.

## Decision
The default timeout per git command is 30 s. ssh gets `ConnectTimeout=10` and `ServerAliveInterval=5` with 3 tries, so an unreachable or stalled host fails in 10-15 s. HTTPS gets the same through `GIT_HTTP_LOW_SPEED_LIMIT` and `GIT_HTTP_LOW_SPEED_TIME`. Syncs also remember failed fetches and start the slowest repos first, so a slow host overlaps the quick ones and does not finish alone at the end.

## Considered
Not recorded.

## Consequences
- Offline, `mrm sync` lists each failure reason once with a count instead of repeating it for every repo.
- A genuinely slow but working fetch can now fail, which is why the failure is remembered (`fetch_error` in `status --json`) and shown until a fetch works.
