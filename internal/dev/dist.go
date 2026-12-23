package main

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/orderofdan/redit/internal/core"
)

// embedDir is where dist puts redit for the servers, for redit-local to embed
// (decision 0009). Git ignores the programs; a README there keeps the folder.
const embedDir = "internal/local/dist"

// distDir is where dist puts redit-local; git ignores it.
const distDir = "dist"

// target is a system and processor redit-local is built for; the zero
// target is this computer.
type target struct{ goos, goarch string }

// releaseTargets are the systems and processors a release holds redit-local
// for (RD-5.1).
var releaseTargets = []target{
	{"windows", "amd64"},
	{"windows", "arm64"},
	{"darwin", "amd64"},
	{"darwin", "arm64"},
	{"linux", "amd64"},
	{"linux", "arm64"},
}

// sumsFile is the checksum file dist all writes beside the programs, in the
// format sha256sum -c reads.
const sumsFile = "SHA256SUMS"

// runDist builds redit-local with redit for the servers inside it, for this computer,
// for the GOOS/GOARCH given, such as darwin/arm64, or for every release target
// with all. The target is an argument rather than the environment, because go
// run would build the dev program itself for that system.
func runDist(ctx context.Context, args []string, e *env) bool {
	switch {
	case len(args) == 0:
		return dist(ctx, e, embedDir, distDir, []target{{}})
	case len(args) == 1 && args[0] == "all":
		return distAll(ctx, e, embedDir, distDir)
	}
	goos, goarch, ok := strings.Cut(args[0], "/")
	if len(args) > 1 || !ok || goos == "" || goarch == "" {
		e.out.line(msgUsage)
		return false
	}
	return dist(ctx, e, embedDir, distDir, []target{{goos, goarch}})
}

// distAll builds redit-local for every release target into out, then writes
// SHA256SUMS for them. An earlier SHA256SUMS is removed first, so a build
// that fails leaves none beside programs it does not match.
func distAll(ctx context.Context, e *env, dir, out string) bool {
	if err := os.Remove(
		filepath.Join(out, sumsFile),
	); err != nil &&
		!errors.Is(err, fs.ErrNotExist) {
		sayFailed(e, "the checksums", err)
		return false
	}
	if !dist(ctx, e, dir, out, releaseTargets) {
		return false
	}
	if err := writeSums(out, releaseTargets); err != nil {
		sayFailed(e, "the checksums", err)
		return false
	}
	e.out.line(msgSumsDone)
	return true
}

// dist builds redit for each server system and processor into dir, then redit-local for
// each target, which embeds them, into out. The programs are removed from
// dir before and after, so no other build of redit-local embeds a redit
// older than its own code.
func dist(ctx context.Context, e *env, dir, out string, targets []target) bool {
	if err := removePrograms(dir); err != nil {
		sayFailed(e, "the build", err)
		return false
	}
	defer func() {
		if err := removePrograms(dir); err != nil {
			sayFailed(e, "removing the built redit", err)
		}
	}()
	if err := runAll(ctx, e.r, distCommands(dir, out, targets)); err != nil {
		sayFailed(e, "the build", err)
		return false
	}
	e.out.line(msgDistDone)
	return true
}

// distCommands are the builds: redit for each server system and processor,
// at the oldest level of that processor, so it runs on every server of that
// kind, then
// redit-local for each target into out. GOFLAGS is emptied, so no flag from the
// environment, such as the e2e build tag of the end-to-end tests' redit,
// reaches a release.
func distCommands(dir, out string, targets []target) []command {
	cmds := make([]command, 0, len(core.ServerSystems)*len(core.ServerArchitectures)+len(targets))
	for _, goos := range core.ServerSystems {
		for _, arch := range core.ServerArchitectures {
			cmds = append(cmds, command{
				args: []string{
					"go", "build", "-trimpath", "-ldflags=-s -w",
					"-o", filepath.Join(dir, core.ReditProgram(goos, arch)), "./cmd/redit",
				},
				env: []string{
					"GOFLAGS=",
					"CGO_ENABLED=0",
					"GOOS=" + goos,
					"GOARCH=" + arch,
					"GOAMD64=v1",
					"GOARM64=v8.0",
				},
			})
		}
	}
	for _, t := range targets {
		local := command{
			args: []string{
				"go",
				"build",
				"-trimpath",
				"-ldflags=-s -w",
				"-o",
				out + "/",
				"./cmd/redit-local",
			},
			env: []string{"GOFLAGS=", "CGO_ENABLED=0"},
		}
		if t.goos != "" {
			local.args[5] = filepath.Join(out, t.program())
			local.env = append(local.env, "GOOS="+t.goos, "GOARCH="+t.goarch)
		}
		cmds = append(cmds, local)
	}
	return cmds
}

// program is the name of redit-local built for t.
func (t target) program() string {
	name := "redit-local-" + t.goos + "-" + t.goarch
	if t.goos == "windows" {
		name += ".exe"
	}
	return name
}

// writeSums writes SHA256SUMS in dir for the programs of targets, sorted by
// name, each line the checksum, two spaces and the name, as sha256sum writes.
func writeSums(dir string, targets []target) error {
	names := make([]string, 0, len(targets))
	for _, t := range targets {
		names = append(names, t.program())
	}
	slices.Sort(names)
	var b strings.Builder
	for _, name := range names {
		data, err := os.ReadFile(filepath.Join(dir, name)) //nolint:gosec // G304: dist's own build.
		if err != nil {
			return err //nolint:wrapcheck // the error names the file.
		}
		b.WriteString(core.Sum(data) + "  " + name + "\n")
	}
	//nolint:gosec,wrapcheck // G306: a checksum file published with the programs; the error names it.
	return os.WriteFile(filepath.Join(dir, sumsFile), []byte(b.String()), 0o644)
}

// removePrograms deletes the redit programs dist builds into dir.
func removePrograms(dir string) error {
	for _, goos := range core.ServerSystems {
		for _, arch := range core.ServerArchitectures {
			err := os.Remove(filepath.Join(dir, core.ReditProgram(goos, arch)))
			if err != nil && !errors.Is(err, fs.ErrNotExist) {
				return err //nolint:wrapcheck // the error names the file.
			}
		}
	}
	return nil
}
