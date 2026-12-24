---
id: RD-74
title: Write only the file redit read
status: Done
assignee:
  - '@claude'
created_date: '2026-12-24T15:00:32Z'
updated_date: '2026-12-24T16:05:19Z'
labels: []
dependencies: []
ordinal: 111000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From the fifth outside review (an earlier finding). At apply, redit opens the file again by its name, following a link, and checks only that the content is what it sent. If the name now leads to another file with that content, such as one renamed over it or a link to a file elsewhere, redit writes there. Under sudo, in a folder others may write, that writes as root into a file the user never opened. The write should go ahead only while the name leads to the same file redit read, and treat anything else as a change made meanwhile, which asks.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 A file reached through a link is still written when the link leads to the same file as when redit read it, tested.
- [x] #2 DESIGN.md, safety.md and SECURITY.md say that the check covers the file's identity as well as its content.
- [x] #3 When the name leads to another path than when redit read it, or to a file at that path with another owner or more than one name, redit writes nothing and tells the user, keeping the edited copy, tested.
- [x] #4 Another regular file put at the same path, as an editor's save leaves, is asked about with the change question, saying it was replaced, even with the same content; O writes that file only, and a file put there during the question is asked about again (owner, 2026-12-24), tested.
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Every acceptance criterion has an automated test, or the notes say why it cannot have one and record the manual check.
- [x] #2 go run ./internal/dev verify passes: modules, format, lint for every OS, builds for every target, tests with coverage, race detector, dead code and vulnerabilities.
- [x] #3 Every doc the change affects is updated in the same task: README, CLAUDE.md, .claude/rules, docs/DESIGN.md, decision records, command help and messages. The notes name what was updated, or say that nothing was affected.
- [x] #4 Everything redit prints is plain text a screen reader reads cleanly: a status word first, no tables, box drawing, emoji or redrawn lines, and the exact wording is pinned by tests.
- [x] #5 No file is written unless the user applied and the content differs. A cancelled or failed session leaves the file untouched and keeps the user's edited copy.
- [x] #6 Findings from the code reviewer are resolved.
- [x] #7 CHANGELOG.md is updated if the change is visible to users.
<!-- DOD:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
Note the path and the file read; at the write, refuse a name that leads to another path, ask about another file at the same path (owner's decision), pin the answer to the file asked about; tests, docs, decision 0004 Update.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
At read, redit notes the file (device and inode) and the path its name leads to, links followed, and requires that path to be the file just read. At the write, prepareRead refuses a name that leads to another path (ErrLeadsElsewhere, output.LeadsElsewhere) before opening it, and gives a resolve error such as a removed file to FileProblem, so it is still said to be missing. Another file than the one read is asked about with the change question, which says it was replaced (output.Conflict's replaced), only when it is the regular file at the path read, looked at with Lstat once open so a link swapped in for the open is found, with one name and the read file's owner (plainReplacement); otherwise ErrLeadsElsewhere. The owner chose asking over ending the session on 2026-12-24, since vim, sed -i and git save by renaming a new file over the old one. After O, ConflictError.Agree pins Read to the file asked about, so another put there during the question is asked about again; a New file that appeared is pinned the same way, and one that appeared with more than one name is refused. plainReplacement and oneName are always true on Windows, where redit only builds and tests. Loops over changes index, since Change grew past gocritic's copy limit. Tests: TestWriteAllOnlyTheFileRead (the same file through a link, renamed over with the same and other content, a link and a hard link to another), TestWriteAllNewAgreedPinned, TestWriteAllReplacedAgain, TestWriteAllLinkAtTheOpen (a beforeOpen hook), TestWriteAllNewHardLink, TestPlainReplacement (another owner, through a fake Stat_t, since a test cannot make a file another user owns), TestEditReplaced (O and C), TestEditReplacedByLink, TestEditRemovedMeanwhile, TestWriteProblem and the pinned Conflict and LeadsElsewhere lines. readTarget's new check that the resolved path is the file just read has no test: it would need a hook between reading and resolving, for a window of a few system calls, and it ends with a problem before anything is opened in the editor. verify passed on Windows; every test, end-to-end included, passed in WSL; macOS and FreeBSD run in CI. Docs updated: DESIGN.md (the apply step, the link paragraph, a file that appeared), .claude/rules/safety.md, SECURITY.md, decision 0004 (Update 2026-12-24), CHANGELOG. Reviews: three rounds; every blocker, bug and should-fix was fixed, apart from the readTarget hook above; follow-ups went to DRAFT-55 (overlayfs copy-up), DRAFT-56 (recordedName) and DRAFT-57 (folder identity, and checking before keeping a copy). No manual check is needed beyond the owner's usual edits; a check worth doing once: edit a file with redit, save it meanwhile from another SSH session with vim, press Enter, and hear the replaced question.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
redit writes only into the file it read. A name that now leads to another path, or a file in its place with another owner or more than one name, writes nothing and says so. Another file put at the same path, as a vim or sed -i save leaves, is asked about as replaced, and O writes that file only. Try: open a file with redit, save it from another SSH session with vim, then press Enter and listen to the question.
<!-- SECTION:FINAL_SUMMARY:END -->
