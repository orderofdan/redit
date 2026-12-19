package main

import (
	"testing"
	"time"
)

func TestMessages(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		got  string
		want string
	}{
		{
			"usage",
			msgUsage,
			"Problem: unknown command or option. Use go run ./internal/dev verify, or verify --fast.",
		},
		{
			"building tools", msgBuildingTools,
			"Building: the pinned tools, which takes a minute or two the first time.",
		},
		{"passed", msgPassed("formatting"), "OK: formatting."},
		{"failed", msgFailed("formatting"), "Problem: formatting failed."},
		{"skipped", msgSkipped("the coverage minimum"), "Skipped: the coverage minimum."},
		{
			"verify passed",
			msgVerifyPassed(10, 54*time.Second, false),
			"OK: verify passed, 10 checks in 54 seconds.",
		},
		{
			"verify passed fast",
			msgVerifyPassed(8, 20*time.Second, true),
			"OK: verify passed, 8 checks in 20 seconds, without the race detector, " +
				"dead code and vulnerability checks.",
		},
		{
			"verify stopped",
			msgVerifyStopped("formatting"),
			"Problem: verify stopped at formatting.",
		},
		{
			"no compiler",
			msgNoCompiler("gcc"),
			"the race detector needs a C compiler, and gcc was not found. " +
				"Install one, or run verify --fast.",
		},
		{
			"coverage low",
			msgCoverageLow("internal/core", 89.96, 90),
			"internal/core covers 89.9 percent of its statements; the minimum is 90 percent.",
		},
		{
			"no code yet",
			msgNoCodeYet("internal/core"),
			"the coverage minimum for internal/core, which has no code yet",
		},
		{
			"bad profile line",
			msgBadProfileLine("a.go 1"),
			"the coverage profile has a line verify cannot read: a.go 1",
		},
		{"dead func", msgDeadFunc("a/b.go", 12, "unused"), "a/b.go:12: unused is never used."},
		{
			"version mismatch",
			msgVersionMismatch("tools/go.mod", "toolchain", "go1.27.4", "go1.27.5"),
			"tools/go.mod says toolchain go1.27.4, but go.mod says toolchain go1.27.5.",
		},
		{
			"version missing in root",
			msgVersionMismatch("tools/go.mod", "toolchain", "go1.27.5", ""),
			"tools/go.mod says toolchain go1.27.5, but go.mod has no toolchain line.",
		},
		{"reading", errReading("a.txt", errBoom).Error(), "cannot read a.txt: exit status 1"},
		{"writing", errWriting("a.txt", errBoom).Error(), "cannot write a.txt: exit status 1"},
		{
			"tools in root",
			msgToolsInRoot([]string{"a", "b"}),
			"go.mod must not have tool dependencies, but it has a, b.",
		},
		{
			"wrong tools",
			msgWrongTools("tools/go.mod", nil, []string{"x"}),
			"tools/go.mod should pin x, but it pins nothing.",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if tt.got != tt.want {
				t.Errorf("got  %q\nwant %q", tt.got, tt.want)
			}
		})
	}
}

func TestSpeakDuration(t *testing.T) {
	t.Parallel()
	tests := []struct {
		d    time.Duration
		want string
	}{
		{0, "0 seconds"},
		{1400 * time.Millisecond, "1 second"},
		{59 * time.Second, "59 seconds"},
		{60 * time.Second, "1 minute"},
		{61 * time.Second, "1 minute 1 second"},
		{125 * time.Second, "2 minutes 5 seconds"},
		{180 * time.Second, "3 minutes"},
	}
	for _, tt := range tests {
		if got := speakDuration(tt.d); got != tt.want {
			t.Errorf("speakDuration(%v) = %q, want %q", tt.d, got, tt.want)
		}
	}
}

func TestSpeakPercent(t *testing.T) {
	t.Parallel()
	for p, want := range map[float64]string{
		90:      "90 percent",
		87.5:    "87.5 percent",
		99.9999: "99.9 percent",
		89.96:   "89.9 percent",
		33.333:  "33.3 percent",
	} {
		if got := speakPercent(p); got != want {
			t.Errorf("speakPercent(%v) = %q, want %q", p, got, want)
		}
	}
}
