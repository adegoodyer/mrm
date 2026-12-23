# 0005 - Config is decoded strictly with yaml.v3 and mrm never writes it back

- Status: accepted (2026-10-14)
- Recorded: 2026-12-23, from the spec's decisions table and git history

## Context
mrm's configuration file (`$XDG_CONFIG_HOME/mrm/config.yaml`) is keyed by repo names, paths and globs, for example `~/work/platform/*`. The common Go choice for configuration is viper, a library that merges files, environment variables and flags.

## Decision
The file is YAML, decoded by `yaml.v3` into typed structs. Decoding is strict, so an unknown key is an error. mrm never rewrites the file. YAML was chosen because it is the common configuration language of developer tooling (Taskfile, Helm and Kubernetes manifests all use it).

## Considered
- viper - rejected because it lowercases keys and splits them on `.`, which breaks repo keys that are paths and globs. Writing the file back would also drop the user's comments.
- TOML for the format - rejected because YAML is the more familiar language among the tools this one sits beside.

## Consequences
- Typos in the file fail loudly instead of being ignored.
- `config init` and `config edit` are the only commands that write the config and each write is recorded in the history (see [0016](0016-history-records-every-change.md)).
- Secrets never appear in the file: only `*_cmd` (for example `pass show ...`) or `*_env` fields exist, because config files get copied and committed.
