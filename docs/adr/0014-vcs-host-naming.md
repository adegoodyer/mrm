# 0014 - Say "VCS host" in the UI, docs and config instead of "forge"

- Status: accepted (2026-10-22)
- Recorded: 2026-12-23, from git history, the spec and the roadmap (5.13 and 5.15)

## Context
The first versions called the site a remote points at a "forge", in the UI, the docs and the config keys (`forges:`, `forge_tokens:`, `forge_cache:` and the `forge:` filter). Reason not recorded beyond the commit messages, which only say the word was replaced.

## Decision
On 2026-10-22 the user-facing word became "git host" and on 2026-10-23 it became "VCS host" (version control system host). The config keys are now `hosts:`, `host_tokens:`, `host_cache:` and the `host:` filter, which also takes a hostname. The old `forge` names are still read and `mrm doctor` asks for the new ones. `status --no-prs` replaces `--no-forge`, which stays as a hidden alias. Screens name the site itself where they can (for example "Open on GitHub").

## Considered
Not recorded.

## Consequences
- The code keeps `forge` in package names (`internal/forge`, `internal/forgeapi`) and in the `--json` field, so scripts that read the JSON were not broken.
- The old config keys keep working, so nobody had to edit a file after upgrading to 0.3.0.
