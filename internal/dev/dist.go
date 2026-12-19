package main

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/orderofdan/redit/internal/core"
)

// embedDir is where dist puts redit for Linux, for redit-local to embed
// (decision 0009). Git ignores the programs; a README there keeps the folder.
const embedDir = "internal/local/dist"

// runDist builds redit-local with redit for Linux inside it, for this computer
// or for the GOOS/GOARCH given, such as darwin/arm64. The target is an
// argument rather than the environment, because go run would build the dev
// program itself for that system.
func runDist(ctx context.Context, args []string, e *env) bool {
	goos, goarch, ok := "", "", true
	if len(args) == 1 {
		goos, goarch, ok = strings.Cut(args[0], "/")
	}
	if len(args) > 1 || !ok || len(args) == 1 && (goos == "" || goarch == "") {
		e.out.line(msgUsage)
		return false
	}
	return dist(ctx, e, embedDir, goos, goarch)
}

// dist builds redit for each Linux processor into dir, then redit-local, which
// embeds them, into dist/. The programs are removed from dir before and after,
// so no other build of redit-local embeds a redit older than its own code.
func dist(ctx context.Context, e *env, dir, goos, goarch string) bool {
	if err := removePrograms(dir); err != nil {
		sayFailed(e, "the build", err)
		return false
	}
	defer func() {
		if err := removePrograms(dir); err != nil {
			sayFailed(e, "removing the built redit", err)
		}
	}()
	if err := runAll(ctx, e.r, distCommands(dir, goos, goarch)); err != nil {
		sayFailed(e, "the build", err)
		return false
	}
	e.out.line(msgDistDone)
	return true
}

// distCommands are the builds: redit for each Linux processor at the oldest
// level of that processor, so it runs on every server of that kind, then
// redit-local. GOFLAGS is emptied, so no flag from the environment, such as the
// e2e build tag of the end-to-end tests' redit, reaches a release.
func distCommands(dir, goos, goarch string) []command {
	cmds := make([]command, 0, len(core.LinuxArchitectures)+1)
	for _, arch := range core.LinuxArchitectures {
		cmds = append(cmds, command{
			args: []string{
				"go", "build", "-trimpath", "-ldflags=-s -w",
				"-o", filepath.Join(dir, core.ReditProgram(arch)), "./cmd/redit",
			},
			env: []string{
				"GOFLAGS=",
				"CGO_ENABLED=0",
				"GOOS=linux",
				"GOARCH=" + arch,
				"GOAMD64=v1",
				"GOARM64=v8.0",
			},
		})
	}
	local := command{
		args: []string{
			"go",
			"build",
			"-trimpath",
			"-ldflags=-s -w",
			"-o",
			"dist/",
			"./cmd/redit-local",
		},
		env: []string{"GOFLAGS=", "CGO_ENABLED=0"},
	}
	if goos != "" {
		name := "redit-local-" + goos + "-" + goarch
		if goos == "windows" {
			name += ".exe"
		}
		local.args[5] = filepath.Join("dist", name)
		local.env = append(local.env, "GOOS="+goos, "GOARCH="+goarch)
	}
	return append(cmds, local)
}

// removePrograms deletes the redit programs dist builds into dir.
func removePrograms(dir string) error {
	for _, arch := range core.LinuxArchitectures {
		if err := os.Remove(
			filepath.Join(dir, core.ReditProgram(arch)),
		); err != nil &&
			!errors.Is(err, fs.ErrNotExist) {
			return err //nolint:wrapcheck // the error names the file.
		}
	}
	return nil
}
