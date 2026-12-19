package main

import (
	"context"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// The PreToolUse checks are there to catch mistakes, not to stop someone
// determined: a command is read word by word, without a real shell parser.

// preTool denies a tool call that skips git hooks or writes to backlog/ directly.
func preTool(_ context.Context, e *env) error {
	in, err := readHookInput(e)
	if err != nil {
		return err
	}
	root, err := workingFolder()
	if err != nil {
		return err
	}
	if reason := denyReason(root, in); reason != "" {
		deny(e, reason)
	}
	return nil
}

func denyReason(root string, in hookInput) string {
	switch in.ToolName {
	case "Edit", "Write", "NotebookEdit":
		file := in.ToolInput.FilePath
		if file == "" {
			file = in.ToolInput.NotebookPath
		}
		if inBacklog(root, file) {
			return msgBacklogDenied
		}
	case "Bash", "PowerShell":
		return commandDenyReason(root, in.ToolInput.Command)
	}
	return ""
}

// The patterns that read a command: commandSeparators split it into the
// commands it chains; quoted matches quoted strings, such as commit messages,
// which are text rather than options; heredocStart matches the start of a
// here-document and its end word; redirectTarget matches the file after > or
// >>, but not >&1; pathSeparators split text into words that may be paths,
// also inside quotes.
var (
	commandSeparators = regexp.MustCompile(`[;&|\n]+`)
	quoted            = regexp.MustCompile(`"[^"]*"|'[^']*'`)
	heredocStart      = regexp.MustCompile(`<<-?\s*['"]?([A-Za-z_][A-Za-z0-9_]*)['"]?`)
	redirectTarget    = regexp.MustCompile(`>>?\s*([^\s;&|<>]+)`)
	pathSeparators    = regexp.MustCompile(`[\s'"()<>=,]+`)
)

// commandDenyReason checks each command a command line chains. Text in
// here-documents and quotes is blanked out first, keeping its length, so a
// commit message or task note that holds a ; or a newline is not split into
// commands. The original text of each command is kept for finding paths,
// which may be quoted.
func commandDenyReason(root, command string) string {
	bare := quoted.ReplaceAllStringFunc(blankHeredocs(command), blank)
	start := 0
	ends := append(commandSeparators.FindAllStringIndex(bare, -1), []int{len(bare), len(bare)})
	for _, sep := range ends {
		if reason := segmentDenyReason(
			root,
			command[start:sep[0]],
			bare[start:sep[0]],
		); reason != "" {
			return reason
		}
		start = sep[1]
	}
	return ""
}

func blank(s string) string {
	return strings.Repeat(" ", len(s))
}

// blankHeredocs blanks out the bodies of here-documents, end word included.
func blankHeredocs(command string) string {
	out := []byte(command)
	for _, m := range heredocStart.FindAllStringSubmatchIndex(command, -1) {
		lineEnd := strings.IndexByte(command[m[1]:], '\n')
		if lineEnd < 0 {
			continue
		}
		start := m[1] + lineEnd + 1
		end := heredocEnd(command, start, command[m[2]:m[3]])
		copy(out[start:end], blank(command[start:end]))
	}
	return string(out)
}

// heredocEnd finds where the line holding only the end word ends, or the end
// of the command.
func heredocEnd(command string, start int, word string) int {
	for pos := start; pos < len(command); {
		line, _, found := strings.Cut(command[pos:], "\n")
		if strings.TrimSpace(line) == word || !found {
			return pos + len(line)
		}
		pos += len(line) + 1
	}
	return len(command)
}

func segmentDenyReason(root, segment, bare string) string {
	words := strings.Fields(strings.ToLower(bare))
	if skipsHooks(words) {
		return msgHooksDenied
	}
	if writesBacklog(root, segment, bare, words) {
		return msgBacklogDenied
	}
	return ""
}

// programName is a command's program without its folder or .exe, so
// /usr/bin/git and git.exe are both git.
func programName(word string) string {
	return strings.TrimSuffix(path.Base(strings.ReplaceAll(word, `\`, "/")), ".exe")
}

// skipsHooks finds git commands with --no-verify, git commit -n, and git
// commands that change core.hooksPath. Reading it with git config is fine.
func skipsHooks(words []string) bool {
	git := slices.IndexFunc(words, func(w string) bool { return programName(w) == "git" })
	if git < 0 {
		return false
	}
	words = words[git+1:]
	for i, w := range words {
		switch {
		case w == "--no-verify":
			return true
		case strings.Contains(w, "core.hookspath") && !configRead(words):
			return true
		case w == "commit" && commitSkipsHooks(words[i+1:]):
			return true
		}
	}
	return false
}

// configRead says whether git's arguments only read a setting: git config
// --get KEY, git config get KEY, or git config KEY.
func configRead(args []string) bool {
	if len(args) < 2 || args[0] != "config" {
		return false
	}
	return slices.Contains(args, "--get") || args[1] == "get" || len(args) == 2
}

// commitSkipsHooks finds -n among git commit's short options, alone or joined
// with others as in -an. The -u option takes its value joined, as in -uno, so
// it is left out.
func commitSkipsHooks(args []string) bool {
	for _, a := range args {
		if a == "--" {
			return false
		}
		short := len(a) > 1 && a[0] == '-' && a[1] != '-' && a[1] != 'u'
		if short && strings.Contains(a, "n") {
			return true
		}
	}
	return false
}

// backlogWriters are programs and PowerShell commands that change files.
var backlogWriters = []string{
	"tee", "mv", "cp", "rm", "rmdir", "touch", "truncate", "dd", "ln", "install",
	"python", "python3", "py", "perl", "ruby", "node", "restore", "checkout",
	"set-content", "add-content", "out-file", "clear-content", "remove-item",
	"move-item", "copy-item", "new-item", "rename-item", "del", "move", "copy", "ren",
}

// writesBacklog finds a redirect into backlog/, or a program that changes files
// in a command that names a file in backlog/. Commands of scripts/backlog pass,
// since it is the way to change tasks.
func writesBacklog(root, segment, bare string, words []string) bool {
	if len(words) > 0 && strings.HasSuffix(words[0], "scripts/backlog") {
		return false
	}
	for _, m := range redirectTarget.FindAllStringSubmatch(bare, -1) {
		if inBacklog(root, m[1]) {
			return true
		}
	}
	if !slices.ContainsFunc(words, isBacklogWriter) && !sedInPlace(words) {
		return false
	}
	return slices.ContainsFunc(pathSeparators.Split(segment, -1), func(w string) bool {
		return inBacklog(root, w)
	})
}

func isBacklogWriter(word string) bool {
	return slices.Contains(backlogWriters, programName(word))
}

func sedInPlace(words []string) bool {
	return slices.Contains(words, "sed") && slices.ContainsFunc(words, func(w string) bool {
		return strings.HasPrefix(w, "-i") || w == "--in-place"
	})
}

// inBacklog says whether a path, absolute or relative to the repo's root, is a
// task file in backlog/. Backslashes count as separators on every system,
// because a PowerShell command may use them wherever Claude Code runs.
func inBacklog(root, file string) bool {
	if file == "" {
		return false
	}
	file = filepath.FromSlash(nativePath(strings.ReplaceAll(file, `\`, "/")))
	if !filepath.IsAbs(file) {
		file = filepath.Join(root, file)
	}
	rel, err := filepath.Rel(root, file)
	if err != nil {
		return false
	}
	return isTask(strings.ToLower(filepath.ToSlash(rel)))
}
