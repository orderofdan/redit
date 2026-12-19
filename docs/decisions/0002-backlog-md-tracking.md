---
status: accepted
date: 2026-12-18
---

# Track work with Backlog.md, decision records and a changelog, as in melospeak

## Context and Problem Statement

Work spans many Claude Code sessions. Tracking must survive sessions, read well with a screen reader and match the owner's other projects.

## Considered Options

- Backlog.md, as in melospeak, vmkit and open-chat
- Plain markdown with no tool
- GitHub Issues

## Decision Outcome

Chosen: Backlog.md 1.57.4, pinned in `tools/backlog` and installed there by `scripts/backlog` on first use, so nothing is installed globally. It is used only through its CLI with `--plain`. Decisions go in `docs/decisions/` (MADR), user-visible changes in `CHANGELOG.md` (Keep a Changelog 1.1.0), research in `docs/research/`.

### Consequences

- Good: the same workflow as the owner's other projects; everything is in git.
- Bad: Backlog.md needs Node and takes about 130 MB in `tools/backlog/node_modules`, which is git-ignored.
- Bad: 1.57.4 does not stop a task being marked Done with unchecked acceptance criteria, so the finish-task skill checks them.
