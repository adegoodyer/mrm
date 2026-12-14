# Contributing to mrm

Bug reports, feature requests and pull requests are welcome.

## Before you start
- Search [existing issues](https://github.com/adegoodyer/mrm/issues) first
- For a new command or a change in behaviour, open an issue to agree the design before writing code
- Security problems: follow [SECURITY.md](SECURITY.md), not a public issue

## Guidelines
- Read the [rules](README-dev.md#rules) first. The main one: a sync never changes work in progress
- New sync behaviour needs a test that proves a dirty repo is left alone
- The CLI, the interactive view and the web UI show the same text for a repo
- A new command: [what it needs](README-dev.md#adding-a-command)

## Pull requests
- One change per pull request, on a branch named `<type>/<description>`: `feat`, `fix`, `docs` or `ci`
- Commit subjects: one line, starting with the area (e.g. `web: softer light and dark themes`)
- A user-visible change gets a line under `[Unreleased]` in [CHANGELOG.md](CHANGELOG.md), in the same commit
- Before pushing:

  ```bash
  task check && task vuln
  ```

## Licence
Contributions are accepted under the [MIT licence](LICENSE).
