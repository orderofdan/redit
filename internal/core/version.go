package core

import (
	"regexp"
	"runtime/debug"
)

// Build is what a program says of itself: the release it was built from, or
// "" for a development build, and the commit, with whether it had changes
// not yet committed (RD-5.6).
type Build struct {
	Release  string // such as 0.1.0, without the v
	Commit   string // the first 12 characters of the commit, or "" when unknown
	Modified bool   // built with changes not yet committed
}

// releaseVersion is a version Go stamps only for a build from a release tag;
// a pseudo-version, a +dirty one or (devel) is a development build.
var releaseVersion = regexp.MustCompile(`^v(\d+\.\d+\.\d+)$`)

// BuildOf reads a program's build information, which Go stamps from the
// git checkout it was built in; nil, as when it cannot be read, is a
// development build with no commit.
func BuildOf(info *debug.BuildInfo) Build {
	var b Build
	if info == nil {
		return b
	}
	if m := releaseVersion.FindStringSubmatch(info.Main.Version); m != nil {
		b.Release = m[1]
	}
	for _, s := range info.Settings {
		switch s.Key {
		case "vcs.revision":
			b.Commit = s.Value[:min(12, len(s.Value))]
		case "vcs.modified":
			b.Modified = s.Value == "true"
		}
	}
	if b.Modified {
		b.Release = "" // a tag with changes on top is not that release
	}
	return b
}
