---
id: DRAFT-17
title: 'CI: verify when Markdown that a program embeds changes'
status: Draft
assignee: []
created_date: '2026-12-20T03:53:40Z'
labels:
  - tooling
dependencies: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
CI's paths-ignore skips every Markdown file, including internal/local/dist/README.md, which //go:embed dist in internal/local needs; deleting it breaks the build with no CI run. The pre-push hook already counts Markdown under internal/ and cmd/ as code (RD-12). paths-ignore cannot make exceptions, so the workflow would need paths with ! patterns, and the test that keeps docsPaths equal to the workflow would change with it.
<!-- SECTION:DESCRIPTION:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 Every acceptance criterion has an automated test, or the notes say why it cannot have one and record the manual check.
- [ ] #2 go run ./internal/dev verify passes: modules, format, lint for every OS, builds for every target, tests with coverage, race detector, dead code and vulnerabilities.
- [ ] #3 Every doc the change affects is updated in the same task: README, CLAUDE.md, .claude/rules, docs/DESIGN.md, decision records, command help and messages. The notes name what was updated, or say that nothing was affected.
- [ ] #4 Everything redit prints is plain text a screen reader reads cleanly: a status word first, no tables, box drawing, emoji or redrawn lines, and the exact wording is pinned by tests.
- [ ] #5 No file is written unless the user applied and the content differs. A cancelled or failed session leaves the file untouched and keeps the user's edited copy.
- [ ] #6 Findings from the code reviewer are resolved.
- [ ] #7 CHANGELOG.md is updated if the change is visible to users.
<!-- DOD:END -->
