---
paths:
  - 'docs/**'
  - 'README.md'
  - 'CHANGELOG.md'
  - 'CLAUDE.md'
  - '.claude/**'
---

# Documentation

The owner reads everything with a screen reader. Follow the writing style in CLAUDE.md, and:

- No tables, ASCII diagrams, emoji or decorative separators. Use sentences, or a flat list when items are truly parallel.
- One level of headings below the title. Lists are never nested more than one level.
- Quote commands, messages and file contents exactly.
- A doc describes how things are now. When the code changes, the doc changes in the same commit (CLAUDE.md, "Docs never go stale").

## Research (`docs/research/`)

- Start with the date, the machine and the versions observed or researched.
- Put the answer first, then the evidence. Give a source link for every claim from outside the project; mark what was reported but not tested here as unverified.
- Record what was not tested in a section of its own.

## Decisions (`docs/decisions/`)

- MADR format, numbered in order: front matter with status and date, then Context and Problem Statement, Considered Options, Decision Outcome and Consequences.
- When a decision changes, add a dated "Update" section that explains what changed and why, or write a new record that supersedes it. Never rewrite an accepted record silently.

## Changelog

- Keep a Changelog 1.1.0, under Unreleased. One sentence per change, written for someone who uses redit, not for a developer.
