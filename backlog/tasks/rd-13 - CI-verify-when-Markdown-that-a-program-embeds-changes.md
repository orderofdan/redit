---
id: RD-13
title: 'CI: verify when Markdown that a program embeds changes'
status: Done
assignee:
  - '@claude'
created_date: '2026-12-20T03:53:40Z'
updated_date: '2026-12-20T04:22:31Z'
labels:
  - tooling
dependencies: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
CI's paths-ignore skips every Markdown file, including internal/local/dist/README.md, which //go:embed dist in internal/local needs; deleting it breaks the build with no CI run. The pre-push hook already counts Markdown under internal/ and cmd/ as code (RD-12). paths-ignore cannot make exceptions, so the workflow would need paths with ! patterns, and the test that keeps docsPaths equal to the workflow would change with it.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 CI runs verify when a push or pull request changes Markdown under internal/ or cmd/, and still skips one that changes only other Markdown, docs/ or backlog/; the pre-push hook and the Stop hook use the same ordered list, which a test keeps equal to the workflow
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Every acceptance criterion has an automated test, or the notes say why it cannot have one and record the manual check.
- [x] #2 go run ./internal/dev verify passes: modules, format, lint for every OS, builds for every target, tests with coverage, race detector, dead code and vulnerabilities.
- [x] #3 Every doc the change affects is updated in the same task: README, CLAUDE.md, .claude/rules, docs/DESIGN.md, decision records, command help and messages. The notes name what was updated, or say that nothing was affected.
- [x] #4 Everything redit prints is plain text a screen reader reads cleanly: a status word first, no tables, box drawing, emoji or redrawn lines, and the exact wording is pinned by tests.
- [x] #5 No file is written unless the user applied and the content differs. A cancelled or failed session leaves the file untouched and keeps the user's edited copy.
- [x] #6 Findings from the code reviewer are resolved.
- [ ] #7 CHANGELOG.md is updated if the change is visible to users.
<!-- DOD:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Replace docsPaths in internal/dev/stop.go with ciPaths, the workflow's ordered paths list with ! exclusions and later re-includes, and evaluate it as GitHub does: the last matching pattern decides.
2. The workflow uses paths: with that list for push and pull_request.
3. TestWorkflowSkipsDocsAndBacklog builds the lines from ciPaths; test isCode on the edge cases.
4. Docs: CLAUDE.md, docs/research/github-actions.md Update, decision 0007 Update.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
DRAFT-6 (let the pre-push hook skip verify for docs-only pushes) was archived: RD-12 did it. GitHub's workflow syntax page (read 2026-12-19) says paths takes ! patterns, that a later positive pattern re-includes a path an earlier negative one excluded, that at least one positive pattern is needed, and that paths and paths-ignore cannot both filter one event.

Built: the workflow uses paths with ! patterns instead of paths-ignore, for push and pull_request; ciPaths in internal/dev/stop.go replaces docsPaths and isCode evaluates it as GitHub does, the last matching pattern deciding. The hooks behave exactly as before (the reviewer checked every case); only CI changes. Tests: TestWorkflowSkipsDocsAndBacklog builds the workflow's lines from ciPaths, checks there is no paths-ignore, and checks each pattern has one of the three shapes isCode matches as GitHub does; TestIsCode covers docs, backlog, Markdown at the root, in .claude, internal and cmd, the slash after a folder name, and code files.

Review (code-reviewer): no bugs; fixed the Skipped message and the descriptions in the two hook scripts, the finish-task skill and CLAUDE.md, which still said all Markdown; the loose shape check; the missing prefix cases; and a second read of the workflow in the test. Added to the research doc that GitHub's docs do not confirm that ** matches names starting with a dot.

Manual check, since GitHub's own filtering cannot be tested here: after the next push that changes only Markdown under internal/ or cmd/, gh run list should show a verify run; after one that changes only README.md or docs/, none; after one that changes only a dotfile such as .golangci.yml, a run. This push changes the workflow and internal/, so it runs CI either way.

Docs updated: CLAUDE.md (Commands), decision 0007 (Update), docs/research/github-actions.md (Update), .githooks/pre-push and pre-commit comments, .claude/skills/finish-task step 10. CHANGELOG is not affected: this is development tooling.

Definition of Done item 7 (CHANGELOG) is not ticked because nothing users notice changed.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
CI now runs verify when Markdown under internal/ or cmd/ changes, since a program can embed it, and still skips pushes that change only docs/, backlog/ or other Markdown. The workflow, the pre-push hook and the Stop hook share one ordered list, ciPaths, kept equal by a test. Still to see on a real run: that GitHub matches files whose names start with a dot with **.
<!-- SECTION:FINAL_SUMMARY:END -->
