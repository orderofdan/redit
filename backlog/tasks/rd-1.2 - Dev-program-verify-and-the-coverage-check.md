---
id: RD-1.2
title: 'Dev program: verify and the coverage check'
status: To Do
assignee: []
created_date: '2026-12-19T01:54:46Z'
updated_date: '2026-12-19T02:03:04Z'
labels:
  - tooling
milestone: m-0
dependencies: []
parent_task_id: RD-1
ordinal: 3000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Write internal/dev with verify (the steps in docs/research/go-toolchain.md, in order, stopping at the first failure with a plain message) and a coverage check that holds internal/core and internal/proto to 90 percent. Tools are built once into .tools/bin and rebuilt when their go.sum changes.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 go run ./internal/dev verify runs module hygiene, format, lint for windows, linux and darwin, builds for six targets, tests with coverage, the race detector, deadcode per OS and govulncheck, and its last line is the verdict.
- [ ] #2 verify --fast skips the race detector, deadcode and govulncheck.
- [ ] #3 A missing C compiler makes the race step fail with a message that says so, never a silent skip.
- [ ] #4 deadcode findings fail verify even though deadcode itself exits 0.
- [ ] #5 Every message the dev program prints is pinned by a test.
- [ ] #6 verify runs golangci-lint config verify and checks the go and toolchain lines and the three tool pins.
- [ ] #7 A test lints fixture packages and confirms that depguard rejects os in core and proto, forbidigo rejects printing outside output, and the helper-process pattern in a test file passes.
<!-- AC:END -->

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
