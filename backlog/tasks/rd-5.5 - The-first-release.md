---
id: RD-5.5
title: The first release
status: Done
assignee:
  - '@claude'
created_date: '2026-12-22T20:45:38Z'
updated_date: '2026-12-25T17:37:30Z'
labels: []
dependencies: []
parent_task_id: RD-5
ordinal: 77000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Tag v0.1.0 with the owner's go-ahead, check the release's files and checksums, install from it on this PC as the README says, and move CHANGELOG's Unreleased to the version.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 v0.1.0 is published, its checksums match, and the README's steps install it.
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Every acceptance criterion has an automated test, or the notes say why it cannot have one and record the manual check.
- [x] #2 go run ./internal/dev verify passes: modules, format, lint for every OS, builds for every target, tests with coverage, race detector, dead code and vulnerabilities.
- [x] #3 Every doc the change affects is updated in the same task: README, CLAUDE.md, .claude/rules, docs/DESIGN.md, decision records, command help and messages. The notes name what was updated, or say that nothing was affected.
- [x] #4 Everything redit prints is plain text a screen reader reads cleanly: a status word first, no tables, box drawing, emoji or redrawn lines, and the exact wording is pinned by tests.
- [ ] #5 No file is written unless the user applied and the content differs. A cancelled or failed session leaves the file untouched and keeps the user's edited copy.
- [x] #6 Findings from the code reviewer are resolved.
- [x] #7 CHANGELOG.md is updated if the change is visible to users.
<!-- DOD:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Owner's go-ahead 2026-12-25; name redit-local settled. 2. Rewrite CHANGELOG's Unreleased as [0.1.0] - 2026-12-25, a list of what the release does rather than the development log; README status; DESIGN's Not decided yet. 3. Commit, push, wait for CI. 4. Tag v0.1.0 and push the tag; watch release.yml. 5. Check the release's files, SHA256SUMS and versions; run install.sh against it in WSL with a temporary HOME. 6. Close RD-5.5 and RD-5.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
From RD-5.2's review: if the release workflow fails after gh release create made the release, as on a failed upload, a rerun fails because the release exists; delete that release first (gh release delete TAG), or delete the tag and push it again. Record what was done in this task.

From RD-5.3's reviews, the owner's manual checks after this release: run the README's install commands on Windows and on a Mac, then redit-local version; on a Mac, run a program downloaded with a browser from Terminal and note what macOS says and whether Open Anyway appears; on an Ubuntu desktop, log out and in after the first install and check that a new terminal finds redit-local; on Windows PowerShell 5.1, check that a new window from the Start menu finds redit-local. Record the results in docs/research/unsigned-downloads.md.

2026-12-22: main passed CI on all three systems at 4989c20 (run 51175419613; later commits changed only docs). Asked the owner whether to publish v0.1.0; the owner said not yet. Nothing tagged.

2026-12-25, from RD-5.7: the README now installs with one line per system, from the install scripts the release publishes. After the release, check: the PowerShell line in Windows PowerShell 5.1 and in PowerShell 7, then redit-local version, and that a new window opened from the Start menu finds redit-local; the sh line on a Mac (note whether it used sha256sum or shasum and what it said about PATH) and on an Ubuntu desktop, following its PATH advice and logging out and in. Record the results in docs/research/unsigned-downloads.md.

2026-12-25: the owner gave the go-ahead to publish the first release and settled the name redit-local.

2026-12-25, at the owner's request before the release: removed personal details from the files. The owner's server's host name and this PC's name were in eight tasks' notes, rewritten through scripts/backlog as SERVER and COMPUTER, and the owner's user name was in 22 test files, two research docs and those notes, now bob, which keeps every path's length. CLAUDE.md now states the rule for every file, note, commit message and test. At the owner's choice, git history was then rewritten with git fast-export and fast-import, so no commit holds them either: 219 commits, the same final tree, and main force-pushed before the tag. Commits keep their author, with GitHub's no-reply address. GitHub still keeps read-only refs for the three closed Dependabot pull requests, which point at old commits; only GitHub Support can remove them.

2026-12-25: tagged v0.1.0 at d6805e4 on the rewritten history and pushed the tag. release.yml run 51816597451 published https://github.com/orderofdan/redit/releases/tag/v0.1.0 at 17:36 UTC, after its macOS job was cancelled twice for lack of Apple Silicon runners and passed on the third rerun; nothing failed. Checked here: every program matches SHA256SUMS (sha256sum -c), the Windows amd64 build and the Linux amd64 build installed by the script both say 'Version: redit-local 0.1.0, commit d6805e4df715.', no program holds this PC's name, the server's host name, the owner's email or home paths, and the real line, curl -fsSL https://github.com/orderofdan/redit/releases/latest/download/install.sh | sh, installed it in WSL into a temporary HOME and gave the PATH advice for Linux. Not run here: the PowerShell line, which would change this PC's PATH and install outside the repo, and the Mac and Ubuntu desktop checks; they are the owner's, as the notes above list. DoD 1: the criterion was checked by hand as recorded here, since a release cannot be tested before it exists; release.yml's own checks and TestReleaseWorkflow cover the workflow. DoD 5 does not apply: nothing here writes a server file. Docs: CHANGELOG (0.1.0), README status, DESIGN (opening, M4, Not decided yet removed), CLAUDE.md (status, privacy rule).
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
redit 0.1.0, the first release, is published on GitHub with redit-local for Windows, macOS and Linux on x86_64 and arm64, SHA256SUMS and the install scripts. Before it, at the owner's request, personal details were removed from every file and task note and from the whole git history, which was rewritten and force-pushed. The owner's checks: run the PowerShell install line on Windows and the sh line on a Mac, then redit-local version, as the notes above list.
<!-- SECTION:FINAL_SUMMARY:END -->
