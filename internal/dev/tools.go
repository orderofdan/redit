package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path"
	"path/filepath"
	"slices"
)

// toolsDir holds the pinned tools, built once, and verify's own files.
const toolsDir = ".tools/bin"

// The pinned tools' names, as built into toolsDir.
const (
	lintTool     = "golangci-lint"
	deadcodeTool = "deadcode"
	vulnTool     = "govulncheck"
)

// pinnedTool is a tool pinned in one of the tool modules (decision 0007).
type pinnedTool struct {
	name    string
	modFile string // a slash path from the repo's root
	pkg     string
}

var pinnedTools = []pinnedTool{
	{
		lintTool,
		"tools/golangci-lint/go.mod",
		"github.com/golangci/golangci-lint/v2/cmd/golangci-lint",
	},
	{deadcodeTool, "tools/go.mod", "golang.org/x/tools/cmd/deadcode"},
	{vulnTool, "tools/go.mod", "golang.org/x/vuln/cmd/govulncheck"},
}

// toolModFiles lists the tool modules in the order they first appear in
// pinnedTools.
func toolModFiles() []string {
	var files []string
	for _, t := range pinnedTools {
		if !slices.Contains(files, t.modFile) {
			files = append(files, t.modFile)
		}
	}
	return files
}

// toolsIn lists the packages a tool module pins, sorted.
func toolsIn(modFile string) []string {
	var pkgs []string
	for _, t := range pinnedTools {
		if t.modFile == modFile {
			pkgs = append(pkgs, t.pkg)
		}
	}
	slices.Sort(pkgs)
	return pkgs
}

// toolPath is the absolute path of a built tool, so it runs the same way on
// every system.
func toolPath(name string) string {
	rel := filepath.Join(toolsDir, name+exeSuffix)
	if abs, err := filepath.Abs(rel); err == nil {
		return abs
	}
	return rel
}

// ensureTools builds the pinned tools into toolsDir when one is missing or the
// tool modules changed since the last build, which a stamp file records.
func ensureTools(ctx context.Context, e *env) error {
	stamp, err := toolsStamp()
	if err != nil {
		return err
	}
	stampFile := path.Join(toolsDir, "tools.stamp")
	if toolsBuilt(stampFile, stamp) {
		return nil
	}
	e.out.line(msgBuildingTools)
	if err := os.MkdirAll(toolsDir, 0o750); err != nil {
		return errWriting(toolsDir, err)
	}
	if err := runAll(ctx, e.r, toolBuilds()); err != nil {
		return err
	}
	if err := os.WriteFile(stampFile, []byte(stamp), 0o600); err != nil {
		return errWriting(stampFile, err)
	}
	return nil
}

// toolBuilds is one go build per tool module, writing into toolsDir.
func toolBuilds() []command {
	var cmds []command
	for _, modFile := range toolModFiles() {
		args := []string{"go", "build", "-modfile=" + modFile, "-o", toolsDir + "/"}
		cmds = append(cmds, command{args: append(args, toolsIn(modFile)...)})
	}
	return cmds
}

func toolsBuilt(stampFile, stamp string) bool {
	got, err := os.ReadFile(stampFile) //nolint:gosec // G304: a fixed path inside the repo.
	if err != nil || string(got) != stamp {
		return false
	}
	for _, t := range pinnedTools {
		if _, err := os.Stat(toolPath(t.name)); err != nil {
			return false
		}
	}
	return true
}

// toolsStamp is a hash of the tool modules' go.mod and go.sum files.
func toolsStamp() (string, error) {
	hash := sha256.New()
	for _, modFile := range toolModFiles() {
		for _, name := range []string{modFile, path.Join(path.Dir(modFile), "go.sum")} {
			data, err := os.ReadFile(name) //nolint:gosec // G304: a fixed path inside the repo.
			if err != nil {
				return "", errReading(name, err)
			}
			hash.Write(data)
		}
	}
	return hex.EncodeToString(hash.Sum(nil)), nil
}
