---
id: RD-2.5.2
title: SSH config and names for setup in core
status: Done
assignee:
  - '@claude'
created_date: '2026-12-19T18:51:20Z'
updated_date: '2026-12-19T19:21:09Z'
labels: []
dependencies: []
parent_task_id: RD-2.5
ordinal: 31000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Pure functions: the computer's name from its host name (lower-case letters, digits and hyphens, as SocketName accepts), the RemoteForward line for a server's socket folder, name and port, and adding or replacing redit's own marked Host block in an SSH config's text while leaving every other line as it was.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The computer's name from any host name passes SocketName's rule, and an empty or unusable name gives a fallback.
- [x] #2 redit's block for a host is added, or replaced when it differs, leaving every other line and the line endings as they were; applying it twice changes nothing.
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Every acceptance criterion has an automated test, or the notes say why it cannot have one and record the manual check.
- [ ] #2 go run ./internal/dev verify passes: modules, format, lint for every OS, builds for every target, tests with coverage, race detector, dead code and vulnerabilities.
- [x] #3 Every doc the change affects is updated in the same task: README, CLAUDE.md, .claude/rules, docs/DESIGN.md, decision records, command help and messages. The notes name what was updated, or say that nothing was affected.
- [x] #4 Everything redit prints is plain text a screen reader reads cleanly: a status word first, no tables, box drawing, emoji or redrawn lines, and the exact wording is pinned by tests.
- [ ] #5 No file is written unless the user applied and the content differs. A cancelled or failed session leaves the file untouched and keeps the user's edited copy.
- [x] #6 Findings from the code reviewer are resolved.
- [ ] #7 CHANGELOG.md is updated if the change is visible to users.
<!-- DOD:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
internal/core/sshconfig.go: ComputerName, CheckHost, ForwardLine and SetHostBlock with findBlock; table tests including idempotence and broken blocks; DESIGN.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
internal/core/sshconfig.go: ComputerName (first label, lower case, anything but a to z and 0 to 9 becomes one hyphen, trimmed, at most 32 so the socket path stays short, computer when nothing is left; every result passes SocketName's rule, tested); CheckHost (refuses empty, a leading dash, which ssh would take as an option, spaces, quotes, # and =, and the pattern characters * ? ! ,, and control characters); ForwardLine (RemoteForward DIR/redit-NAME.sock 127.0.0.1:PORT, quoted when the path holds a space; 127.0.0.1 because localhost can mean ::1 first, where the helper does not listen); SetHostBlock (redit's block between # redit-local setup: begin HOST and end HOST lines, with Host HOST and the lines indented; replaced where it is, or added at the end after a blank line; the config's CRLF kept; unchanged reported when it is already right; a begin without an end, an end without a begin, or two blocks refused with ErrBrokenBlock and the config left as it was). Tests cover each case and run every result through SetHostBlock again to check a second run changes nothing; coverage of core is 100 percent. Docs: DESIGN (the forward line, the name, the block).

Review: 1 blocker, 2 bugs, 5 should-fix, 7 nice-to-have; all done. First checked with ssh -G -F against scratch configs on Git for Windows' 10.3p1, Windows' 9.5p2 and WSL's 9.6p1, without connecting, and recorded in docs/research/ssh-socket-forwarding.md (Update 2026-12-19): one RemoteForward line with a quote or a colon breaks every connection, even in another host's block; a raw % fails and %% is one %; a double-quoted path with a space works; a byte order mark breaks two of the three clients; Host matches the name as typed, case kept. Blocker: ForwardLine now returns an error and refuses a socket path with a quote, a backslash, a colon, a #, a tab, a control character or bytes that are not UTF-8, or a relative folder (ErrBadSocketPath). Bugs: % is written as %%; CheckHost refuses @, brackets and backslashes as well, since ssh takes user@ and brackets off before matching. Should-fix: a socket path over 107 bytes is refused (ErrLongSocketPath), tested at 107 and 108; SetHostBlock calls CheckHost itself; the quoted space is verified on all three clients; FuzzComputerName checks any host name gives a short, non-empty name SocketName accepts (fuzzed 10 seconds here, and by the pre-push hook); these notes record what ran against real ssh. Nice: markers are found with spaces around them; an IP address keeps all its numbers; every case is a named subtest, with checkStrings shared by SafeName and ComputerName in helpers_test.go; new cases for web1 beside a web10 block, an end marker at the end without a line ending, and bytes that are not UTF-8; a config holding NUL bytes or starting with a byte order mark is refused (ErrConfigEncoding); ErrBrokenBlock reads plainly; DESIGN's sentence is rewritten. Moved to RD-2.5.4: check the written config with ssh -G and put the earlier one back if ssh cannot read it. Docs: DESIGN, research ssh-socket-forwarding.md.

Second review: 0 blockers, 2 bugs, 4 should-fix, 6 nice-to-have; all done. Measured first with ssh -G on the three clients (research Update): an unset ${VAR} in a path breaks every connection and ${HOME} is expanded or refused, so $ is refused; all three clients refuse a 108-byte path and accept 103 and 104, macOS's own limit is 104 and untested, so the written path, with each %% counted as written, is at most 103 bytes (tests at 103, 104 and a doubled %); ssh://web1 is read as an address, so CheckHost refuses /. Should-fix: the research and DESIGN state the client's and the server's limits; a comment line inside the block says everything between the markers is replaced, the doc comment says so, and a test pins that a user's line inside the block is replaced; core.SocketFile builds redit-NAME.sock for ForwardLine, SocketName's constants, the fuzz test and the remote test. Nice: the control-character check is plain; ErrBrokenBlock covers a missing, misordered or repeated marker; a config with lone carriage returns is refused, and mixed endings settle on CRLF and stay; TestForwardLine checks the line is empty on an error; ForwardLine's comment says the name comes from ComputerName; FuzzSetHostBlock checks for any config that a refusal changes nothing, a second run changes nothing, and a config without redit's block keeps its text as the start of the result (fuzzed 20 seconds here; the pre-push hook fuzzes it too). Tests pass on Windows and in WSL; core coverage 100 percent.

Definition of Done: item 2, verify --fast passes, and the full verify's dead-code step flags these functions until RD-2.5.4 calls them, as for RD-2.5.1. Item 5 does not apply: nothing is written here; RD-2.5.4 writes the config. Item 7: users see nothing until RD-2.5.4.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Pure functions for setup: the computer's name from its host name, a check that a host can be written into a Host line, the RemoteForward line with every path that would break an SSH config refused, and adding or replacing setup's own marked block in an SSH config while keeping every other line and its line endings, with nothing changed on a second run. What ssh accepts was measured on the three clients here and recorded in the SSH research.
<!-- SECTION:FINAL_SUMMARY:END -->
