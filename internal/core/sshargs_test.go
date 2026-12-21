package core

import (
	"errors"
	"slices"
	"strings"
	"testing"
)

func TestSplitSSHArgs(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		args    []string
		want    SSHArgs
		wantErr error
	}{
		{"host only", []string{"web1"}, SSHArgs{Host: "web1"}, nil},
		{
			"command",
			[]string{"web1", "ls", "-l"},
			SSHArgs{Host: "web1", Command: []string{"ls", "-l"}},
			nil,
		},
		{
			"options with values",
			[]string{"-p", "2222", "-tt", "-o", "RemoteCommand=none", "web1", "redit", "x"},
			SSHArgs{
				Options: []string{"-p", "2222", "-tt", "-o", "RemoteCommand=none"},
				Host:    "web1", Command: []string{"redit", "x"},
			},
			nil,
		},
		{
			"grouped, value in the word",
			[]string{"-vp2222", "-qe", "none", "web1"},
			SSHArgs{Options: []string{"-vp2222", "-qe", "none"}, Host: "web1"},
			nil,
		},
		{
			"after --",
			[]string{"-v", "--", "-odd", "cmd"},
			SSHArgs{Options: []string{"-v"}, Host: "-odd", Command: []string{"cmd"}},
			nil,
		},
		{
			"options after the host",
			[]string{"web1", "-p", "2222", "-t", "redit", "-x"},
			SSHArgs{
				Options: []string{"-p", "2222", "-t"},
				Host:    "web1",
				Command: []string{"redit", "-x"},
			},
			nil,
		},
		{
			"-- before the host",
			[]string{"--", "web1", "-v"},
			SSHArgs{Host: "web1", Command: []string{"-v"}},
			nil,
		},
		{
			"-- after the host",
			[]string{"web1", "-v", "--", "-x"},
			SSHArgs{Options: []string{"-v"}, Host: "web1", Command: []string{"-x"}},
			nil,
		},
		{"not connecting", []string{"-G", "web1"}, SSHArgs{}, ErrNotConnecting},
		{"query", []string{"-Q", "cipher"}, SSHArgs{}, ErrNotConnecting},
		{"version after the host", []string{"web1", "-V"}, SSHArgs{}, ErrNotConnecting},
		{"own tag after the host", []string{"web1", "-P", "x"}, SSHArgs{}, ErrOwnTag},
		{"no host", []string{"-v"}, SSHArgs{}, ErrNoSSHHost},
		{"value but no host", []string{"-p", "22"}, SSHArgs{}, ErrNoSSHHost},
		{"nothing", nil, SSHArgs{}, ErrNoSSHHost},
		{"own tag", []string{"-P", "x", "web1"}, SSHArgs{}, ErrOwnTag},
		{"own tag grouped", []string{"-vP", "x", "web1"}, SSHArgs{}, ErrOwnTag},
		{
			"P as a value",
			[]string{"-o", "-P", "web1"},
			SSHArgs{Options: []string{"-o", "-P"}, Host: "web1"},
			nil,
		},
	}
	for _, tt := range tests {
		got, err := SplitSSHArgs(tt.args)
		if !errors.Is(err, tt.wantErr) || got.Host != tt.want.Host ||
			!slices.Equal(got.Options, tt.want.Options) ||
			!slices.Equal(got.Command, tt.want.Command) {
			t.Errorf("%s: %+v, %v; want %+v, %v", tt.name, got, err, tt.want, tt.wantErr)
		}
	}
}

// One connection's socket name reads back as its computer's, for one
// connection, and its forward fits the limit setup keeps.
func TestConnectionForward(t *testing.T) {
	t.Parallel()
	const id = "0123456789abcdef"
	if name, one, ok := SocketName(ConnectionSocketFile("pc", id)); !ok || !one || name != "pc" {
		t.Errorf("read back as %q, %v, %v", name, one, ok)
	}
	got, err := ConnectionForward("/run/user/1000", "pc", id, 23348)
	if want := "/run/user/1000/redit-pc.0123456789abcdef.sock:127.0.0.1:23348"; err != nil ||
		got != want {
		t.Errorf("forward %q, %v; want %q", got, err, want)
	}
	// The socket's name takes 31 bytes with its slash, so a folder of 72
	// bytes is just at the limit.
	fits := "/" + strings.Repeat("h", 71)
	if _, err := ConnectionForward(fits, "pc", id, 1); err != nil {
		t.Errorf("a folder at the limit: %v", err)
	}
	if _, err := ConnectionForward(fits+"h", "pc", id, 1); !errors.Is(err, ErrLongSocketPath) {
		t.Errorf("a folder over the limit: %v", err)
	}
}
