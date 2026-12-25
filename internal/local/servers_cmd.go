package local

import (
	"context"
	"errors"
	"io"
	"io/fs"
	"os"
	"slices"
	"strings"

	"github.com/orderofdan/redit/internal/output"
)

// A serversCmd is redit-local servers: it lists the servers whose own keys
// this computer keeps, and deletes one server's keys after asking, which
// cuts that server off at once, since the helper reads a server's key at
// each handshake (RD-99).
type serversCmd struct {
	asker

	folder string
}

// A keptServer is a server whose keys this computer keeps, its keys, and
// what it is shown as.
type keptServer struct {
	keys  []keptKey
	shown output.KeptServer
}

// RunServers is redit-local servers [remove HOST].
func RunServers(ctx context.Context, args []string, in io.Reader, out, errs io.Writer) int {
	keyFile, err := KeyFile()
	if err != nil {
		return sayProblem(errs, output.NoPlace(err))
	}
	c := serversCmd{asker: newAsker("servers", in, out, errs), folder: serverKeysFolder(keyFile)}
	defer c.reader.stop()
	return c.run(ctx, args)
}

func (c serversCmd) run(ctx context.Context, args []string) int {
	if len(args) != 0 && (len(args) != 2 || args[0] != "remove") {
		return sayProblem(c.errs, output.ServersUsage())
	}
	kept, err := keptServers(c.folder)
	if err != nil {
		return sayProblem(c.errs, output.FolderNotListed(c.folder, err))
	}
	if len(args) == 0 {
		for _, line := range output.Servers(c.folder, shownServers(kept)) {
			_ = output.Say(c.out, line) // the terminal is gone if this fails
		}
		return exitOK
	}
	i := slices.IndexFunc(
		kept,
		func(s keptServer) bool { return strings.EqualFold(s.shown.Host, args[1]) },
	)
	if i < 0 {
		return sayProblem(c.errs, output.ServerNotKept(args[1]))
	}
	return c.remove(ctx, kept[i])
}

// remove deletes a server's keys once the user agrees, holding the
// server's setup lock; a key already gone counts as removed.
func (c serversCmd) remove(ctx context.Context, s keptServer) int {
	// Not while a setup for the server runs, which may have kept a key it is
	// about to install; and a setup started meanwhile waits (RD-101). The keys
	// were listed just before: a setup keeps its key only before it installs
	// it over ssh, so none can keep one and end in between.
	lock := setupLockFile(c.folder, s.shown.Host)
	release, err := lockAt(lock, false)
	err = lockCause(err) // the line names the file
	switch {
	case errors.Is(err, errLockHeld):
		return sayProblem(c.errs, output.ServerLockHeld(s.shown.Host))
	case err != nil:
		return sayProblem(c.errs, output.ServerLockFailed(s.shown.Host, lock, err))
	}
	defer release()
	if status, ok := c.agree(ctx, output.ChangeRemoveServer(s.shown)); !ok {
		return status
	}
	var problems []string
	for _, k := range s.keys {
		if err := os.Remove(k.file); err != nil && !errors.Is(err, fs.ErrNotExist) {
			problems = append(
				problems,
				output.ServerKeyNotRemoved(s.shown.Host, k.file, k.key != nil, err),
			)
		}
	}
	if len(problems) == 0 {
		return sayDone(c.out, output.ServerRemoved(s.shown.Host, len(s.keys)))
	}
	if removed := len(s.keys) - len(problems); removed > 0 {
		_ = output.Say(c.out, output.ServerPartlyRemoved(s.shown.Host, removed, len(s.keys)))
	}
	for _, line := range problems {
		_ = output.Say(c.errs, line)
	}
	return exitFailed
}

// keptServers groups the keys kept in folder by the server's name, in any
// letter case, as ssh matches it, in the order of their names. A server is
// shown by the name its newest key was kept with, the name setup was last
// given, and since its oldest key was kept.
func keptServers(folder string) ([]keptServer, error) {
	keys, err := keptKeys(folder)
	if err != nil {
		return nil, err
	}
	var kept []keptServer
	for _, k := range keys {
		i := slices.IndexFunc(
			kept,
			func(s keptServer) bool { return strings.EqualFold(s.shown.Host, k.host) },
		)
		if i < 0 {
			kept = append(kept, keptServer{shown: output.KeptServer{Host: k.host, Since: k.made}})
			i = len(kept) - 1
		}
		s := &kept[i]
		s.keys = append(s.keys, k)
		if slices.MaxFunc(s.keys, byMade).file == k.file {
			s.shown.Host = k.host
		}
		s.shown.Since = slices.MinFunc(s.keys, byMade).made
		if k.key == nil {
			s.shown.Unusable = append(s.shown.Unusable, k.file)
		} else {
			s.shown.Keys++
		}
	}
	slices.SortFunc(kept, func(a, b keptServer) int {
		return strings.Compare(strings.ToLower(a.shown.Host), strings.ToLower(b.shown.Host))
	})
	return kept, nil
}

// byMade orders kept keys by when they were kept.
func byMade(a, b keptKey) int { return a.made.Compare(b.made) }

// shownServers is how each kept server is shown.
func shownServers(kept []keptServer) []output.KeptServer {
	shown := make([]output.KeptServer, len(kept))
	for i := range kept {
		shown[i] = kept[i].shown
	}
	return shown
}
