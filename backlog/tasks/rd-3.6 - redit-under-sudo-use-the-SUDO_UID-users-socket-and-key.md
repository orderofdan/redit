---
id: RD-3.6
title: 'redit under sudo: use the SUDO_UID user''s socket and key'
status: Done
assignee:
  - '@claude'
created_date: '2026-12-20T18:45:44Z'
updated_date: '2026-12-21T03:48:58Z'
labels:
  - remote
dependencies: []
parent_task_id: RD-3
ordinal: 51000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
sudo visudo and sudo systemctl edit run redit as root. redit then finds the invoking user through SUDO_UID, never HOME alone, and uses that user's sockets and key, which belong to that user, while its own copies stay in root's folder. Decide how a key problem under sudo falls back (RD-3 notes, from the RD-9 review).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Run as root with SUDO_UID, redit connects through that user's socket with that user's key, and never creates anything in that user's home.
- [x] #2 Without SUDO_UID, or when it names no user, redit behaves as root's own run, and a key that is not usable under sudo is handled as the notes decide.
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
1. Places gains Owner, the user whose sockets and keys they are. UserPlaces: run as root with SUDO_UID naming a user in the user database (not 0), sockets and keys are that user's (/run/user/UID and their ~/.redit), and copies stay in root's own ~/.redit; otherwise the running user's, as before.
2. ownedBy(info, uid); readKey and stale socket removal check the Owner, not the running user; the copies folder still the running user's.
3. Key problems under sudo: the same rules as without sudo, now that a key of the SUDO_UID user is that user's; a missing or open key is a setup problem in both cases.
4. Tests: placesFor table (not root, root with SUDO_UID, root with 0, bad, unknown user); readKey with another owner; session tests set Owner.
5. Docs: DESIGN, safety.md, SETTINGS (REDIT_ variables under sudo), CHANGELOG.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
2026-12-20, built. Places gained Owner, the user whose sockets and keys they are. UserPlaces calls placesFor(uid, SUDO_UID, lookup, HOME): run as root, a SUDO_UID that is a number other than 0 and names a user in the user database makes the sockets /run/user/SUDO_UID and that user's ~/.redit, and the keys that user's ~/.redit/keys, while the copies stay in root's own ~/.redit/copies, so nothing is made in the user's home; HOME is never used for that user. Otherwise SUDO_UID is ignored: for a user other than root, who cannot reach another user's sockets, for 0, a value that is not a number, and one naming no user. readKey and the stale socket removal check ownership against Owner (ownedBy), so the user's key is accepted under sudo and a key of anyone else, root included, is refused; the copies folder still checks the running user (ownedByMe). The RD-9 review's concern, that a key root cannot use would stop sudo visudo instead of falling back, is settled by this: the SUDO_UID user's own key is now usable, and a missing, open or foreign key is a setup problem under sudo as without it, so the same lines apply; no other fallback rule was needed. Tests: TestPlacesFor (a user, a user with SUDO_UID, root, root through sudo, SUDO_UID 0, not a number, no such user), TestReadKeyOwner, the socket tests with Owner. Real sudo in WSL needs the owner's password; a check script (scratchpad rd36/check.sh: a stand-in helper from the test binary on /run/user/UID, a temporary key, sudo redit on a scratch file, then removal of what it made) was dry-run without sudo and passed; the owner is asked to run it with sudo. Docs: DESIGN (sudo paragraph, M2 status), .claude/rules/safety.md, CHANGELOG.

2026-12-20, live check on the owner's server (orderofdan.me, Debian 13, OpenSSH 10.0p2, the owner's go-ahead), with the new redit installed by redit-local setup and a redit-local run on the PC whose editor was the test binary as a fake editor, so no window opened: (1) the stale socket from an earlier login made ssh warn that the forward failed; redit removed it, said 'Removed: ... reconnect with ssh ...' and fell back (REDIT_FALLBACK=true); (2) redit a.conf b.conf opened both in one editor start (tabs), with no computer named, so the ancestor check proved the socket through Debian's sshd running as root with privilege separation, and Enter saved both; (3) a change made on the server during the edit brought the conflict question, Enter did nothing, C cancelled and left the change, status 1; (4) the same with O wrote the edit; (5) sudo -n ~/.local/bin/redit on a root-owned scratch file in /tmp: opened through dan's socket and key, proven, saved as root with owner and mode kept, nothing changed in /home/dan/.redit, the copy in /root/.redit/copies; (6) redit started with systemd-run --user, outside the SSH process tree as under tmux (not installed): 'Opened a.conf in fake on the PC's name.'; with REDIT_CHOOSE_COMPUTER=ask the one-computer question came, and 1 opened it. Everything made was removed afterwards: ~/rdcheck, the /tmp files, /root/.redit (absent before), the leftover socket, and the session folders the cancelled checks kept on the PC.

Review: one blocker, fixed: no test showed that Connect passes the owner to its checks; TestConnectOtherOwner now has Owner set to another user: the test user's own stale socket and live helper are neither removed nor connected to, and nothing counts as reached. Also fixed: reach connects only to a socket owned by the owner (a link or other file is skipped before any connection, so root never connects where the user points it); readKey opens the key once, with O_NOFOLLOW and O_NONBLOCK, checks the open file (a plain file, the owner's, private) and reads at most 1 KiB (errKeyNotFile for a link or pipe, TestReadKeyNotAFile); TestUserPlacesIgnoresHome clears SUDO_UID; TestPlacesFor has a user with no home; session_test sets Owner. DESIGN now says LDAP and SSSD users are not found under sudo (the release build reads /etc/passwd), and what a root tmux does. Research: sudo-rs sets SUDO_UID like sudo (docs/research/editor-callers.md, Update 2026-12-20). SETTINGS was not affected: it already says the REDIT_ variables do not arrive under sudo. Not done: removing stale sockets relative to an opened folder (os.Root), which closes a race of a few system calls under sudo only, left as is; how sudo visudo gets redit as its editor is a draft for the README. The real sudo check ran on the owner's server (above).
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Run as root through sudo, as sudo visudo and sudo systemctl edit run their editor, redit finds the user who ran sudo through SUDO_UID in the user database and uses that user's sockets and key, which must be that user's own; its copies stay in root's own folder, so nothing is made in the user's home. It connects only to real sockets of that user's and reads the key through one checked open file, refusing links and pipes. A SUDO_UID of 0, not a number or naming no user is ignored, and so is SUDO_UID for anyone but root. Checked live on the owner's server: sudo redit on a root-owned scratch file opened through the owner's connection, saved as root, and left their ~/.redit unchanged.
<!-- SECTION:FINAL_SUMMARY:END -->
