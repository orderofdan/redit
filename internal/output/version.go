package output

import "github.com/orderofdan/redit/internal/core"

// Version says which build program is: its release, or a development build,
// and the commit it was built from, with uncommitted changes when there were
// any (RD-5.6).
func Version(program string, b core.Build) string {
	line := "Version: " + program
	if b.Release != "" {
		line += " " + b.Release
	} else {
		line += " development build"
	}
	if b.Commit != "" {
		line += ", commit " + b.Commit
	}
	if b.Modified {
		line += " with uncommitted changes"
	}
	return line + "."
}
