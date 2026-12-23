package local

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"testing"

	"github.com/orderofdan/redit/internal/core"
	"github.com/orderofdan/redit/internal/output"
)

// linuxAnswer is a Linux server with nothing of redit's, and no /run/user.
var linuxAnswer = withoutRunUser(probeAnswer("", "", "missing"), "/home/dan")

// Each way a probe fails, or finds a server setup will not install on, has
// its own line.
func TestProbeServer(t *testing.T) {
	t.Parallel()
	if p, err := ProbeServer(
		t.Context(),
		&scripted{answers: []string{linuxAnswer}},
		"pc",
	); err != nil ||
		p.Machine != "x86_64" {
		t.Errorf("a Linux server: %+v, %v", p, err)
	}
	tests := []struct {
		name string
		srv  Server
		want string
	}{
		{
			"a system redit does not run on",
			&scripted{answers: []string{strings.Replace(linuxAnswer, "Linux", "OpenBSD", 1)}},
			output.ServerNotSupported("web1", "OpenBSD"),
		},
		{
			"a link",
			&scripted{
				answers: []string{
					strings.Replace(linuxAnswer, "reditdir=missing", "reditdir=link", 1),
				},
			},
			output.ReditDirLink("web1"),
		},
		{
			"missing commands",
			&scripted{
				answers: []string{strings.Replace(linuxAnswer, "missing=", "missing= base64", 1)},
			},
			output.ServerMissingTools("web1", []string{"base64"}),
		},
		{
			"unreadable",
			&scripted{answers: []string{"hello"}},
			output.ServerAnswerUnreadable("web1"),
		},
		{"no ssh", &scripted{err: &SSHError{Host: "web1", NoSSH: true}}, output.NoSSH()},
		{
			"ssh failed",
			&scripted{err: &SSHError{Host: "web1", ExitCode: 255, Said: "Connection refused"}},
			output.SSHFailed("web1", "Connection refused"),
		},
		{
			"probe failed",
			&scripted{err: &SSHError{Host: "web1", ExitCode: 1, Said: "sh: stat: not found"}},
			output.ServerProbeFailed("web1", "sh: stat: not found"),
		},
		{
			"another system before missing commands",
			&scripted{answers: []string{strings.Replace(strings.Replace(linuxAnswer, "Linux",
				"OpenBSD", 1), "missing=", "missing= sha256sum", 1)}},
			output.ServerNotSupported("web1", "OpenBSD"),
		},
		{
			"an unreadable key",
			&scripted{
				answers: []string{strings.Replace(linuxAnswer, "key=none", "key=unreadable", 1)},
			},
			output.ServerFileUnreadable("web1", "~/.redit/keys/pc.key"),
		},
		{
			"an unreadable redit",
			&scripted{
				answers: []string{
					strings.Replace(linuxAnswer, "redit=none", "redit=unreadable", 1),
				},
			},
			output.ServerFileUnreadable("web1", "~/.local/bin/redit"),
		},
		{
			"stopped",
			&scripted{err: fmt.Errorf("ssh web1: %w", context.Canceled)},
			output.SetupCancelled("web1"),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			_, err := ProbeServer(t.Context(), tt.srv, "pc")
			if got := ServerProblem("web1", err); got != tt.want {
				t.Errorf("problem %q, want %q", got, tt.want)
			}
		})
	}
}

// An install is checked by checksum, and the script's own refusals have
// their own lines.
func TestInstallOnServer(t *testing.T) {
	t.Parallel()
	key, program := []byte("key\n"), []byte("program")
	good := strings.Replace(strings.Replace(linuxAnswer, "key=none", "key="+core.Sum(key), 1),
		"redit=none", "redit="+core.Sum(program), 1)
	in := core.Install{Name: "pc", Key: key, Redit: program}
	if err := InstallOnServer(t.Context(), &scripted{answers: []string{good}}, in); err != nil {
		t.Errorf("a matching install: %v", err)
	}
	tests := []struct {
		name string
		srv  Server
		want string
	}{
		{
			"not what was sent",
			&scripted{answers: []string{linuxAnswer}},
			output.ServerNotInstalled("web1"),
		},
		{
			"changed since the probe",
			&scripted{err: &SSHError{ExitCode: core.ChangedSinceProbe}},
			output.ServerChanged("web1"),
		},
		{
			"became a link",
			&scripted{err: &SSHError{ExitCode: core.NotFolder}},
			output.ReditDirLink("web1"),
		},
		{"unreadable", &scripted{answers: []string{"x"}}, output.ServerAnswerUnreadable("web1")},
		{
			"script failed",
			&scripted{err: &SSHError{ExitCode: 1, Said: "mv: cannot move"}},
			output.ServerScriptFailed("web1", "mv: cannot move"),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := ServerProblem(
				"web1",
				InstallOnServer(t.Context(), tt.srv, in),
			); got != tt.want {
				t.Errorf("problem %q, want %q", got, tt.want)
			}
		})
	}
	if err := InstallOnServer(
		t.Context(),
		&scripted{answers: []string{good}},
		core.Install{Name: "bad name"},
	); !errors.Is(
		err,
		core.ErrBadName,
	) {
		t.Errorf("a bad name: %v", err)
	}
}

func TestLastLine(t *testing.T) {
	t.Parallel()
	if got := lastLine(
		"Warning: added host\r\nPermission denied (publickey).\n\n",
	); got != "Permission denied (publickey)." {
		t.Errorf("got %q", got)
	}
	if got := lastLine(""); got != "" {
		t.Errorf("got %q", got)
	}
	err := &SSHError{Host: "web1", Said: "x", Err: exec.ErrNotFound}
	if !errors.Is(err, exec.ErrNotFound) || !strings.Contains(err.Error(), "web1") {
		t.Errorf("SSHError %v", err)
	}
}

// The kept copy's path comes from the install script's last line, and is
// unknown when that line is something else.
func TestKeptCopy(t *testing.T) {
	t.Parallel()
	for said, want := range map[string]string{
		core.KeptMarker + "/home/u/.redit/startup.Ab12Cd/old": "/home/u/.redit/startup.Ab12Cd/old",
		"cat: write error: No space left on device":           "",
		"": "",
	} {
		if got := keptCopy(said); got != want {
			t.Errorf("keptCopy(%q) = %q, want %q", said, got, want)
		}
	}
}
