# 0001 - mrm lives in a repo of its own

- Status: accepted (2026-10-14)
- Recorded: 2026-12-23, from the spec's decisions table and git history

## Context
mrm (mass repo manager) finds every git repository on a machine and updates them safely in parallel. It started as the kind of job people usually solve with a hand-rolled script. It has a configuration file, an interactive terminal view (the TUI), a local web server and versioned releases.

## Decision
mrm has its own repository, `adegoodyer/mrm` on GitHub, because the configuration, the TUI, the web server and the releases make it a product and not a script.

## Considered
- A script in a dotfiles or scripts repository - rejected because a script does not fit a tool that has its own config format, two user interfaces and release archives.

## Consequences
- Releases, CI and the changelog belong to mrm alone, which is what [0017](0017-weekly-automatic-releases.md) builds on.
- The repository was made public on 2026-10-23 after its history was rebuilt from generic docs (roadmap follow-up F6), so everything in the repository has to stand on its own for outside readers.
