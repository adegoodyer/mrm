# Security policy

## Supported versions
- Only the latest release gets security fixes
- Upgrade with `go install github.com/adegoodyer/mrm@latest` or the [latest release](https://github.com/adegoodyer/mrm/releases/latest)

## Reporting a vulnerability
- Report privately through [GitHub security advisories](https://github.com/adegoodyer/mrm/security/advisories/new)
- Don't open a public issue for a vulnerability
- Include the mrm version (`mrm --version`), your git version, your OS and steps to reproduce
- Expect a reply within 7 days

## In scope
- The [web UI](docs/user-guide.md#the-web-ui): a website, another machine or another user of yours reaching it without the token
- API and notification tokens in logs, output or the web UI, or sent to a host they aren't for
- A repo, branch or remote whose name or content makes mrm run a command, or pass git an option
- A sync that changes or loses uncommitted work, or rewrites history

The risks mrm is designed around, and what it does about each: [specification](docs/01-specification.md#security).

## Out of scope
- What your own config runs: hooks, `token_cmd` and `browser_cmd` are commands you choose, so the config is trusted. `mrm doctor` warns when other users can write to it
- Vulnerabilities in git, or in GitHub, GitLab, Bitbucket and Gitea - report those to them
