---
id: RD-3.4
title: 'redit: remove stale sockets and say to reconnect'
status: Done
assignee:
  - '@claude'
created_date: '2026-12-20T18:45:43Z'
updated_date: '2026-12-20T20:05:22Z'
labels:
  - remote
dependencies: []
parent_task_id: RD-3
ordinal: 49000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Released sshd versions leave the socket file behind, and the next connection's forward then fails. A socket that refuses the connection has no listener: redit deletes it, only when it is a socket of the user's in redit's folders, and tells the user to reconnect when no other socket answered.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 A redit socket that refuses connections is deleted, and when no helper answered, the message says it was stale and to reconnect.
- [x] #2 A socket that accepts, a file that is not a socket, and anything outside redit's socket folders are never deleted.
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
1. connect: before dialling, Lstat the socket; a dial refused with ECONNREFUSED on a file that is a socket of the user's, still the same file afterwards, is removed.
2. Connect returns a NoHelperError (Is ErrNoHelper) with the sockets removed, those that could not be, and whether any socket accepted.
3. Session: before falling back, say each removed socket, and to reconnect when no socket accepted; say a socket that could not be removed, with the rm command.
4. Tests: a stale socket is removed and said; a regular file named like a socket, a socket that accepts, and a folder are kept.
5. Docs: DESIGN, CHANGELOG.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
2026-12-20, built. connect.go: Connect calls Lstat on each socket before dialling it; a dial refused with ECONNREFUSED goes to NoHelperError.removeStale, which removes the file only when it is a socket (fs.ModeSocket) owned by the user and still the same file afterwards (os.SameFile with a second Lstat), so a socket that sshd with StreamLocalBindUnlink put there meanwhile is kept. Only paths from sockets() come there: redit-NAME.sock files in places.SocketDirs. A regular file also refuses a Unix connection on Linux, which the mode check covers. Connect's last error is now a *NoHelperError, which Is ErrNoHelper, with Removed, NotRemoved (os.PathError) and Reached, which says whether any socket accepted; refused() replaces the dial check inside isSilent. The session's sayStale prints, before the fallback, a problem line for each socket that could not be removed (output.StaleNotRemoved, with the rm command) and output.StaleRemoved for the removed ones, adding the advice to reconnect when no socket accepted; when a helper answers, removals are not said. 'Removed:' is a new status word in the output test's list. Tests: TestConnectRemovesStale (stale removed; a regular file, a folder and a live socket named like redit's kept; Reached true), the session subtest 'stale socket without key' (the line and the socket gone), output wording. Not tested: a socket of another user (needs root), a removal that fails (needs a folder the user cannot write while the socket is theirs). Docs: DESIGN (the stale socket paragraph, M2 status), CHANGELOG. Manual check for the owner: on a server whose sshd lacks StreamLocalBindUnlink, log in twice from the same computer, close the first session, log out of the second and log in again; ssh warns that remote port forwarding failed; run redit there and hear 'Removed: ...' with the advice to reconnect; reconnect and edit.

Review: fixed. Removed sockets were said only when no helper answered, so a key or handshake problem from another socket hid them; Connect now returns Found (Removed, NotRemoved with path and error, Reached) next to its error, which is ErrNoHelper again rather than a NoHelperError, and the session says the removals on every path, with the advice to reconnect only when no helper answered and no socket accepted. Every removal error is kept, not only os.PathError. The phrase for a stale socket is one constant; refused() became neverReached(). New tests: TestConnectRemovesStale also keeps a stale socket named other.sock and a link named redit-link.sock to a stale socket outside the folder (Lstat sees the link); TestEditStaleNotRemoved (a 0500 folder: the StaleNotRemoved line, then the fallback's, and the socket stays); TestEditStaleAndKeyMissing (the removal said with the key problem, without the advice to reconnect). DESIGN now names the redit-NAME.sock condition and says the window for a socket sshd makes meanwhile is a few system calls wide; .claude/rules/tests.md says the end-to-end redit may remove stale redit sockets in /run/user/UID. Corrected manual check, replacing the one above: on a server whose sshd lacks StreamLocalBindUnlink, connect as session A, then open session B from the same computer while A stays open; ssh warns in B that remote port forwarding failed. Close A, keep B open, run redit in B, and hear 'Removed: ...' with the advice to reconnect; open a new connection while B is still open and edit there. Closing every session would let systemd delete /run/user/UID with the socket, leaving nothing to remove.

Connect returns a Connection (Conn, Raw, Found) and its error, since revive allows three results. The review's note that CLAUDE.md's status was stale did not apply: it was brought up to date in RD-3.1.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
redit removes a socket an earlier SSH connection left behind on the server: one that refuses a connection, named redit-NAME.sock in redit's own socket folders, a socket (not a link or another file) of the user's, and still the same file afterwards. It says 'Removed: PATH, a socket an earlier SSH connection left behind.' on every path, and adds that it may have kept this connection from reaching redit-local, and to reconnect, when no helper answered and no socket accepted. A socket it cannot remove gets a problem line with the rm command. To try on a server without StreamLocalBindUnlink: connect as A, open B from the same computer while A stays open (ssh warns the forward failed), close A, run redit in B and hear the Removed line, then open a new connection while B is still open and edit there.
<!-- SECTION:FINAL_SUMMARY:END -->
