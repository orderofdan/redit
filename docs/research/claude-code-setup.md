# Claude Code hooks, rules, skills and agents for redit

Researched 2026-12-18 on the owner's Windows 11 PC, with Claude Code 2.1.353 and Git for Windows 2.55.0. Sources are the Claude Code documentation pages named in each section, read through a documentation agent. The model setup is the owner's melospeak repo, with vmkit and open-chat for comparison.

## Answer

- Hooks run through Git Bash on Windows and `sh` on macOS and Linux, unless a hook sets `"shell": "powershell"`. With Git Bash installed, the default is bash. redit's hooks are therefore written as one Go program, called from a short bash command that first changes to `$CLAUDE_PROJECT_DIR`, because the docs do not say how a relative command path resolves.
- A PreToolUse hook blocks a tool call by printing a JSON decision with `permissionDecision` set to `deny`, or by exiting with code 2. Any other non-zero exit, a crash or a timeout lets the call go ahead unless the hook sets `"onFailure": "block"`, which needs Claude Code 2.1.295 or later. redit's guard sets it, so the guard fails closed.
- A Stop hook keeps Claude working by exiting with code 2, with the reason on stderr, or by printing `{"decision": "block", "reason": "..."}`. Claude Code stops honouring this after 8 continuations in a row. `onFailure` has no effect on Stop hooks.
- SessionStart stdout on exit 0 is added to Claude's context before the first prompt.
- The file-editing tools are `Edit`, `Write` and `NotebookEdit`. `MultiEdit` is legacy and is left out. Matchers that contain characters other than letters, digits, `_`, `-`, spaces, `,` and `|` are unanchored JavaScript regular expressions, so redit's matchers are anchored: `^(Edit|Write|NotebookEdit)$`.
- `.claude/rules/*.md` with a `paths:` list in front matter load only when Claude reads or edits matching files. Rules without `paths` load at the start, like CLAUDE.md. A rule whose front matter does not parse loads always.
- CLAUDE.md should stay under 200 lines. Instructions for one part of the code go in path-scoped rules.

## Hook input and output

Source: [hooks reference](https://code.claude.com/docs/en/hooks).

Every hook receives JSON on stdin with `session_id`, `transcript_path`, `cwd`, `permission_mode` and `hook_event_name`. PreToolUse adds `tool_name`, `tool_input` and `tool_use_id`; for `Write`, `Edit` and `Read`, `tool_input.file_path` is always absolute. PostToolUse adds `tool_response`. Stop adds `stop_hook_active`, which is true when Claude is already continuing because of a Stop hook. SessionStart adds `source`, which is one of `startup`, `resume`, `clear`, `compact` or `fork`.

Exit code 0 means success: Claude Code applies any JSON the hook printed, and Claude never sees stderr. Exit code 2 is a blocking error: stderr goes to Claude, a PreToolUse call is blocked, a PostToolUse result is reported (the tool already ran), and a Stop is prevented. On SessionStart, exit code 2 shows stderr to the user only. Any other exit code is a non-blocking error, shown to the user.

The PreToolUse decision is printed as `{"hookSpecificOutput": {"hookEventName": "PreToolUse", "permissionDecision": "deny", "permissionDecisionReason": "..."}}`. The reason for a deny is shown to Claude. When several hooks decide, deny wins over defer, ask and allow.

A command hook may run for 600 seconds by default. The `timeout` field is in seconds. When a hook fails or times out, the action goes ahead on most events; `"onFailure": "block"` reverses that for PreToolUse.

## Windows

Sources: [hooks reference](https://code.claude.com/docs/en/hooks) and [tools reference](https://code.claude.com/docs/en/tools-reference).

The hook field `shell` accepts `bash` or `powershell`. The docs say bash "runs the command in Git Bash on Windows and in `sh` on macOS and Linux." `${CLAUDE_PROJECT_DIR}` is the directory the session started in. The docs advise wrapping each placeholder in double quotes in shell form. The docs do not say whether the value on Windows is written as `C:\...` or `/c/...`; Git Bash accepts both in a `cd` command, so redit's hooks only ever pass it to `cd`. The variable is not set in the Bash tool's own environment, only in hooks (checked on this PC).

Permission rules for paths on Windows use the Git Bash form: `C:\Users\alice` becomes `/c/Users/alice`. This PC also exposes a PowerShell tool. Its permission rules have the same shape as Bash rules, for example `PowerShell(go test *)`.

## Rules, skills and agents

Sources: [memory](https://code.claude.com/docs/en/memory), [skills](https://code.claude.com/docs/en/skills), [subagents](https://code.claude.com/docs/en/sub-agents).

Path-scoped rules take front matter of the form `paths:` followed by a YAML list of globs, or a comma-separated string. Subfolders of `.claude/rules/` are scanned too. CLAUDE.md can import files with `@path`, but imports do not save context, so redit does not use them. `CLAUDE.local.md` holds private preferences and is ignored by git.

Skills live in `.claude/skills/<name>/SKILL.md`. The useful front matter fields are `name`, `description`, `argument-hint` and `allowed-tools`. `$ARGUMENTS` is replaced with everything passed to the skill.

Agents live in `.claude/agents/<name>.md` and need `name` and `description`. `tools` limits the agent's tools; a reviewer gets `Read, Grep, Glob` only. `model: inherit` uses the session's model.

## Permissions

Source: [permissions](https://code.claude.com/docs/en/permissions).

Rules are checked in the order deny, ask, allow, and the first match decides. `Bash(go test *)` matches `go test ./...` and also a bare `go test`; the space before `*` is required. In a compound command, every part must be allowed.

## Not tested

- The form of `CLAUDE_PROJECT_DIR` inside a hook on Windows. The first hook task checks it.
- Whether a `.sh` file with CRLF line endings breaks a hook. redit's `.gitattributes` forces LF, so it does not arise.
- How a relative `command` path resolves. redit avoids relying on it.

## Update 2026-12-18, what the hooks showed in use

Observed with Claude Code on this PC while adding the guard (RD-1.3):

- Hook commands of the form `sh "$CLAUDE_PROJECT_DIR/.claude/hooks/guard" pre-tool` ran through Git Bash, and the variable gave a path the script could use. Its exact form (`D:\...` or `/d/...`) was not printed; the script only passes it to `dirname` and `cd`.
- Claude Code applied a new `hooks` section in `.claude/settings.json` as soon as the file was saved, in the running session, without a restart.
- A PreToolUse hook that exited 1 with `"onFailure": "block"` blocked the call, and Claude saw "hook error ... failed; blocking because onFailure is "block"". Since the hook covered Edit and Write too, every later tool call was blocked until the Stop hook ran.
- The anchored matcher `^(Bash|PowerShell|Edit|Write|NotebookEdit)$` matched the Bash, PowerShell, Edit and Write tools. A denial reached Claude as "PreToolUse:PowerShell hook error: Blocked: ...".
- A PostToolUse answer of `{"decision":"block","reason":"..."}` showed the reason to Claude as a blocking error after the edit, and Claude Code also reported that the hook had changed the file (the formatter).
- The Answer section's plan of a bash command that first changes to `$CLAUDE_PROJECT_DIR` changed: the command runs `sh` on the script by its full path, and the script changes to the repo's root itself, from its own location.
- The first item under Not tested, the exact form of `CLAUDE_PROJECT_DIR` on Windows, is still open.
- To get out of a guard that blocks every call: the settings reference lists `disableAllHooks`, "Turn off hooks, a custom status line, and a custom `@` file suggestion command at once", usable in any settings file, including `.claude/settings.local.json` ([settings reference](https://code.claude.com/docs/en/settings-reference.md), [hooks](https://code.claude.com/docs/en/hooks.md)). Claude Code "watches your settings files and reloads them when they change", hooks included ([settings](https://code.claude.com/docs/en/settings.md#when-edits-take-effect)). `/hooks` is a read-only browser and cannot turn hooks off. Read through a documentation agent; not tried here.
