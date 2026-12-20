package local

import (
	"context"
	"crypto/rand"
	"errors"
	"io"
	"io/fs"
	"net"
	"os"
	"path"
	"slices"
	"strconv"
	"time"

	"github.com/orderofdan/redit/internal/core"
	"github.com/orderofdan/redit/internal/output"
	"github.com/orderofdan/redit/internal/proto"
)

// How long doctor waits for redit-local run to accept and to pass the
// handshake on this computer.
const (
	doctorDialTimeout      = 2 * time.Second
	doctorHandshakeTimeout = 5 * time.Second
)

// A Doctor is redit-local doctor: it checks this computer, one line for each
// check, OK or a problem with how to fix it, without changing anything: the
// settings, the editor, this computer's key, redit-local run answering on the
// port, and, for each server setup wrote into the SSH config, that ssh
// forwards this computer's socket there to the port.
type Doctor struct {
	SettingsFile string
	KeyFile      string
	ConfigFile   string
	Name         string                                                 // this computer's name
	Resolve      func(ctx context.Context, host string) (string, error) // what ssh -G HOST prints
	Out          io.Writer
	Errors       io.Writer
	problems     int
	portKnown    bool // the settings gave the port, so setup can read them too
}

// Run runs the checks and gives 0 when all are OK, 1 otherwise.
func (d *Doctor) Run(ctx context.Context) int {
	d.check(ctx)
	return d.finish(ctx)
}

// check runs the checks of this computer, in order, until a stop. With
// settings that lose the port, the checks that need it wait for the fix.
func (d *Doctor) check(ctx context.Context) {
	settings, portKnown := d.settings()
	d.portKnown = portKnown
	key, haveKey := d.key()
	switch {
	case ctx.Err() != nil:
		return
	case !portKnown:
		d.say(output.DoctorPortUnknown(d.SettingsFile))
		return
	case haveKey:
		d.helper(ctx, settings.Port, key)
	}
	if ctx.Err() == nil {
		d.forwards(ctx, settings.Port)
	}
}

// RunWithServer is doctor HOST: the checks of this computer, then the
// server's, through the setup server gives in check mode, which says each
// change setup would offer and changes nothing. With settings setup cannot
// read, the server waits for their fix.
func (d *Doctor) RunWithServer(ctx context.Context, host string, server func() (*Setup, bool)) int {
	d.check(ctx)
	switch {
	case ctx.Err() != nil:
	case !d.portKnown:
		d.say(output.DoctorServerSkipped(host))
	default:
		s, ok := server()
		if ok {
			s.Check = true
			ok = s.Run(ctx) == exitOK
		}
		if !ok {
			d.problems++
		}
	}
	return d.finish(ctx)
}

// finish says how the checks went, or that they were stopped, and gives the
// exit status.
func (d *Doctor) finish(ctx context.Context) int {
	switch {
	case ctx.Err() != nil:
		d.say(output.DoctorCancelled())
		return exitFailed
	case d.problems > 0:
		d.say(output.DoctorDone(d.problems))
		return exitFailed
	default:
		d.say(output.DoctorDone(0))
		return exitOK
	}
}

// settings reads the settings and checks the editor they choose. It gives
// whether the port is known: a problem only with the editor still gives it.
func (d *Doctor) settings() (Settings, bool) {
	s, err := LoadSettings(d.SettingsFile)
	settingsErr, isSettingsErr := errors.AsType[*SettingsError](err)
	switch {
	case isSettingsErr:
		d.problem(settingsErr.Problem())
		return s, settingsErr.editorOnly()
	case err != nil:
		d.problem(startProblem(err, d.SettingsFile))
		return s, false
	}
	_, statErr := os.Stat(d.SettingsFile)
	d.say(output.DoctorSettings(d.SettingsFile, statErr == nil))
	d.editor(s)
	return s, true
}

// editor finds the chosen editor's program, as starting it would, without
// starting it.
func (d *Doctor) editor(s Settings) {
	rule := s.ChosenEditor()
	program, err := rule.Locate()
	if launchErr, ok := errors.AsType[*LaunchError](err); ok {
		d.problem(launchErr.Problem(d.SettingsFile))
		return
	}
	d.say(output.DoctorEditor(rule.Display, program))
}

// key reads this computer's key.
func (d *Doctor) key() ([]byte, bool) {
	key, err := ReadKey(d.KeyFile)
	if err != nil {
		d.problem(startProblem(err, d.SettingsFile))
		return nil, false
	}
	d.say(output.DoctorKey(d.KeyFile))
	return key, true
}

// helper checks that redit-local run answers on the port, by passing the
// handshake as redit would and closing without a session, which the helper
// takes as no session. When nothing answers, it checks that the port could
// be listened on, which names a port Windows keeps or one taken.
func (d *Doctor) helper(ctx context.Context, port int, key []byte) {
	dialer := net.Dialer{Timeout: doctorDialTimeout}
	raw, err := dialer.DialContext(ctx, "tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(port)))
	if err != nil {
		ln, listenErr := Listen(ctx, port)
		switch {
		case ctx.Err() != nil:
		case listenErr != nil:
			d.problem(startProblem(listenErr, d.SettingsFile))
		default:
			_ = ln.Close() // only a check
			d.problem(output.DoctorHelperNotRunning(port))
		}
		return
	}
	defer raw.Close() //nolint:errcheck // only a check.
	stop := context.AfterFunc(ctx, func() { _ = raw.SetDeadline(time.Now()) })
	defer stop()
	_ = raw.SetDeadline(time.Now().Add(doctorHandshakeTimeout))
	_, err = proto.HandshakeRedit(raw, key, rand.Reader)
	version, isVersion := errors.AsType[*proto.VersionError](err)
	switch {
	case err == nil:
		d.say(output.DoctorHelper(port))
	case ctx.Err() != nil:
	case errors.Is(err, proto.ErrWrongKey):
		d.problem(output.DoctorHelperWrongKey(port))
	case isVersion:
		d.problem(output.DoctorHelperVersion(port, version))
	default:
		d.problem(output.PortInUse(port, d.SettingsFile))
	}
}

// forwards checks, for each server with setup's lines in the SSH config,
// that ssh forwards this computer's socket there to the port.
func (d *Doctor) forwards(ctx context.Context, port int) {
	config, err := os.ReadFile(d.ConfigFile)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		d.problem(output.DoctorConfigUnreadable(d.ConfigFile, err))
		return
	}
	hosts := core.SetupHosts(string(config))
	if len(hosts) == 0 {
		d.problem(output.DoctorNoServers(d.ConfigFile))
		return
	}
	for _, host := range hosts {
		resolved, err := d.Resolve(ctx, host)
		switch {
		case ctx.Err() != nil:
			return
		case err != nil:
			d.problem(output.DoctorResolveFailed(host, sshSaid(err)))
			continue
		}
		ours := func(f core.Forward) bool {
			return path.Base(f.Socket) == core.SocketFile(d.Name) && f.Port == port
		}
		if slices.ContainsFunc(core.Forwards(resolved), ours) {
			d.say(output.DoctorForward(host, port))
		} else {
			d.problem(output.DoctorNoForward(host, port))
		}
	}
}

func (d *Doctor) say(line string) {
	_ = output.Say(d.Out, line) // the terminal is gone if this fails
}

func (d *Doctor) problem(line string) {
	d.problems++
	_ = output.Say(d.Errors, line) // as for say
}
