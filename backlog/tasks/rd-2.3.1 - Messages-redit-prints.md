---
id: RD-2.3.1
title: Messages redit prints
status: Done
assignee:
  - '@claude'
created_date: '2026-12-19T15:19:28Z'
updated_date: '2026-12-19T15:29:11Z'
labels:
  - remote
milestone: m-1
dependencies: []
parent_task_id: RD-2.3
ordinal: 20000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
internal/output builds every line redit prints: status words first (Opened, Saved, Unchanged, Cancelled, Problem), the file's name first, the same wording each time, and a next step for each problem. It turns the errors of internal/core and internal/proto into those lines.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Every line redit prints is built by a function in internal/output, starts with a status word, and is pinned by a test.
- [x] #2 Each problem from core, proto and the file system says what happened and what to do next, in one or two sentences.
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
1. internal/output/output.go: Say writes one line to a writer; it is the only way redit prints.
2. internal/output/redit.go: Opened, the unchanged question, Saved with what was repaired, Unchanged, Cancelled, and the problems redit has: no file, an option, a file that is not text or too large, no permission (naming sudoedit), a missing file, no terminal, a failed write that names the kept copy, and the helper unreachable or silent.
3. Problem(err, name) turns core's and proto's errors into one line with a next step: wrong key, other version (saying which side to update), closed connection, a bad message, an error the helper reported.
4. Tests pin every line, and check each starts with a status word and has no control characters.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
internal/output: output.go (Say, the one way to print a line) and redit.go (Opened, NothingChanged, Saved with what was repaired, Unchanged, Cancelled, NotLinux, NoTerminal, Missing, NoPermission naming sudoedit as DESIGN words it, WriteFailed naming the kept original and the edited copy, HelperUnreachable, EditedNotText for a copy saved as UTF-16 or too large, and Problem, which maps core's and proto's errors: no files, not text, too large, wrong key, other version saying which side to update, closed connection, bad message, an error the helper reported with its code read as words). The word after 'Problem:' stays lower case, as in DESIGN's example. Choices: files are named by base name, as the editor's title says them; a missing file is refused for now with a next step, because creating files raises questions about mode and owner (a draft can take it up). Tested: every line pinned, and each checked for a status word first, control characters and table symbols; coverage 98.2 percent. Some lines (the unchanged question, the kept copy) are used by RD-2.3.2 to RD-2.3.4, which may adjust them; their tests change with them.

Review: 1 blocker, 3 bugs, 7 should-fix, 4 nice-to-have; all done or recorded. Blocker: WriteFailed now names the full path, says the write failed partway so the file may be incomplete, gives the reason without the path a file system error repeats, says the original is kept and gives the command that puts it back (cp KEPT FILE), and says the edited copy stays on the owner's computer; tested with a real *fs.PathError. The restore offer on the next run is RD-2.3.2's to build or to leave to a draft. Bugs: EditedNotText has its own next step for a copy too large and falls back to Problem for other errors; the default and the helper-reported lines have a next step, and a FrameSizeError joins the bad-message line, which now names redit-local and both causes (another program on the port, or different versions); the option refusal is a core.OptionError whose line output builds, tested with ParseArgs' real error. Should-fix: core's sentinel texts are now subject-less (has a NUL byte..., is larger than 8 MiB) and output puts the file's name before them, so the wording lives once; HelperUnreachable says run redit-local run, then redit again, and reconnect only if that fails; DESIGN records that a missing file is refused, that commands quote paths that need it, and the failed-write line; paths in commands are shell-quoted only when needed (tested with a space and a quote); Saved is two sentences, verb first; Say replaces control characters with _, so a name with a line break or an escape sequence stays one line (tested). Nice-to-haves: NotLinux no longer says the system's code name; list and the plural words are simpler; NoPermission says 'to change'. The NUL and too-large lines explain rather than give an action, because no action in redit fixes them; this is noted here. Drafts: DRAFT-7 (create a missing file), DRAFT-8 (tell apart files with the same base name). Coverage 98.5 percent. The stale-socket line and the sudoedit form of Opened belong to RD-2.3.4. Docs: DESIGN (Writing files safely). Definition of Done item 5: no file is written here; the messages only describe it. Item 7 does not apply yet: the messages reach users with RD-2.3.4.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
internal/output builds every line redit prints, each starting with a status word, naming the file first and saying what to do next for each problem; Say keeps a line one line whatever text it carries. internal/core's errors are worded to follow a file's name.
<!-- SECTION:FINAL_SUMMARY:END -->
