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

// answers is a server that answers every script with the same text or error.
type answers struct {
	text string
	err  error
}

func (a answers) Run(context.Context, string) (string, error) { return a.text, a.err }

const linuxAnswer = "\nredit-local setup probe\nmissing=\nsystem=Linux\nmachine=x86_64\nuid=1000\nhome=/home/dan\n" +
	"runuser=no\nreditdir=missing\nkey=none\nredit=none\n"

// Each way a probe fails, or finds a server setup will not install on, has
// its own line.
func TestProbeServer(t *testing.T) {
	t.Parallel()
	if p, err := ProbeServer(
		t.Context(),
		answers{text: linuxAnswer},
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
			"not Linux",
			answers{text: strings.Replace(linuxAnswer, "Linux", "FreeBSD", 1)},
			output.ServerNotLinux("web1"),
		},
		{
			"a link",
			answers{text: strings.Replace(linuxAnswer, "reditdir=missing", "reditdir=link", 1)},
			output.ReditDirLink("web1"),
		},
		{
			"missing commands",
			answers{text: strings.Replace(linuxAnswer, "missing=", "missing= base64", 1)},
			output.ServerMissingTools("web1", []string{"base64"}),
		},
		{"unreadable", answers{text: "hello"}, output.ServerAnswerUnreadable("web1")},
		{"no ssh", answers{err: &SSHError{Host: "web1", NoSSH: true}}, output.NoSSH()},
		{
			"ssh failed",
			answers{err: &SSHError{Host: "web1", ExitCode: 255, Said: "Connection refused"}},
			output.SSHFailed("web1", "Connection refused"),
		},
		{
			"probe failed",
			answers{err: &SSHError{Host: "web1", ExitCode: 1, Said: "sh: stat: not found"}},
			output.ServerProbeFailed("web1", "sh: stat: not found"),
		},
		{
			"not Linux before missing commands",
			answers{text: strings.Replace(strings.Replace(linuxAnswer, "Linux",
				"OpenBSD", 1), "missing=", "missing= sha256sum", 1)},
			output.ServerNotLinux("web1"),
		},
		{
			"an unreadable key",
			answers{text: strings.Replace(linuxAnswer, "key=none", "key=unreadable", 1)},
			output.ServerFileUnreadable("web1", "~/.redit/keys/pc.key"),
		},
		{
			"an unreadable redit",
			answers{text: strings.Replace(linuxAnswer, "redit=none", "redit=unreadable", 1)},
			output.ServerFileUnreadable("web1", "~/.local/bin/redit"),
		},
		{
			"stopped",
			answers{err: fmt.Errorf("ssh web1: %w", context.Canceled)},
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
	if err := InstallOnServer(t.Context(), answers{text: good}, in); err != nil {
		t.Errorf("a matching install: %v", err)
	}
	tests := []struct {
		name string
		srv  Server
		want string
	}{
		{"not what was sent", answers{text: linuxAnswer}, output.ServerNotInstalled("web1")},
		{
			"changed since the probe",
			answers{err: &SSHError{ExitCode: core.ChangedSinceProbe}},
			output.ServerChanged("web1"),
		},
		{
			"became a link",
			answers{err: &SSHError{ExitCode: core.NotFolder}},
			output.ReditDirLink("web1"),
		},
		{"unreadable", answers{text: "x"}, output.ServerAnswerUnreadable("web1")},
		{
			"script failed",
			answers{err: &SSHError{ExitCode: 1, Said: "mv: cannot move"}},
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
		answers{text: good},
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
