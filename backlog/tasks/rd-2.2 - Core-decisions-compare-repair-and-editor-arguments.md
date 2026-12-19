---
id: RD-2.2
title: 'Core decisions: compare, repair and editor arguments'
status: Done
assignee:
  - '@claude'
created_date: '2026-12-19T01:55:13Z'
updated_date: '2026-12-19T14:59:36Z'
labels:
  - core
milestone: m-1
dependencies: []
parent_task_id: RD-2
ordinal: 11000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
internal/core: decide changed or unchanged, repair CRLF and byte-order marks the editor added, parse editor arguments (several files, --, +NUMBER), refuse binary and oversized files, and make safe file names for Windows.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Identical content is reported as unchanged and is never written.
- [x] #2 CRLF is turned back into LF only when the original had no carriage returns, and an added BOM is removed only when the original had none, and the result says what was repaired.
- [x] #3 Arguments --, +NUMBER and several files are parsed as sudoedit, visudo, systemctl and less pass them.
- [x] #4 Files with a NUL byte or over 8 MB are refused with the reason.
- [x] #5 Windows-reserved names and characters are made safe while keeping the name recognisable.
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Every acceptance criterion has an automated test, or the notes say why it cannot have one and record the manual check.
- [x] #2 go run ./internal/dev verify passes: modules, format, lint for every OS, builds for every target, tests with coverage, race detector, dead code and vulnerabilities.
- [x] #3 Every doc the change affects is updated in the same task: README, CLAUDE.md, .claude/rules, docs/DESIGN.md, decision records, command help and messages. The notes name what was updated, or say that nothing was affected.
- [x] #4 Everything redit prints is plain text a screen reader reads cleanly: a status word first, no tables, box drawing, emoji or redrawn lines, and the exact wording is pinned by tests.
- [ ] #5 No file is written unless the user applied and the content differs. A cancelled or failed session leaves the file untouched and keeps the user's edited copy.
- [x] #6 Findings from the code reviewer are resolved.
- [ ] #7 CHANGELOG.md is updated if the change is visible to users.
<!-- DOD:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. internal/core/content.go: Editable refuses content with a NUL byte or over proto.MaxFileSize, with the reason; Decide compares the edited copy with the original after repair and says changed or unchanged, and which repairs it made.
2. Repair: remove a UTF-8 byte-order mark the original did not have, then turn CRLF into LF only when the original had no carriage return. Content that equals the original after repair is unchanged and is never written.
3. internal/core/args.go: ParseArgs takes what callers pass: a lone -- ends the options, +NUMBER before it is the line to start on, other arguments starting with - before it are refused (redit's options live in its config), and every other argument is a file. At least one file.
4. internal/core/names.go: SafeName for the helper's sessions folder on Windows: characters Windows refuses become _, trailing dots and spaces are kept by replacing them, and reserved device names get a _ after the base name, so the name stays recognisable.
5. Table tests for each, a fuzz target for the repair with seeds, 90 percent coverage.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
The size limit is MaxFileSize in internal/proto, 8 MiB (8 << 20); the criterion's 8 MB means that. Reuse the constant rather than defining it again.

internal/core: content.go (Editable refuses a NUL byte or more than proto.MaxFileSize, 8 MiB, with ErrBinary or ErrTooLarge; Decide removes a byte-order mark the original lacked, then turns CRLF into LF when the original had no carriage return, and calls the result unchanged when it equals the original, with no content and no repairs, so nothing is written), args.go (ParseArgs: a lone -- ends the options and every later argument is a file; +NUMBER before it is the line, the last one wins, and +0 or one too large is refused; other arguments starting with - before it are refused, since redit's options live in its config; a lone - is a name; at least one file), names.go (SafeName: <>:"/\|?* and control characters below space become _, trailing dots and spaces become _, and reserved device names, checked before the first dot as Windows does, including CONIN$, CONOUT$ and COM or LPT with superscript digits, get _ after the base name). Core imports internal/proto for MaxFileSize rather than defining 8 MiB again. Tested: tables for every caller's arguments from docs/research/editor-callers.md, the repair cases including an original with CRLF, a lone CR or a BOM, and the names; FuzzDecide ran 30 s; coverage 100 percent. Docs: docs/DESIGN.md (refused options). The criterion's 8 MB is 8 MiB, as RD-2.1 settled.

Review: no blockers or bugs, 5 should-fix and 7 nice-to-have. Done: Decide checks the edited copy with Editable, so a copy saved as UTF-16 or grown past 8 MiB is refused and never written (tested with UTF-16 LE); decision 0001 has a dated Update for refusing options before --, and DESIGN says a lone - is a name, a line of 0 or too large is ignored, and empty arguments are skipped; core uses proto.SizeText (now exported), so sizes are said one way; empty arguments, which sudo-rs can pass, are skipped; systemctl with several files is tested, and systemd 255's source confirms it passes +LINE only for a single file (recorded in docs/research/editor-callers.md). Nice-to-haves done: an out-of-range line is ignored rather than refused; the option message says to put -- before a name starting with -; Repairs.Any is gone; reserved names with a space before the dot (CON .txt) are made safe; bytes that are not UTF-8 become _ (tested); FuzzDecide checks both 'only when' halves of criterion 2. Taken to later tasks: RD-2.4 has a new criterion that files of one session never share a path, and RD-2.3 has a note on next steps for core's reasons. Fuzzed 20 s more; coverage 100 percent. Definition of Done item 5: decisions here keep files untouched unless content changed and is text, which is the item's core, but the writing itself is RD-2.3, so it is left for there. Item 7 does not apply: nothing a redit user sees yet.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
internal/core decides whether an edit changed a file, undoing a byte-order mark or CRLF line endings that an editor added when the original had none, and refusing an original or edited copy with a NUL byte or over 8 MiB. It reads the command lines that git, sudoedit, visudo, systemctl and less pass (--, +NUMBER, several files), refusing options, and makes server file names safe for the helper's folder on Windows. Nothing to try yet: RD-2.3 uses it.
<!-- SECTION:FINAL_SUMMARY:END -->
