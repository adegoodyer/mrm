# 0009 - The web UI is Go templates, plain JavaScript and SSE with no client library

- Status: accepted (2026-10-15)
- Recorded: 2026-12-23, from the spec's decisions table and git history

## Context
The web UI shows every repo live, so it needs server push. The first version of the spec planned htmx (a small library that swaps server-rendered HTML into the page). SSE (server-sent events) is a plain browser feature for a server to stream updates over HTTP.

## Decision
The web UI is built from Go templates, plain JavaScript and SSE, with hand-written CSS, all embedded in the binary with `go:embed`. htmx was dropped on 2026-10-15 while the UI was built, because four interactions do not need a library. With no third-party code on the page the content security policy can allow only `'self'`.

## Considered
- htmx - dropped as above.
- A single-page application in React or Svelte - rejected because it needs a Node toolchain and a client framework, while this design needs neither to get live updates.

## Consequences
- Building mrm needs no Node toolchain and the binary stays one file.
- This is what lets the strict policy in [0007](0007-web-ui-local-only-with-token.md) have no exceptions.
- Rows, the workspace bars and the panels update over SSE as each repo finishes, in every open tab.
