---
id: RD-3.5
title: 'redit: choose this connection''s socket with the ancestor check'
status: Done
assignee:
  - '@claude'
created_date: '2026-12-20T18:45:44Z'
updated_date: '2026-12-20T20:54:27Z'
labels:
  - remote
dependencies: []
parent_task_id: RD-3
ordinal: 50000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
When several sockets lead to helpers, redit prefers the one whose listening sshd is one of its own ancestors, found through SO_PEERCRED and /proc. Inside tmux, where that link is lost, it uses the live socket that passes the handshake, and asks when more than one does (docs/research/ssh-socket-forwarding.md).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 With several live sockets, redit uses the one whose listening process is its ancestor.
- [x] #2 When none is an ancestor and more than one helper answers, redit asks which computer to use, each choice on its own line with its number first.
- [x] #3 When the one helper that answers is not proven to be this connection's, redit opens the files there and names its computer; REDIT_CHOOSE_COMPUTER=ask on the server asks instead, even for one (owner, 2026-12-20).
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
1. core: ParentOf(stat) reads the parent ID from /proc/PID/stat (after the last ')'); ChoiceOf(chunk, n) reads a digit 1..n, C/Escape/Ctrl+C cancel.
2. remote, Linux: peerPID through SO_PEERCRED; ancestors() walks /proc/PID/stat from redit's parent; other systems: no peer, so no socket is mine.
3. Connect: connect to every socket first (stale ones removed); the sockets whose listener is an ancestor are this connection's, and only they are tried when any exists; otherwise every live socket is tried; when more than one passes the handshake, Connect closes them and returns their names to choose from.
4. Session: say the choice, one computer per line with its number, read a digit, connect again to the chosen socket; C or a signal cancels.
5. Tests: core parsing and keys; Connect with a socket marked as this connection's, and with two answering and none marked; the session's choice; the e2e test runs the real ancestor check through sshd.
6. Docs: DESIGN, CHANGELOG.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
2026-12-20, built. core: ParentOf reads the parent ID from /proc/PID/stat after the last ')'; ChoiceOf reads a digit from 1 to n (at most 9), C, Escape and Ctrl+C cancel, Enter and pastes decide nothing. remote: peer_linux.go has thisConnection (SO_PEERCRED through unix.GetsockoptUcred, then isAncestor walking /proc from redit's parent, stopping at the first process, at an unreadable parent and after 1024 steps); peer_other.go says no socket is mine elsewhere. Connect now connects to every socket first (Found.reach, which removes stale ones), keeps only the sockets mine says are this connection's when there are any (onlyOurs, closing the rest), then runs the handshake on each (shake); one that passes is used; several that pass are closed and their computers' names returned as Choices; Connect takes mine as a parameter, and ConnectTo connects to the chosen computer's socket. When this connection's socket exists but its helper does not answer, redit falls back rather than use another computer. Editor.connect says the stale sockets, then for Choices prints output.ChooseComputer (a Choose line, then 'N, NAME.' per line, at most nine) and reads a digit with AskChoice; C or a signal cancels. Editor.mine replaces the check in tests, whose helpers run in the test's own process. Tests: TestParentOf, TestChoiceOf, TestIsAncestor, TestPeerPID (SO_PEERCRED names the test process, parentOf matches Getppid, and a socket the process listens on itself is not its ancestor's), TestConnectThisConnection (the mine socket is used; when it is silent, ErrNoHelper rather than the other), TestEditChoosesComputer (the list, 2 opens on pc and not on the laptop; C cancels), output wording. The end-to-end test now starts a decoy helper on a second socket with a key the server holds, in a child process of the test binary (the test itself is an ancestor of the sshd it started): redit through ssh must edit without asking which computer, and the decoy fails the test if a session opens through it. Checked: with thisConnection forced to false, the end-to-end test fails with the Choose question, so the decoy is in play and the real ancestor check works through sshd 9.6 in WSL, where the socket's listener is 'sshd: bob@pts/N' and the shell is its child. Debug lines used for this were removed. listenOnce in the session tests now serves each connection in turn. Docs: DESIGN (the socket choice), CHANGELOG. Not tested: a privileged sshd (root, privilege separation), tmux; the research says the listener is the user-privileged child, the shell's parent, there too. Manual check for the owner: with redit-local running on two computers, log in to the same server from both; run redit in each and hear the file open on the computer you typed at; inside tmux, attached from one, hear the question which computer, and press its number.

2026-12-20, after the review, with the owner's choice: when the helper that answered is not proven to be this connection's (tmux, a failed forward, a server other than Linux), redit opens the files there and names the computer: 'Opened hosts in Notepad++ on laptop.'; REDIT_CHOOSE_COMPUTER=ask on the server asks even for one (owner, 2026-12-20, 'both with a configuration option'). Fixed: a Choice carries its socket, and ConnectTo dials exactly that socket and counts as proven, so the same computer name in both socket folders (listed twice) can no longer make ConnectTo return Choices, which would have reached raw.Close on a nil connection and panicked (TestEditChoosesSameName). The handshakes run at the same time (shakeAll), so a silent socket, such as a sleeping laptop's, delays no other and does not use up another helper's ten seconds to be greeted (TestConnectHandshakesTogether: two silent sockets before an answering one take less than two handshake times; a timing test on real sockets, since only time tells the orders apart). Connection has Computer and Proven; ConnectOptions has Handshake, Mine and AskForOne; output.Opened takes the computer, '' for none; ChooseComputer has its own first line for a single computer. Also: core.IsAncestor with its test in core; TestPeerPID in peer_linux_test.go; serveSocket (was listenOnce); keyFor everywhere; output.numbered shared with ChooseEditor; a signal at the question (no helper gets an open); ChoiceOf takes number pad digits in application keypad mode, and Ctrl+C and an arrow are pinned; ConnectTo's removals are said. In the session tests every socket counts as this connection's by default (newEditTest), as a plain session's one socket is; tests of other computers set Editor.mine. Docs: decision 0003 Update 2026-12-20, docs/research/ssh-socket-forwarding.md Update 2026-12-20 (tested in WSL; privilege separation, tmux and hidepid untested), PROTOCOL (redit may close after ready without sending anything), SETTINGS (REDIT_CHOOSE_COMPUTER), DESIGN, CHANGELOG.

Second review: no blockers or bugs. Fixed: the Opened line with a computer and the one-computer question are pinned in the output test; the one-computer question names the computer and says 'Press 1 to open the files there, or C to cancel.'; REDIT_CHOOSE_COMPUTER is read by askForOne, which takes ask in any case and says another value as a problem (output.UnknownChooseSetting) and goes on as if unset (TestAskForOne); PROTOCOL says redit closes every connection that passed and connects again to the one chosen; SETTINGS says what another value does. The owner's choice became acceptance criterion 3, tested by TestEditUnprovenComputer and the output test.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
When several computers' redit-local could answer, redit uses the socket of the SSH connection it runs in: the one whose listening sshd is its ancestor (SO_PEERCRED and /proc), and only that one, falling back to a terminal editor rather than open files on another computer when its helper is not running. Where it cannot tell, as inside tmux, it greets every helper at the same time; with one answering it opens the files and names that computer ('Opened hosts in Notepad++ on laptop.'), with several it asks which one, each on its own line with its number, and REDIT_CHOOSE_COMPUTER=ask makes it ask even for one. The end-to-end test confirms the check through a real sshd with a decoy helper. To try: with redit-local running on two computers connected to the same server, run redit from each and hear the file open where you typed; inside tmux, hear it named or asked.
<!-- SECTION:FINAL_SUMMARY:END -->
