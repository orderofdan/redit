package main

import (
	"context"
	"errors"
	"regexp"
	"strings"
)

// wslScript fetches the Linux Go into .tools/wsl, and Ubuntu's sshd into
// .tools/wsl/openssh for the end-to-end tests, and runs go test with that Go
// and REDIT_TEST_SSHD set.
const wslScript = "scripts/wsl-test"

// toolchains are the forms of go.mod's toolchain line the script accepts; the
// version becomes part of a folder it deletes and of a URL.
var toolchains = regexp.MustCompile(`^go\d+(\.\d+)*((rc|beta)\d+)?$`)

// runWSL runs the tests in WSL with the Go release go.mod names, on Windows
// only: Linux behaviour, such as the terminal prompt, is then tested before a
// push. The tests always run with -race and -count=1, then with the arguments
// given, or with every package when there are none.
func runWSL(ctx context.Context, args []string, e *env) bool {
	if !wslAvailable {
		e.out.line(msgNoWSL)
		return false
	}
	if _, err := e.r.lookPath("wsl.exe"); err != nil {
		e.out.line(msgWSLMissing)
		return false
	}
	if err := wslTest(ctx, args, e); err != nil {
		sayFailed(e, "the tests in WSL", err)
		return false
	}
	e.out.line(msgPassed("the tests in WSL"))
	return true
}

func wslTest(ctx context.Context, args []string, e *env) error {
	mod, err := readModFile(ctx, e.r, "go.mod")
	if err != nil {
		return err
	}
	if !toolchains.MatchString(mod.Toolchain) {
		return errors.New(msgBadToolchain(mod.Toolchain))
	}
	root, err := workingFolder()
	if err != nil {
		return err
	}
	if len(args) == 0 {
		args = []string{"./..."}
	}
	e.out.line(msgTestingInWSL(mod.Toolchain))
	wsl := []string{
		"wsl.exe",
		"--cd",
		root,
		"--exec",
		"sh",
		wslScript,
		mod.Toolchain,
		"-race",
		"-count=1",
	}
	// WSL_UTF8 makes wsl.exe write its own messages in UTF-8, not UTF-16.
	out, err := e.r.run(ctx, command{args: append(wsl, args...), env: []string{"WSL_UTF8=1"}})
	if text := strings.TrimSpace(string(out)); text != "" && err == nil {
		e.out.line(text)
	}
	return err
}
