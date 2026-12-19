---
name: research
description: Research a technical question for redit instead of guessing, and save the findings in docs/research. Use whenever unsure about OpenSSH, sudo or another program that calls an editor, a local editor's command line, Go or a Go tool, a screen reader, or best practice.
argument-hint: '[topic]'
---

Research: $ARGUMENTS

1. Check `docs/research/` and `docs/decisions/` first. If a doc already answers it and is recent enough, use it and stop.
2. Prefer primary sources: OpenSSH's man pages and source (openssh-portable), sudo's manual and source (and sudo-rs for Ubuntu 26.04), the man pages and source of the program in question, Go's documentation, release notes and source, pkg.go.dev, golangci-lint's docs, Microsoft and Apple documentation, editors' own command-line documentation, NV Access and AppleVis for screen readers. Research the versions installed here (`go version`, `ssh -V`, and in WSL the package versions) and the versions the supported distributions ship.
3. Verify by running things where possible: a scratch program in the session's scratch folder, WSL Ubuntu for Linux and sudo behaviour on scratch files, or an unprivileged sshd on localhost. Never connect to the owner's servers, change SSH or sudo configuration, run sudo on the owner's machines, or open an editor window. Mark anything you could not confirm as unverified.
4. Write or update `docs/research/<topic-kebab-case>.md` following `.claude/rules/docs.md`: date, machine and versions, the answer first, details, source links inline, and what was not tested.
5. If the finding changes a rule, the design or a decision, update `.claude/rules/`, CLAUDE.md, `docs/DESIGN.md` or the decision record (with a dated Update section), and say so.
6. Note the research doc in the active Backlog.md task (`--append-notes`).
