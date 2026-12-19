---
paths:
  - 'backlog/**'
---

# Backlog

- Change tasks only through `scripts/backlog` with `--plain`. Direct edits to `backlog/` are not allowed, except `backlog/config.yml` (the guard's PreToolUse hook blocks the rest).
- Milestones are phases, parent tasks are epics, subtasks are work items, drafts are ideas.
- Task titles say the outcome in a few words. Descriptions say what and why in complete sentences.
- Acceptance criteria are single, checkable sentences.
- Notes are plain, complete sentences: what was decided, what surprised you, what was tested and what happened.
- The Definition of Done is ticked item by item when finishing, or the notes say why an item does not apply. Backlog.md 1.57.4 lets a task reach Done with unchecked criteria, so check them yourself.
