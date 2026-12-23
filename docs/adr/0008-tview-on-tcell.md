# 0008 - tview on tcell for the TUI, never Bubble Tea

- Status: accepted (2026-10-15)
- Recorded: 2026-12-23, from the spec's decisions table, the roadmap and git history

## Context
The spec recorded the choice of terminal library as open question Q2. The spec says the choice was made over 2026-10-14 and 2026-10-15 and the roadmap closes Q2 on 2026-10-15, which is the date used here.

## Decision
The TUI uses **tview** (a widget library) on **tcell** (a terminal library). The repo list is a custom tview primitive, because tview's table cannot span group headers across columns and overlays use tview's input, list and pages.

## Considered
- Bubble Tea (another Go terminal framework) - never used. The only reason recorded is the maintainer's preference.

## Consequences
- tview's primitives take a tcell v2 screen, so tcell cannot move to v3 until tview does (see [0019](0019-renovate-majors-by-hand.md)).
- Keys live in one table that the handler, the help screen and the command palette all read.
