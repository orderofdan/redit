package core

import (
	"errors"
	"slices"
	"strings"
	"testing"
)

func TestComputerName(t *testing.T) {
	t.Parallel()
	checkStrings(t, "ComputerName", ComputerName, []stringCase{
		{"DESKTOP-AB12", "DESKTOP-AB12", "desktop-ab12"},
		{"Dans-MacBook.local", "Dans-MacBook.local", "dans-macbook"},
		{"dan_pc", "dan_pc", "dan-pc"},
		{"--a  b--", "--a  b--", "a-b"},
		{"Grüße-PC", "Grüße-PC", "gr-e-pc"},
		{"10.0.0.5", "10.0.0.5", "10-0-0-5"},
		{"Компьютер", "Компьютер", "computer"},
		{"empty", "", "computer"},
		{"...", "...", "computer"},
		{"___", "___", "computer"},
		{"too long", strings.Repeat("a", 40), strings.Repeat("a", 32)},
		{"cut before a hyphen", strings.Repeat("a", 31) + "-b", strings.Repeat("a", 31)},
	})
}

// Every computer name, from any host name, is one SocketName accepts, short
// and never empty.
func FuzzComputerName(f *testing.F) {
	for _, seed := range []string{"DESKTOP-AB12", "Dans-MacBook.local", "10.0.0.5", "Grüße", "", "---", "\xff\xfe"} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, host string) {
		name := ComputerName(host)
		if got, oneConnection, ok := SocketName(
			SocketFile(name),
		); !ok || oneConnection || got != name ||
			name == "" ||
			len(name) > maxComputerName {
			t.Errorf("ComputerName(%q) = %q", host, name)
		}
		if got, oneConnection, ok := SocketName(
			ConnectionSocketFile(name, "0123456789abcdef"),
		); !ok || !oneConnection ||
			got != name {
			t.Errorf("one connection's socket for %q gave %q, %v, %v", name, got, oneConnection, ok)
		}
	})
}

func TestCheckHost(t *testing.T) {
	t.Parallel()
	for _, host := range []string{"web1", "Web1", "web1.example.com", "10.0.0.5", "web-1_a"} {
		t.Run("accepts "+host, func(t *testing.T) {
			t.Parallel()
			if err := CheckHost(host); err != nil {
				t.Errorf("CheckHost(%q) = %v", host, err)
			}
		})
	}
	for _, host := range []string{
		"", "-oProxyCommand=x", "web 1", "web*", "!web", "a,b", "web\x00", `"web"`, "w#1", "dan@web1", "[::1]",
		`web\1`, "web\n1", "\xff", "ssh://web1", "web1/x",
	} {
		t.Run("refuses "+host, func(t *testing.T) {
			t.Parallel()
			if err := CheckHost(host); !errors.Is(err, ErrBadHost) {
				t.Errorf("CheckHost(%q) = %v, want ErrBadHost", host, err)
			}
		})
	}
}

func TestForwardLine(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name, dir, want string
		err             error
	}{
		{
			"runtime folder",
			"/run/user/1000",
			"RemoteForward /run/user/1000/redit-pc.sock 127.0.0.1:23348",
			nil,
		},
		{
			"space quoted",
			"/home/a b/.redit",
			`RemoteForward "/home/a b/.redit/redit-pc.sock" 127.0.0.1:23348`,
			nil,
		},
		{
			"percent doubled",
			"/home/50%off/.redit",
			"RemoteForward /home/50%%off/.redit/redit-pc.sock 127.0.0.1:23348",
			nil,
		},
		{"longest", "/" + strings.Repeat("d", 103-len("/redit-pc.sock")-1), "", nil},
		{
			"too long oneConnection % is doubled",
			"/%" + strings.Repeat("d", 103-len("/redit-pc.sock")-2),
			"",
			ErrLongSocketPath,
		},
		{"dollar", "/home/a${HOME}b", "", ErrBadSocketPath},
		{
			"one byte too long",
			"/" + strings.Repeat("d", 103-len("/redit-pc.sock")),
			"",
			ErrLongSocketPath,
		},
		{"single quote", "/home/o'neil/.redit", "", ErrBadSocketPath},
		{"double quote", `/home/a"b`, "", ErrBadSocketPath},
		{"backslash", `/home/a\b`, "", ErrBadSocketPath},
		{"colon", "/home/a:b", "", ErrBadSocketPath},
		{"hash", "/home/a#b", "", ErrBadSocketPath},
		{"tab", "/home/a\tb", "", ErrBadSocketPath},
		{"line break", "/home/a\nb", "", ErrBadSocketPath},
		{"not UTF-8", "/home/\xff", "", ErrBadSocketPath},
		{"relative", "home/dan", "", ErrBadSocketPath},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := ForwardLine(tt.dir, "pc", 23348)
			if !errors.Is(err, tt.err) || tt.want != "" && got != tt.want ||
				err == nil && got == "" {
				t.Errorf("got %q, %v; want %q, %v", got, err, tt.want, tt.err)
			}
		})
	}
}

func TestSetHostBlock(t *testing.T) {
	t.Parallel()
	lines := []string{"RemoteForward /run/user/1000/redit-pc.sock 127.0.0.1:23348"}
	block := "# redit-local setup: begin web1\n# Lines between these markers are replaced when redit-local setup runs again.\nHost web1\n    " + lines[0] +
		"\n# redit-local setup: end web1\n"
	user := "Host web1\n    User dan\n\nHost *\n    ServerAliveInterval 30\n"
	other := "# redit-local setup: begin web10\nHost web10\n    RemoteForward /x 127.0.0.1:1\n# redit-local setup: end web10\n"
	tests := []struct {
		name, config, want string
		changed            bool
	}{
		{"empty", "", block, true},
		{"after the user's lines", user, user + "\n" + block, true},
		{"no final line ending", "Host a", "Host a\n\n" + block, true},
		{"already there", user + "\n" + block, user + "\n" + block, false},
		{
			"replaced in place",
			"x\n" + strings.Replace(block, "23348", "1", 1) + "y\n",
			"x\n" + block + "y\n",
			true,
		},
		{"a longer host's block kept", other, other + "\n" + block, true},
		{
			"CRLF kept",
			"Host a\r\n",
			"Host a\r\n\r\n" + strings.ReplaceAll(block, "\n", "\r\n"),
			true,
		},
		{
			"end marker at the end without a line ending",
			strings.TrimSuffix(block, "\n"),
			block,
			true,
		},
		{
			"indented markers found",
			"  # redit-local setup: begin web1 \nHost web1\n# redit-local setup: end web1\t\n",
			block,
			true,
		},
		{
			"a user's line inside the block replaced",
			strings.Replace(block, "Host web1\n", "Host web1\n    User dan\n", 1),
			block,
			true,
		},
		{
			"mixed line endings settle",
			"a\r\nb\n",
			"a\r\nb\n\r\n" + strings.ReplaceAll(block, "\n", "\r\n"),
			true,
		},
		{"bytes that are not UTF-8 kept", "# caf\xe9\n", "# caf\xe9\n\n" + block, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, changed, err := SetHostBlock(tt.config, "web1", lines, false)
			if err != nil || got != tt.want || changed != tt.changed {
				t.Errorf("got %q, %v, %v\nwant %q, %v", got, changed, err, tt.want, tt.changed)
			}
			if again, changedAgain, _ := SetHostBlock(got, "web1", lines, false); again != got ||
				changedAgain {
				t.Error("a second run changed the config")
			}
		})
	}
}

// A config setup cannot safely change is left as it was, with the reason.
func TestSetHostBlockRefuses(t *testing.T) {
	t.Parallel()
	lines := []string{"RemoteForward /x 127.0.0.1:1"}
	block := "# redit-local setup: begin web1\nHost web1\n# redit-local setup: end web1\n"
	tests := []struct {
		name, config, host string
		want               error
	}{
		{
			"begin without end",
			"# redit-local setup: begin web1\nHost web1\n",
			"web1",
			ErrBrokenBlock,
		},
		{"end without begin", "# redit-local setup: end web1\n", "web1", ErrBrokenBlock},
		{"two blocks", block + block, "web1", ErrBrokenBlock},
		{"two ends", block + "# redit-local setup: end web1\n", "web1", ErrBrokenBlock},
		{"UTF-16", "H\x00o\x00s\x00t\x00", "web1", ErrConfigEncoding},
		{"byte order mark", "\uFEFFHost a\n", "web1", ErrConfigEncoding},
		{"lone carriage return", "Host a\rUser b\r", "web1", ErrConfigEncoding},
		{"bad host", "", "dan@web1", ErrBadHost},
		{"host with a line break", "", "web1\nHost *", ErrBadHost},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got, _, err := SetHostBlock(
				tt.config,
				tt.host,
				lines,
				false,
			); !errors.Is(
				err,
				tt.want,
			) ||
				got != tt.config {
				t.Errorf("error %v, want %v; config %q", err, tt.want, got)
			}
		})
	}
}

// For any config setup can change, a second run changes nothing, a config
// without redit's block keeps every byte before the block, and a refusal
// leaves the config as it was.
func FuzzSetHostBlock(f *testing.F) {
	lines := []string{"RemoteForward /run/user/1000/redit-pc.sock 127.0.0.1:23348"}
	for _, seed := range []string{
		"", "Host a\n", "Host a\r\nUser b\r\n", "x\r", "# redit-local setup: end web1\n",
		"# redit-local setup: begin web1\nHost web1\n# redit-local setup: end web1",
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, config string) {
		got, _, err := SetHostBlock(config, "web1", lines, false)
		if err != nil {
			if got != config {
				t.Errorf("a refusal changed the config: %v", err)
			}
			return
		}
		if again, changed, err := SetHostBlock(got, "web1", lines, false); err != nil || changed ||
			again != got {
			t.Errorf("a second run on %q changed it: %v", got, err)
		}
		if !strings.Contains(config, blockBegin) && !strings.HasPrefix(got, config) {
			t.Errorf("%q lost its own text: %q", config, got)
		}
	})
}

// With tags, the block starts with a Match line that skips connections of
// redit-local ssh, and a second run in the other form replaces the block.
func TestSetHostBlockTagged(t *testing.T) {
	t.Parallel()
	lines := []string{"RemoteForward /run/user/1000/redit-pc.sock 127.0.0.1:23348"}
	head := "# redit-local setup: begin web1\n# Lines between these markers are replaced when redit-local setup runs again.\n"
	tail := "    " + lines[0] + "\n# redit-local setup: end web1\n"
	tagged := head + "Match originalhost web1 !tagged redit-local-ssh\n" + tail
	plain := head + "Host web1\n" + tail
	if got, changed, err := SetHostBlock(
		"",
		"web1",
		lines,
		true,
	); err != nil || !changed ||
		got != tagged {
		t.Errorf("tagged: %q, %v, %v", got, changed, err)
	}
	if got, changed, err := SetHostBlock(
		plain,
		"web1",
		lines,
		true,
	); err != nil || !changed ||
		got != tagged {
		t.Errorf("Host form to Match form: %q, %v, %v", got, changed, err)
	}
	if got, changed, err := SetHostBlock(
		tagged,
		"web1",
		lines,
		false,
	); err != nil || !changed ||
		got != plain {
		t.Errorf("Match form to Host form: %q, %v, %v", got, changed, err)
	}
}

func TestTagsWork(t *testing.T) {
	t.Parallel()
	for version, want := range map[string]bool{
		"OpenSSH_10.3p1, OpenSSL 3.5.7 9 Jun 2026":  true,
		"OpenSSH_for_Windows_9.5p2, LibreSSL 3.8.2": true,
		"OpenSSH_9.4p1 Ubuntu-1":                    true,
		"OpenSSH_9.3p2, OpenSSL 3.0.13":             false,
		"OpenSSH_8.9p1 Ubuntu-3ubuntu0.10":          false,
		"OpenSSH_for_Windows_8.1p1, LibreSSL 3.0.2": false,
		"OpenSSH_9.8p1, LibreSSL 3.3.6":             true,
		"OpenSSH_10.0":                              true,
		"OpenSSH_9.3":                               false,
		"OpenSSH_9.2p1 Debian-2+deb12u3":            false,
		"Sun_SSH_1.1":                               false,
		"":                                          false,
	} {
		if got := TagsWork(version); got != want {
			t.Errorf("TagsWork(%q) = %v, want %v", version, got, want)
		}
	}
}

func TestHasTaggedBlock(t *testing.T) {
	t.Parallel()
	lines := []string{"RemoteForward /x 127.0.0.1:1"}
	tagged, _, _ := SetHostBlock("Host a\n", "web1", lines, true)
	plain, _, _ := SetHostBlock("Match originalhost web1 !tagged x\n", "web1", lines, false)
	if !HasTaggedBlock(tagged, "web1") || HasTaggedBlock(tagged, "web10") ||
		HasTaggedBlock(plain, "web1") ||
		HasTaggedBlock("Host a\n", "web1") {
		t.Error("HasTaggedBlock does not tell the forms apart")
	}
}

func TestHasHostBlock(t *testing.T) {
	t.Parallel()
	config, _, _ := SetHostBlock(
		"Host a\n",
		"web1",
		[]string{"RemoteForward /x 127.0.0.1:1"},
		false,
	)
	if !HasHostBlock(config, "web1") || HasHostBlock(config, "web10") ||
		HasHostBlock("Host a\n", "web1") {
		t.Error("HasHostBlock does not tell the blocks apart")
	}
}

func TestSetupHosts(t *testing.T) {
	t.Parallel()
	config := "Host *\n  User u\n# redit-local setup: begin web1\nHost web1\n# redit-local setup: end web1\n" +
		"  # redit-local setup: begin db.example\n# redit-local setup: end db.example\n" +
		"# redit-local setup: begin web1\n"
	if got := SetupHosts(config); !slices.Equal(got, []string{"web1", "db.example"}) {
		t.Errorf("SetupHosts = %q", got)
	}
	if got := SetupHosts("Host a\n"); got != nil {
		t.Errorf("no blocks: %q", got)
	}
}

func TestForwards(t *testing.T) {
	t.Parallel()
	resolved := "\nuser dan\nremoteforward /run/user/1000/redit-pc.sock [127.0.0.1]:23348\n" +
		"remoteforward /home/u/.redit/redit-pc.sock 127.0.0.1:2345\n" +
		"remoteforward /tmp/x.sock [10.0.0.1]:22\nremoteforward 8080 [localhost]:80\nremoteforward bad\n"
	want := []Forward{
		{Socket: "/run/user/1000/redit-pc.sock", Port: 23348},
		{Socket: "/home/u/.redit/redit-pc.sock", Port: 2345},
		{Socket: "8080", Port: 80},
	}
	if got := Forwards(resolved); !slices.Equal(got, want) {
		t.Errorf("Forwards = %+v, want %+v", got, want)
	}
}
