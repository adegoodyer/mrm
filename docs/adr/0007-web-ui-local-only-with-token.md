# 0007 - The web UI listens on 127.0.0.1 only and every request needs a per-run token

- Status: accepted (2026-10-14)
- Recorded: 2026-12-23, from the spec's decisions table, git history and the Security section of the spec

## Context
The web UI can start a sync in every repo, so anything that can reach it can run git across a whole machine. Another local process or a web page open in the browser could try to do so.

## Decision
- The server binds to `127.0.0.1` only.
- A random token is generated per run and swapped for an HttpOnly, SameSite=Strict cookie on the first visit.
- The Host header must be `127.0.0.1` or `localhost` (a defence against DNS rebinding, where a hostile site points its own name at the local address).
- Every POST must carry the token in a header (protection against cross-site request forgery).
- The content security policy allows only `'self'`, with no inline script or style.
- The web UI offers only what the engine offers: no `exec`, no hooks and no `prune`.
- Since 2026-12-12 the browser is opened with a one-time `?login=` code instead of the access token, because a command line is visible to other processes on the machine.

## Considered
- Opening the server on the LAN - rejected because it can run git in every repo, so exposure beyond the machine is not worth the convenience.

## Consequences
- A hosted or multi-user web UI is out of scope.
- The printed URL still carries the token for people who want to open it by hand.
- The one-time code was added after a security scan of the code (changelog, 0.5.0).
