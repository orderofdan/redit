---
id: RD-77
title: Stop a write on a lock error that does not mean the file system has no locks
status: Done
assignee:
  - '@claude'
created_date: '2026-12-24T15:00:50Z'
updated_date: '2026-12-24T17:05:27Z'
labels: []
dependencies: []
ordinal: 113000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From the fifth outside review (an earlier finding). lockTarget (internal/remote/write.go) takes every flock error except EWOULDBLOCK as a file system without locks and writes without one. Only the errors that mean locks are not supported there, such as ENOLCK or EOPNOTSUPP, should; any other should stop the write with the edited copy kept. Research which errors flock gives on NFS, CIFS, FUSE and the other file systems redit meets, on Linux, macOS and FreeBSD, before choosing.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 A research note in docs/research says which flock errors mean no locks on Linux, macOS and FreeBSD, with sources.
- [x] #2 lockTarget writes without a lock only for those errors; any other stops the write, writes nothing and keeps the edited copy, with a problem line pinned by a test.
- [x] #3 DESIGN.md, safety.md and SECURITY.md say which file systems are written without a lock.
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
1. Research which flock(2) errors mean the file system takes no locks on Linux, macOS and FreeBSD (NFS, CIFS/SMB, FUSE, others), into docs/research. 2. lockTarget and lockCopies write without a lock only for those; EINTR retries; any other error stops the write with the edited copy kept, with a problem line. 3. Tests, docs.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Research: docs/research/flock-errors.md (an agent's research, checked and corrected after review): ENOLCK, ENOTSUP, EOPNOTSUPP and ENOSYS mean a file system without locks on Linux, macOS and FreeBSD. lockFile goes through a flock seam (tests replace it) and lockResult: EWOULDBLOCK is errLocked; EACCES and EDEADLK (SMB's way of saying a lock is held through the server) and EINTR on a lock that does not wait are errLocked wrapping their errno, so prepareAll waits as for a held lock and looks at stop, and one that lasts past lockWait is a LockError with its reason (lastingLock) rather than ErrBusy, since EACCES also comes from a security module; only the waiting lock on a new record retries EINTR. errNoLocks writes without a lock; anything else is a LockError, said as output.LockFailed with the edited copy kept. create stats the file it made before locking and removes it through its folder (uncreate) when the lock fails. Not asked of the owner, with reasons in decision 0004's Update: EACCES and EDEADLK as held while waiting (util-linux flock, dpkg and systemd do the same), and ENOLCK as no locks, which on Linux NFSv3 and 9p also covers a lock the server failed to give, since stopping would make redit unusable on NFS without lockd. The review found that making records without a lock on a lockless copies folder would let a second run take a write in progress for an unfinished one, so that part was taken out again and became DRAFT-58. Tests: TestLockResult, TestLockFailureWritesNothing (EIO at a write and at a create), TestLockInterrupted, TestLockRefusalLasting (in a synctest bubble), TestWriteProblem's lock case and the pinned LockFailed line. verify passed on Windows; every test, end-to-end included, passed in WSL. Docs updated: DESIGN.md, .claude/rules/safety.md, SECURITY.md, decision 0004 (Update 2026-12-24, lock errors), CLAUDE.md's list of research documents, CHANGELOG. Not tried on a real NFS, SMB, macOS or FreeBSD lock failure; the errno handling comes from the research's source reading.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
redit writes without a lock only on a file system that takes none, such as an NFS mount without its lock daemon. A lock that fails for another reason, such as a disk error, writes nothing and says so, keeping your edited copy, and a refusal that lasts is said with its reason rather than as another program's lock. Nothing to try by hand on ordinary disks.
<!-- SECTION:FINAL_SUMMARY:END -->
