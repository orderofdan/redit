package main

import (
	"context"
	"encoding/json/v2"
	"errors"
	"path"
	"slices"
	"strings"
)

// modFile is the part of `go mod edit -json` this check reads.
type modFile struct {
	Go        string
	Toolchain string
	Tool      []struct{ Path string }
}

// checkModules checks that every module is tidy and verified, that all modules
// name the same go and toolchain versions, that the root module has no tool
// dependencies, and that each tool module pins exactly its tools. Versions are
// compared between the modules rather than written here a second time.
func checkModules(ctx context.Context, e *env) error {
	cmds := []command{{args: []string{"go", "mod", "tidy", "-diff"}}}
	for _, f := range toolModFiles() {
		cmds = append(
			cmds,
			command{args: []string{"go", "-C", path.Dir(f), "mod", "tidy", "-diff"}},
		)
	}
	cmds = append(cmds, command{args: []string{"go", "mod", "verify"}})
	if err := runAll(ctx, e.r, cmds); err != nil {
		return err
	}
	return checkPins(ctx, e.r)
}

func checkPins(ctx context.Context, r runner) error {
	root, err := readModFile(ctx, r, "go.mod")
	if err != nil {
		return err
	}
	var problems []string
	if len(root.Tool) > 0 {
		problems = append(problems, msgToolsInRoot(toolPaths(root)))
	}
	for _, name := range toolModFiles() {
		mod, err := readModFile(ctx, r, name)
		if err != nil {
			return err
		}
		problems = append(problems, pinProblems(name, mod, root)...)
	}
	if len(problems) > 0 {
		return errors.New(strings.Join(problems, "\n"))
	}
	return nil
}

// pinProblems compares one tool module with the root module and with the tools
// it should pin.
func pinProblems(name string, mod, root modFile) []string {
	var problems []string
	if mod.Go != root.Go {
		problems = append(problems, msgVersionMismatch(name, "go", mod.Go, root.Go))
	}
	if mod.Toolchain != root.Toolchain {
		problems = append(problems,
			msgVersionMismatch(name, "toolchain", mod.Toolchain, root.Toolchain))
	}
	if got, want := toolPaths(mod), toolsIn(name); !slices.Equal(got, want) {
		problems = append(problems, msgWrongTools(name, got, want))
	}
	return problems
}

func readModFile(ctx context.Context, r runner, name string) (modFile, error) {
	out, err := r.run(ctx, command{args: []string{"go", "mod", "edit", "-json", name}})
	if err != nil {
		return modFile{}, err
	}
	var mod modFile
	if err := json.Unmarshal(out, &mod); err != nil {
		return modFile{}, errReading(name, err)
	}
	return mod, nil
}

// toolPaths lists a module's tool dependencies, sorted.
func toolPaths(mod modFile) []string {
	paths := make([]string, 0, len(mod.Tool))
	for _, t := range mod.Tool {
		paths = append(paths, t.Path)
	}
	slices.Sort(paths)
	return paths
}
