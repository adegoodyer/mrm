# Architecture decision records

This folder records the design decisions behind mrm (mass repo manager), a Go tool that shows every git repository on a machine and updates them safely in parallel. Each file says what was decided, what led to it, what else was considered and what follows. It is for anyone changing mrm who wants to know why it works the way it does before changing it.

The ADRs were written on 2026-12-23 from the [specification](../01-specification.md) and the git history, so each one carries a `Recorded:` line. Where a reason was never written down the ADR says "not recorded" and does not guess. The specification's [decisions table](../01-specification.md#decisions) lists the current decisions and links to these files. Accepted ADRs are not rewritten: a changed decision gets a new ADR and the old one is marked superseded.

| ADR | Status | Summary |
| --- | ------ | ------- |
| [0001](0001-own-repo.md) | accepted (2026-10-14) | mrm lives in a repo of its own |
| [0002](0002-discover-repos.md) | accepted (2026-10-14) | repos are discovered under roots and config holds exceptions only |
| [0003](0003-fast-forward-only-sync.md) | accepted (2026-10-14) | sync fetches and fast-forwards clean repos and does nothing else |
| [0004](0004-shell-out-to-git.md) | accepted (2026-10-14) | git is run as a subprocess, with prompts disabled and a timeout |
| [0005](0005-yaml-config-no-viper.md) | accepted (2026-10-14) | YAML decoded strictly with yaml.v3, no viper, never written back |
| [0006](0006-fleet-view-tui.md) | accepted (2026-10-14) | the TUI is a fleet view that hands single repos to lazygit |
| [0007](0007-web-ui-local-only-with-token.md) | accepted (2026-10-14) | the web UI is local only and needs a per-run token |
| [0008](0008-tview-on-tcell.md) | accepted (2026-10-15) | tview on tcell for the TUI, never Bubble Tea |
| [0009](0009-web-ui-go-templates-plain-js.md) | accepted (2026-10-15) | Go templates, plain JavaScript and SSE, no htmx |
| [0010](0010-unpushed-means-only-here.md) | accepted (2026-10-15) | unpushed counts only work that exists nowhere else |
| [0011](0011-refresh-origin-head-daily.md) | accepted (2026-10-15) | the default branch is re-checked at most once a day |
| [0012](0012-vcs-host-apis-own-clients.md) | accepted (2026-10-19) | PR and CI counts come from mrm's own VCS host API clients |
| [0013](0013-ff-dirty-opt-in.md) | accepted (2026-10-22) | fast-forwarding a dirty repo is opt-in per workspace |
| [0014](0014-vcs-host-naming.md) | accepted (2026-10-22) | "VCS host" replaces "forge" in the UI, docs and config |
| [0015](0015-give-up-on-hung-fetches-sooner.md) | accepted (2026-10-23) | a stalled fetch is abandoned after 30 seconds |
| [0016](0016-history-records-every-change.md) | accepted (2026-10-24) | the run history records everything mrm changes |
| [0017](0017-weekly-automatic-releases.md) | accepted (2026-10-24) | CI on every PR and a weekly automatic release |
| [0018](0018-renovate-automerge-everything.md) | superseded by [0019](0019-renovate-majors-by-hand.md) (2026-11-13) | Renovate automerges every update once CI passes |
| [0019](0019-renovate-majors-by-hand.md) | accepted (2026-11-13) | major dependency updates are merged by hand |
| [0020](0020-web-flag-replaces-web-command.md) | accepted (2026-12-12) | `mrm --web` opens the web UI and `mrm web` is removed |
| [0021](0021-release-checks-without-write-access.md) | accepted (2026-12-12) | release checks run in a job with no write access |
