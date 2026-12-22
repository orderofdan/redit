package remote

import (
	"bytes"
	"context"
	"errors"
	"io/fs"
	"net"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"testing/synctest"
	"time"

	"github.com/orderofdan/redit/internal/idle"
	"github.com/orderofdan/redit/internal/testutil"

	"github.com/orderofdan/redit/internal/output"
	"github.com/orderofdan/redit/internal/proto"
)

// A command line without a file is refused before redit connects, with
// status 1.
func TestEditRefusesNoFile(t *testing.T) {
	t.Parallel()
	var errs bytes.Buffer
	ed := Editor{
		Places: Places{SocketDirs: []string{t.TempDir()}, Owner: os.Getuid()},
		Errors: &errs,
	}
	want := "Problem: no file was named. Run redit with the file to edit, for example: redit /etc/hosts\n"
	if status := ed.Edit(context.Background(), nil); status != 1 || errs.String() != want {
		t.Errorf("status %d, problems %q", status, errs.String())
	}
}

// When WriteAll writes none of the files, the session names the file that
// failed, each file not put back, and the files left untouched; a signal is a
// cancel, with no line for the file that was next.
func TestNotWrittenEnd(t *testing.T) {
	t.Parallel()
	targets := []target{
		{file: "/s/a.conf", name: "a.conf"},
		{file: "/s/b.conf", name: "b.conf"},
		{file: "/s/c.conf", name: "c.conf"},
	}
	full := errors.New("no space left on device")
	undone := &UndoneError{Err: full}
	notBack := []*WriteError{{File: "/s/a.conf", Kept: "/k/a.conf.1", Err: full}}
	putBackLine := output.NotPutBack("/s/a.conf", "/k/a.conf.1", full)
	tests := []struct {
		name         string
		batch        BatchError
		wantOutcome  proto.Outcome
		wantProblems []string
		wantStatus   string
	}{
		{
			"stopped",
			BatchError{File: "/s/b.conf", Err: ErrStopped},
			proto.OutcomeCancelled, nil, output.Cancelled([]string{"a.conf", "b.conf", "c.conf"}),
		},
		{
			"stopped, a not put back",
			BatchError{File: "/s/b.conf", Err: ErrStopped, NotPutBack: notBack},
			proto.OutcomeCancelled,
			[]string{putBackLine},
			output.Cancelled([]string{"b.conf", "c.conf"}),
		},
		{
			"b undone",
			BatchError{File: "/s/b.conf", Err: undone},
			proto.OutcomeFailed,
			[]string{output.WriteUndone("/s/b.conf", full)},
			output.NoneWritten([]string{"a.conf", "c.conf"}),
		},
		{
			"b undone, a not put back",
			BatchError{File: "/s/b.conf", Err: undone, NotPutBack: notBack},
			proto.OutcomeFailed,
			[]string{output.WriteUndone("/s/b.conf", full), putBackLine},
			output.NoneWritten([]string{"c.conf"}),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			outcome, problems, status := notWrittenEnd(targets, &tt.batch)
			if outcome != tt.wantOutcome || !slices.Equal(problems, tt.wantProblems) ||
				status != tt.wantStatus {
				t.Errorf("got %q, %q, %q; want %q, %q, %q",
					outcome, problems, status, tt.wantOutcome, tt.wantProblems, tt.wantStatus)
			}
		})
	}
	single := []target{{file: "/s/hosts", name: "hosts"}}
	missing := &BatchError{File: "/s/hosts", Err: fs.ErrNotExist}
	if _, problems, status := notWrittenEnd(single, missing); status != "" ||
		!slices.Equal(
			problems,
			[]string{FileProblem("/s/hosts", fs.ErrNotExist, output.CopyStays)},
		) {
		t.Errorf("one file: %q, %q", problems, status)
	}
}

// REDIT_CHOOSE_COMPUTER and REDIT_CREATE ask when they are ask, in any case;
// another value is said, with the variable's own line, and ignored.
func TestAsks(t *testing.T) {
	t.Parallel()
	for _, unknown := range []func(string) string{output.UnknownChooseSetting, output.UnknownCreateSetting} {
		for value, want := range map[string]bool{"ask": true, "ASK": true, "": false, "yes": false} {
			problem := ""
			if value == "yes" {
				problem = unknown(value) + "\n"
			}
			var errs bytes.Buffer
			if got := asks(value, &errs, unknown); got != want || errs.String() != problem {
				t.Errorf("%q: %v, said %q; want %v, %q", value, got, errs.String(), want, problem)
			}
		}
	}
}

// A large reply on a slow link takes as long as it needs on redit's side,
// many times the fetch deadline; a helper that sends nothing still ends the
// wait at the deadline, and a signal ends the wait for the reply at once
// (RD-27).
func TestExchangeWaitsForProgress(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		client, server := net.Pipe()
		defer client.Close() //nolint:errcheck // a test pipe.
		raw := idle.New(client)
		conn, helper := testutil.Handshaken(
			t,
			raw,
			testutil.Slow{Conn: server, Every: fetchTimeout / 3},
		)
		ctx, cancel := context.WithCancel(t.Context())
		s := &session{ctx: ctx, conn: conn, raw: raw}
		fetch := proto.Message{Type: proto.TypeFetch}
		took := make(chan struct{}, 3) // a fetch the helper has read
		helperDone := make(chan struct{})
		defer func() {
			_ = server.Close()
			<-helperDone // the helper's slow read ends before the bubble does
		}()
		go func() { // answers the first fetch only
			defer close(helperDone)
			for answer := true; ; answer = false {
				if m, err := helper.Receive(); err != nil || m.Type != proto.TypeFetch {
					return
				}
				took <- struct{}{}
				if answer {
					_ = helper.Send(
						proto.Message{Type: proto.TypeContent, Files: testutil.BigFiles()},
					)
				}
			}
		}()
		start := time.Now()
		reply, err := s.exchange(fetch, fetchTimeout, proto.TypeContent)
		if took := time.Since(start); err != nil || len(reply.Files) != 1 || took <= fetchTimeout {
			t.Fatalf(
				"the reply took %v: %v; want it whole after more than %v",
				took,
				err,
				fetchTimeout,
			)
		}
		<-took
		start = time.Now()
		_, err = s.exchange(fetch, fetchTimeout, proto.TypeContent)
		<-took
		if waited := time.Since(
			start,
		); !errors.Is(err, os.ErrDeadlineExceeded) ||
			waited < fetchTimeout {
			t.Errorf("a helper that sent nothing: %v after %v", err, waited)
		}
		cancelled := make(chan time.Time, 1)
		go func() {
			<-took // the helper has the fetch: redit waits for the reply
			cancelled <- time.Now()
			cancel()
		}()
		_, err = s.exchange(fetch, fetchTimeout, proto.TypeContent)
		if at := <-cancelled; err == nil || time.Since(at) != 0 {
			t.Errorf("a signal during the wait for the reply: %v, %v after it", err, time.Since(at))
		}
	})
}

// A redit older than redit-local that is not the one setup installs names
// itself and how to update it; setup's own, a newer one, one the system
// cannot name, or a missing setup's redit gets the usual line.
func TestConnectProblemOfCopy(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	installed, copied := filepath.Join(dir, "installed"), filepath.Join(dir, "copied")
	for _, file := range []string{installed, copied} {
		if err := os.WriteFile(file, []byte("redit"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	info, err := os.Stat(copied)
	if err != nil {
		t.Fatal(err)
	}
	older := &proto.VersionError{Ours: 1, Theirs: 2}
	newer := &proto.VersionError{Ours: 2, Theirs: 1}
	tests := []struct {
		name               string
		program, installed string
		err                error
		want               string
	}{
		{
			"a copy",
			copied,
			installed,
			older,
			output.VersionOfCopy(older, copied, installed, ownedBy(info, 0)),
		},
		{"setup's own", installed, installed, older, ConnectProblem(older)},
		{"a newer copy", copied, installed, newer, ConnectProblem(newer)},
		{"not named", "", installed, older, ConnectProblem(older)},
		{"setup's missing", copied, filepath.Join(dir, "gone"), older, ConnectProblem(older)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ed := Editor{Program: tt.program, Places: Places{Installed: tt.installed}}
			if got := ed.connectProblem(tt.err); got != tt.want {
				t.Errorf("%q, want %q", got, tt.want)
			}
		})
	}
}

// A new file a write did not reach is said as not created, apart from the
// files that existed, whether another file failed or a signal stopped it.
func TestNotWrittenEndNew(t *testing.T) {
	t.Parallel()
	targets := []target{
		{file: "/s/a", name: "a"},
		{file: "/s/b", name: "b"},
		{file: "/s/new", name: "new", isNew: true},
	}
	_, _, status := notWrittenEnd(targets, &BatchError{File: "/s/a", Err: fs.ErrPermission})
	if want := output.NoneWrittenWithNew([]string{"b"}, []string{"new"}); status != want {
		t.Errorf("after a failure: %q, want %q", status, want)
	}
	_, _, status = notWrittenEnd(targets, &BatchError{File: "/s/b", Err: ErrStopped})
	if want := output.CancelledWithNew([]string{"a", "b"}, []string{"new"}); status != want {
		t.Errorf("after a signal: %q, want %q", status, want)
	}
}
