---
name: finish-task
description: Close out a Backlog.md task in redit - verify, review, update every affected doc, tick criteria and every Definition of Done item, changelog and decisions, commit. Use when the work for a task is believed complete.
argument-hint: '[task-id]'
---

Finish task $ARGUMENTS. Stop and report at the first step that fails; fix it, then restart from step 1.

1. `scripts/backlog task $ARGUMENTS --plain`. Re-read the description, the acceptance criteria and the Definition of Done.
2. `go run ./internal/dev verify`. It must pass. If the change touches `internal/remote`, `internal/local` or the protocol, the end-to-end tests must have run, not been skipped; on this PC they run in WSL. If the dev program does not exist yet (before RD-1.2), run `go vet ./...` and `go test ./...` when there is Go code, and say so in the notes.
3. Docs. List every doc the change affects and update each one now: README.md, CLAUDE.md, `.claude/rules/`, `docs/DESIGN.md`, `docs/SETTINGS.md`, decision records (a dated Update section, never a silent rewrite), command help and the messages redit prints. Search for the names, commands and settings the change touched (`grep -rn`) to find mentions that are now wrong. Write in the notes what was updated, or that nothing was affected.
4. Review. Save the change for the reviewer: `mkdir -p .claude/state && { git status --short; git diff HEAD; } > .claude/state/review.diff`, and add untracked files' paths and the task's text to the prompt. Run the `code-reviewer` agent on it. Fix every blocker, bug and should-fix. Record any finding you deliberately skip, with the reason, in the task notes.
5. Acceptance criteria: tick each one that is met and tested, `scripts/backlog task edit $ARGUMENTS --check-ac <n>`. If one cannot be met, leave it unticked and say why in the notes. Backlog.md 1.57.4 does not stop Done with unticked criteria, so do not move on until each one is ticked or explained.
6. Definition of Done: go through every item in order. Tick it with `--check-dod <n>` when it is met. When it is not met or does not apply, leave it unticked and add one plain sentence per item to the notes saying which item and why. No item is left without either a tick or a sentence.
7. If people using redit would notice the change, add one sentence under `## [Unreleased]` in `CHANGELOG.md`, written for them.
8. If a choice with real alternatives was made, add a decision record in `docs/decisions/`, or a dated Update section to the one it changes.
9. `scripts/backlog task edit $ARGUMENTS --final-summary "<what changed, how to try it, what still needs testing by the owner>" -s Done`. If this was the last open subtask, finish the parent too.
10. Commit with a Conventional Commits message (`feat:`, `fix:`, `docs:`, `chore:`, `test:`, `refactor:`) that names the task ID, in plain complete sentences. Push only if the owner has agreed to pushes for this repo (CLAUDE.md, Commands).
11. Tell the owner in two or three plain sentences what is done and what they need to try, with the exact commands. No tables.
