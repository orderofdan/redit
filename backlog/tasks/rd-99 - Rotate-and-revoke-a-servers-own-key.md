---
id: RD-99
title: Rotate and revoke a server's own key
status: Done
assignee:
  - '@claude'
created_date: '2026-12-24T08:17:32Z'
updated_date: '2026-12-25T01:19:33Z'
labels: []
dependencies: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From RD-67's review. setup always reuses the key this computer keeps for a host, and older kept keys for the same host stay valid in the helper, so replacing or removing one server's key meant deleting files in servers/ by hand. The owner chose (2026-12-24) a command: redit-local servers lists the servers whose keys are kept, and redit-local servers remove HOST removes one server's keys after asking; setup run afterwards gives the server a new key, which is how a key is replaced.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 redit-local servers lists each server whose own key this computer keeps, by the name setup was given, with when it was kept, and says which keys it cannot use.
- [x] #2 redit-local servers remove HOST asks, then deletes every key kept for HOST in any letter case, so the helper opens nothing for that server's key from then on; it changes nothing when the user does not agree, stops, or no key is kept for HOST.
- [x] #3 Running redit-local setup HOST after the removal gives the server a new key and replaces its old one there, as setup does for a server it has no key for.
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
1. output: Servers list lines, ChangeRemoveServerKey, ServerKeyRemoved, ServerKeyNotKept, ServerKeyNotRemoved, ServersUsage, ServersNotRead; share the nothing-removed and stopped lines with sessions.
2. local: serverKeys(folder) lists kept key files grouped by host, any letter case; a servers command lists them and removes one host's files after asking, sharing sessions' question code.
3. main.go: the servers command; LocalUsage names it.
4. Tests: listing (none, several, an unusable key, two keys for one host in two cases), remove (agreed, declined, stopped, unknown host, a failing removal), the helper refusing a removed key, usage.
5. Docs: README, DESIGN, SECURITY, CLAUDE.md command list if any, CHANGELOG.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
From the fifth outside review (3.4): two setup runs for the same host at once can both find no kept key and each make one, and both files stay. Serializing setup per host, or keeping only the key the server holds once setup ends, belongs with this draft.

2026-12-24: the owner chose a servers command over a setup option or a question at every setup. redit-local servers lists the servers whose keys are kept, grouped by name in any letter case, with the oldest key's time (the file's modification time, as the file is written once) and the keys others can read; redit-local servers remove HOST asks, as sessions remove does, and deletes every kept key for HOST, so the helper, which reads the key file at each handshake, refuses that server at once. Replacing a key is removing it and running setup again, which makes a new key when none is kept and offers to replace the server's old one, as before. findServerKey now builds on keptKeys, which both use; the question code moved into an embedded asker that sessions and servers share, and the lines NothingRemoved, RemoveStopped and FolderNotListed are shared under new names. Main dispatches the commands that read their own arguments through a map, which keeps its cognitive complexity within the limit. No new dependency. Docs updated: README (step 3), SECURITY.md (how to cut a server off and replace its key), docs/DESIGN.md (the command list and setup's kept key), CHANGELOG.md, and the usage line. Tests: TestServersList, TestServersRemove (agreed, declined, stopped), TestServersProblems, TestServersRemoveCutsOff (the helper refuses the removed key and setup then gives a new one), TestServersCommand, and the pinned lines in internal/output.

Review (code-reviewer) found no blocker. Fixed: a key file gone between listing and reading its time is skipped, so no date of year 1 is said; a partial removal says how many keys were removed, and for each key left whether the server can still open files with it (ServerPartlyRemoved, ServerKeyNotRemoved); the list names each key others can read with a Skipped line and Delete FILE, as setup does; the lines say remove throughout; a server is shown by the name its newest key was kept with; setup's replace-key line now mentions a key removed with redit-local servers remove; the asker moved beside answerReader with newAsker, and the tests share askerFor; TestSetupAfterServersRemove runs setup after the removal and checks the replace question and the install of the new key; TestFolderNotListed covers servers too; decision 0017 has an Update section for RD-99; DESIGN's setup sentence was split, and an older garbled parenthesis there, from RD-95, was fixed. The concurrent-setup note from review 3.4 moved to a new draft, since this task does not change it; servers shows and removes the duplicate keys it leaves. Docs also updated: docs/decisions/0017-a-key-for-each-server.md. Manual check for the owner: redit-local servers, then redit-local servers remove HOST for a server and n at the question, then y, then an edit from that server, which falls back to a terminal editor, then redit-local setup HOST, which offers to replace the key, and an edit that opens again.

Correction to the manual check above: after the removal, an edit from that server ends with redit's wrong-key problem, which says to run setup for that server again, rather than a fallback.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
redit-local servers lists the servers whose own keys this computer keeps, each by name with the date its oldest key was kept, and names each kept key other users can read with what to do. redit-local servers remove HOST asks, then removes every key kept for HOST in any letter case; the helper refuses that server from its next connection, and redit-local setup HOST afterwards gives it a new key and offers to replace the old one on the server. To try: redit-local servers, then redit-local servers remove HOST, answer n, then y; an edit from that server then ends with the wrong-key problem, and redit-local setup HOST sets it up again with a new key. Needs the owner's hands-on check on a real server.
<!-- SECTION:FINAL_SUMMARY:END -->
