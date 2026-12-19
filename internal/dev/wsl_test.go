package main

import (
	"slices"
	"testing"
)

func TestWSL(t *testing.T) {
	if !wslAvailable {
		e, buf := testEnv(&fakeRunner{})
		if status := run(
			t.Context(),
			[]string{"wsl"},
			e,
		); status != 1 ||
			buf.String() != msgNoWSL+"\n" {
			t.Errorf("status %d, output %q", status, buf)
		}
		return
	}
	root, err := workingFolder()
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name string
		args []string
		want string
	}{
		{"every package", nil, "./..."},
		{
			"arguments given",
			[]string{"-run", "TestX", "./internal/core"},
			"-run TestX ./internal/core",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := &fakeRunner{respond: func(c command) ([]byte, error) {
				if c.args[0] == "wsl.exe" {
					return []byte("ok  \tgithub.com/orderofdan/redit/internal/core\t1.1s\n"), nil
				}
				return goodRepo(c)
			}}
			e, buf := testEnv(r)
			if status := run(t.Context(), append([]string{"wsl"}, tt.args...), e); status != 0 {
				t.Fatalf("status %d, output %s", status, buf)
			}
			want := []string{
				"go mod edit -json go.mod",
				"WSL_UTF8=1 wsl.exe --cd " + root + " --exec sh scripts/wsl-test go1.27.5 -race -count=1 " + tt.want,
			}
			if got := r.lines(); !slices.Equal(got, want) {
				t.Errorf("commands:\n%q\nwant:\n%q", got, want)
			}
			wantOutput := []string{
				"Checking: the tests in WSL with go1.27.5, which takes a few minutes the first time.",
				"ok  \tgithub.com/orderofdan/redit/internal/core\t1.1s",
				"OK: the tests in WSL.",
			}
			if got := outputLines(buf); !slices.Equal(got, wantOutput) {
				t.Errorf("output:\n%q\nwant:\n%q", got, wantOutput)
			}
		})
	}
}

func TestWSLFailures(t *testing.T) {
	if !wslAvailable {
		t.Skip("the wsl command runs on Windows only")
	}
	root, err := workingFolder()
	if err != nil {
		t.Fatal(err)
	}
	checking := "Checking: the tests in WSL with go1.27.5, which takes a few minutes the first time.\n"
	tests := []struct {
		name    string
		respond func(command) ([]byte, error)
		missing bool
		want    string
	}{
		{
			name:    "no toolchain line",
			respond: modFileAnswer("go.mod", `{"Go":"1.27.0"}`, goodRepo),
			want: "Problem: the tests in WSL failed.\n" +
				"go.mod has no toolchain line, so the wsl command does not know which Go to fetch; " +
				"add one with go get toolchain@go1.27.5\n",
		},
		{
			name:    "a toolchain that is not a release",
			respond: modFileAnswer("go.mod", `{"Toolchain":"go1.27/../../x"}`, goodRepo),
			want: "Problem: the tests in WSL failed.\n" +
				"go.mod's toolchain line names go1.27/../../x, which is not a Go release the wsl command can fetch\n",
		},
		{
			name:    "WSL missing",
			missing: true,
			want: "Problem: WSL is not installed. Install it with wsl --install, " +
				"then run go run ./internal/dev wsl again.\n",
		},
		{
			name:    "a test fails",
			respond: failOn("wsl.exe", "--- FAIL: TestX", goodRepo),
			want: checking + "Problem: the tests in WSL failed.\n" +
				"wsl --cd " + root + " --exec sh scripts/wsl-test go1.27.5 -race -count=1 ./...: " +
				"exit status 1\n--- FAIL: TestX\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := &fakeRunner{respond: tt.respond, missing: map[string]bool{"wsl.exe": tt.missing}}
			e, buf := testEnv(r)
			if status := run(
				t.Context(),
				[]string{"wsl"},
				e,
			); status != 1 ||
				buf.String() != tt.want {
				t.Errorf("status %d, output:\n%s\nwant:\n%s", status, buf, tt.want)
			}
		})
	}
}
