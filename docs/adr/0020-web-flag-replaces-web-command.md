# 0020 - `mrm --web` opens the web UI and the `mrm web` command is removed

- Status: accepted (2026-12-12)
- Recorded: 2026-12-23, from git history, the roadmap (F10) and the changelog

## Context
The interactive view was started with plain `mrm` while the web UI had its own subcommand, `mrm web`, with an optional `--open`. Two ways to start a user interface made the tool harder to describe. Reason not recorded beyond the commit message.

## Decision
`mrm` opens a UI: the interactive view on its own, the web UI with `--web`, which always opens the browser. `-f` and `-t` set the Overview's starting filter, `--port` needs `--web` and `--web` with `--json` is an error. A port already in use says the web UI may already be running. `mrm web` was kept for one release (0.5.0) with a deprecation message and removed the same day in the next change (F10).

## Considered
Not recorded.

## Consequences
- Scripts and shell history that used `mrm web` break from the release after 0.5.0.
- The same release made the CLI reject flags and subcommands that used to be silently ignored.
