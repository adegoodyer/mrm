# 0012 - PR and CI counts come from the VCS host APIs through mrm's own clients

- Status: accepted (2026-10-19)
- Recorded: 2026-12-23, from the spec's decisions table, the roadmap and git history

## Context
A **VCS host** is the site a remote points at: GitHub, GitLab, Bitbucket or Gitea/Codeberg. People want open pull request counts and the state of the latest CI run next to each repo. The roadmap raised the question (Q1) of sharing such API clients with another tool as a Go module.

## Decision
With a token for a host under `host_tokens` mrm asks that host's API, read-only, for each repo's open PR count and the latest CI run on the default branch. With no token no request is made, so hosts without one are never contacted. One token per host. The clients live in mrm (`internal/forgeapi`) and are not shared as a module, because mrm needs only counts, CI state and organisation listings.

## Considered
- A client module shared with another tool - rejected on 2026-10-19 (Q1 closed) as more than mrm needs.

## Consequences
- Answers are cached in `hosts.json` so the TUI and web UI paint at once.
- `drift` can list organisation repos that were never cloned.
- Bitbucket Server and Data Center are not covered (roadmap 5.16, only if needed).
