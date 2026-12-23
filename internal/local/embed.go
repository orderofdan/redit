package local

import (
	"embed"
	"errors"
	"fmt"
	"io/fs"

	"github.com/orderofdan/redit/internal/core"
	"github.com/orderofdan/redit/internal/output"
)

// dist holds redit for the servers when redit-local was built with
// go run ./internal/dev dist, which removes the programs again afterwards, so
// any other build holds only the README (decision 0009).
//
//go:embed dist
var dist embed.FS

// ErrNoRedit is a redit-local built without redit for the servers inside it.
var ErrNoRedit = errors.New("this redit-local was built without redit for the servers")

// A MachineError is a server whose processor redit is not built for, as
// uname -m names it.
type MachineError struct {
	Machine string
}

func (e *MachineError) Error() string { return "redit is not built for " + e.Machine }

// ReditFor gives the redit program to install on a server whose system and
// processor uname -s and uname -m name.
func ReditFor(system, machine string) ([]byte, error) {
	return reditFor(dist, system, machine)
}

func reditFor(fsys fs.FS, system, machine string) ([]byte, error) {
	goos, arch, ok := core.ServerTarget(system, machine)
	if !ok {
		return nil, &MachineError{Machine: machine}
	}
	program, err := fs.ReadFile(fsys, "dist/"+core.ReditProgram(goos, arch))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, ErrNoRedit
	}
	if err != nil {
		return nil, fmt.Errorf("read the redit built in: %w", err)
	}
	return program, nil
}

// ReditProblem is the line for a redit that setup cannot install on host.
func ReditProblem(host string, err error) string {
	if machine, ok := errors.AsType[*MachineError](err); ok {
		return output.MachineNotSupported(host, machine.Machine)
	}
	if errors.Is(err, ErrNoRedit) {
		return output.NoReditBuilt()
	}
	return output.ReditNotRead(err)
}
