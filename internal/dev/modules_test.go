package main

import (
	"strings"
	"testing"
)

func TestCheckModulesFindsPinProblems(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		modFile string
		json    string
		want    string
	}{
		{
			"tool in root", "go.mod",
			`{"Go":"1.27.0","Toolchain":"go1.27.5","Tool":[{"Path":"example.com/x"}]}`,
			"go.mod must not have tool dependencies, but it has example.com/x.",
		},
		{
			"go version", "tools/go.mod",
			`{"Go":"1.26.0","Toolchain":"go1.27.5","Tool":[` +
				`{"Path":"golang.org/x/tools/cmd/deadcode"},{"Path":"golang.org/x/vuln/cmd/govulncheck"}]}`,
			"tools/go.mod says go 1.26.0, but go.mod says go 1.27.0.",
		},
		{
			"no toolchain line",
			"tools/golangci-lint/go.mod",
			`{"Go":"1.27.0","Tool":[{"Path":"github.com/golangci/golangci-lint/v2/cmd/golangci-lint"}]}`,
			"tools/golangci-lint/go.mod has no toolchain line, but go.mod says toolchain go1.27.5.",
		},
		{
			"wrong tools",
			"tools/go.mod",
			`{"Go":"1.27.0","Toolchain":"go1.27.5","Tool":[{"Path":"golang.org/x/tools/cmd/deadcode"}]}`,
			"tools/go.mod should pin golang.org/x/tools/cmd/deadcode, golang.org/x/vuln/cmd/govulncheck, " +
				"but it pins golang.org/x/tools/cmd/deadcode.",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			r := &fakeRunner{respond: modFileAnswer(tt.modFile, tt.json, goodRepo)}
			e, _ := testEnv(r)
			err := checkModules(t.Context(), e)
			if err == nil || err.Error() != tt.want {
				t.Errorf("error %v\nwant %q", err, tt.want)
			}
		})
	}
}

func TestCheckModulesStopsWhenNotTidy(t *testing.T) {
	t.Parallel()
	r := &fakeRunner{respond: failOn("-C tools mod tidy", "+require x", goodRepo)}
	e, _ := testEnv(r)
	err := checkModules(t.Context(), e)
	if err == nil || !strings.Contains(err.Error(), "+require x") {
		t.Fatalf("error %v does not show the tidy diff", err)
	}
	for _, line := range r.lines() {
		if strings.Contains(line, "verify") || strings.Contains(line, "edit -json") {
			t.Errorf("went on to %q", line)
		}
	}
}

func TestCheckModulesReportsUnreadableModFiles(t *testing.T) {
	t.Parallel()
	for _, modFile := range []string{"go.mod", "tools/go.mod"} {
		r := &fakeRunner{respond: modFileAnswer(modFile, "{not json", goodRepo)}
		e, _ := testEnv(r)
		err := checkModules(t.Context(), e)
		if err == nil || !strings.HasPrefix(err.Error(), "cannot read "+modFile+": ") {
			t.Errorf("%s: error %v", modFile, err)
		}
	}
	for _, modFile := range []string{"edit -json go.mod", "edit -json tools/go.mod"} {
		e, _ := testEnv(&fakeRunner{respond: failOn(modFile, "no go.mod", goodRepo)})
		if err := checkModules(t.Context(), e); err == nil {
			t.Errorf("no error when go mod %s fails", modFile)
		}
	}
}
