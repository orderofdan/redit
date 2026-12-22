package core

import (
	"runtime/debug"
	"testing"
)

// A build is a release only when Go stamped an exact release tag and nothing
// was changed; the commit is shortened to 12 characters.
func TestBuildOf(t *testing.T) {
	t.Parallel()
	commit := []debug.BuildSetting{{Key: "vcs.revision", Value: "0123456789abcdef0123"}}
	modified := append([]debug.BuildSetting{{Key: "vcs.modified", Value: "true"}}, commit...)
	tests := []struct {
		name string
		info *debug.BuildInfo
		want Build
	}{
		{"none", nil, Build{}},
		{"devel", &debug.BuildInfo{Main: debug.Module{Version: "(devel)"}}, Build{}},
		{"release", info("v0.1.0", commit), Build{Release: "0.1.0", Commit: "0123456789ab"}},
		{
			"release, changed",
			info("v0.1.0", modified),
			Build{Commit: "0123456789ab", Modified: true},
		},
		{"dirty tag", info("v0.1.0+dirty", commit), Build{Commit: "0123456789ab"}},
		{
			"after a tag",
			info("v0.1.1-0.20261222204545-0123456789ab", commit),
			Build{Commit: "0123456789ab"},
		},
		{"prerelease", info("v0.2.0-rc.1", commit), Build{Commit: "0123456789ab"}},
		{
			"short commit",
			info("v1.2.3", []debug.BuildSetting{{Key: "vcs.revision", Value: "abc"}}),
			Build{
				Release: "1.2.3", Commit: "abc",
			},
		},
	}
	for _, tt := range tests {
		if got := BuildOf(tt.info); got != tt.want {
			t.Errorf("%s: %+v, want %+v", tt.name, got, tt.want)
		}
	}
}

// info is build information with a main version and settings.
func info(version string, settings []debug.BuildSetting) *debug.BuildInfo {
	return &debug.BuildInfo{Main: debug.Module{Version: version}, Settings: settings}
}
