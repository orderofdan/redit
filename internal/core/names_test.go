package core

import (
	"slices"
	"strings"
	"testing"
)

func TestSafeName(t *testing.T) {
	t.Parallel()
	tests := []stringCase{
		{"plain", "nginx.conf", "nginx.conf"},
		{"dot file", ".bashrc", ".bashrc"},
		{"no extension", "hosts", "hosts"},
		{"colon", "a:b.conf", "a_b.conf"},
		{"every refused character", `<>:"/\|?*`, "_________"},
		{"control character", "a\tb", "a_b"},
		{"trailing dot", "notes.", "notes_"},
		{"trailing spaces", "notes  ", "notes__"},
		{"reserved", "CON", "CON_"},
		{"reserved in lower case", "nul.txt", "nul_.txt"},
		{"reserved before the first dot", "aux.tar.gz", "aux_.tar.gz"},
		{"reserved with a digit", "COM1.log", "COM1_.log"},
		{"reserved with a superscript", "lpt²", "lpt²_"},
		{"console", "CONIN$", "CONIN$_"},
		{"not reserved", "console.log", "console.log"},
		{"COM0 is allowed", "COM0", "COM0"},
		{"empty", "", "_"},
		{"only dots", "..", "__"},
		{"non-ASCII kept", "café.conf", "café.conf"},
		{"bytes that are not UTF-8", "caf\xe9.conf", "caf_.conf"},
		{"reserved with a space before the dot", "CON .txt", "CON _.txt"},
		{
			"too long, extension kept",
			strings.Repeat("a", 300) + ".conf",
			strings.Repeat("a", 145) + ".conf",
		},
		{
			"a cut ending in a space",
			strings.Repeat("a", 149) + " " + strings.Repeat("b", 10),
			strings.Repeat("a", 149) + "_",
		},
		{
			"a cut ending in a dot",
			strings.Repeat("a", 149) + "." + strings.Repeat("e", 20),
			strings.Repeat("a", 149) + "_",
		},
		{
			"a very long name",
			strings.Repeat("x", 1<<20) + ".conf",
			strings.Repeat("x", 145) + ".conf",
		},
		{"too long, no extension", strings.Repeat("b", 200), strings.Repeat("b", 150)},
		{"too long in UTF-16", strings.Repeat("😀", 100), strings.Repeat("😀", 75)},
		{
			"a long extension is cut too",
			"a." + strings.Repeat("e", 200),
			"a." + strings.Repeat("e", 148),
		},
	}
	checkStrings(t, "SafeName", SafeName, tests)
}

func TestSocketName(t *testing.T) {
	t.Parallel()
	tests := []struct {
		file, name        string
		oneConnection, ok bool
	}{
		{"redit-pc.sock", "pc", false, true},
		{"redit-bob-laptop2.sock", "bob-laptop2", false, true},
		{"redit-pc.0123456789abcdef.sock", "pc", true, true},
		{"redit-bob-laptop2.ffffffffffffffff.sock", "bob-laptop2", true, true},
		{"redit-.sock", "", false, false},
		{"redit-PC.sock", "PC", false, false},
		{"redit-a.b.sock", "a", true, false},
		{"redit-pc.0123456789ABCDEF.sock", "pc", true, false},
		{"redit-pc.0123456789abcde.sock", "pc", true, false},
		{"redit-pc.0123456789abcdef0.sock", "pc", true, false},
		{"redit-pc.0123456789abcdef.x.sock", "pc", true, false},
		{"redit-.0123456789abcdef.sock", "", true, false},
		{"redit-pc.socket", "", false, false},
		{"pc.sock", "", false, false},
		{"redit--x.sock", "-x", false, false},
	}
	for _, tt := range tests {
		name, oneConnection, ok := SocketName(tt.file)
		if ok != tt.ok || ok && (name != tt.name || oneConnection != tt.oneConnection) {
			t.Errorf(
				"SocketName(%q) = %q, %v, %v; want %q, %v, %v",
				tt.file,
				name,
				oneConnection,
				ok,
				tt.name,
				tt.oneConnection,
				tt.ok,
			)
		}
	}
}

// uname -s and -m name a server's system and processor in each system's own
// way; Go's names come back for those redit is built for, and nothing for
// the others.
func TestServerTarget(t *testing.T) {
	t.Parallel()
	tests := []struct {
		system, machine, goos, arch string
		ok                          bool
	}{
		{"Linux", "x86_64", "linux", "amd64", true},
		{"Linux", "aarch64", "linux", "arm64", true},
		{"Darwin", "x86_64", "darwin", "amd64", true},
		{"Darwin", "arm64", "darwin", "arm64", true},
		{"FreeBSD", "amd64", "freebsd", "amd64", true},
		{"FreeBSD", "arm64", "freebsd", "arm64", true},
		{"Linux", "armv7l", "", "", false},
		{"OpenBSD", "amd64", "", "", false},
		{"SunOS", "i86pc", "", "", false},
	}
	for _, tt := range tests {
		t.Run(tt.system+" "+tt.machine, func(t *testing.T) {
			t.Parallel()
			goos, arch, ok := ServerTarget(tt.system, tt.machine)
			if goos != tt.goos || arch != tt.arch || ok != tt.ok {
				t.Errorf("%q %q %v", goos, arch, ok)
			}
		})
	}
}

// Every build dist makes is one some uname answer picks, and no system other
// than those built for is taken.
func TestServerTargetsBuilt(t *testing.T) {
	t.Parallel()
	picked := map[string]bool{}
	for _, system := range []string{"Linux", "Darwin", "FreeBSD", "OpenBSD", "NetBSD", "SunOS"} {
		for _, machine := range []string{"x86_64", "amd64", "aarch64", "arm64", "armv7l"} {
			if goos, arch, ok := ServerTarget(system, machine); ok {
				picked[ReditProgram(goos, arch)] = true
			}
		}
		if goos, ok := ServerSystem(system); ok && !slices.Contains(ServerSystems, goos) {
			t.Errorf("%s is taken as %s, which nothing is built for", system, goos)
		}
	}
	for _, goos := range ServerSystems {
		for _, arch := range ServerArchitectures {
			if !picked[ReditProgram(goos, arch)] {
				t.Errorf("%s/%s is built but never picked", goos, arch)
			}
		}
	}
}

func TestDisplayNames(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		files []string
		want  []string
	}{
		{"one", []string{"/etc/hosts"}, []string{"hosts"}},
		{"different", []string{"/etc/a.conf", "b.conf"}, []string{"a.conf", "b.conf"}},
		{
			"same base name",
			[]string{"/etc/a.d/override.conf", "/etc/hosts", "/etc/b.d/override.conf"},
			[]string{"/etc/a.d/override.conf", "hosts", "/etc/b.d/override.conf"},
		},
		{"a folder's slash", []string{"dir/x/"}, []string{"x"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := DisplayNames(tt.files); !slices.Equal(got, tt.want) {
				t.Errorf("DisplayNames(%q) = %q, want %q", tt.files, got, tt.want)
			}
		})
	}
}

// The copies seen on Debian 13 (docs/research/editor-callers.md) lead to
// their real files; a file that cannot be told keeps no Copy, and sudoedit's
// files are named only when every one pairs with its argument in order.
func TestCopiesOf(t *testing.T) {
	t.Parallel()
	systemctl := []string{"systemctl", "--user", "edit", "dbus.service"}
	drop := "/etc/systemd/system/ssh.service.d/.#override.conf6a8f5d40485a762e"
	sudoedit := []string{"sudoedit", "-n", "/root/.rd39rc", "/root/rd39.tar.gz", "/etc/hostname"}
	edited := []string{
		"/var/tmp/UO5OxJR1.rd39rc",
		"/var/tmp/rd39.tarfkicr9UQ.gz",
		"/var/tmp/hostnameAb3dE6gH",
	}
	none := Copy{}
	cron := Copy{Real: "crontab", Caller: "crontab"}
	tests := []struct {
		name          string
		files, parent []string
		want          []Copy
	}{
		{
			"systemctl drop-in",
			[]string{drop},
			systemctl,
			[]Copy{
				{Real: "/etc/systemd/system/ssh.service.d/override.conf", Caller: "systemctl edit"},
			},
		},
		{
			"systemctl full",
			[]string{"/home/u/.config/systemd/user/.#dbus.service3090eb4641548ccf"},
			systemctl,
			[]Copy{{Real: "/home/u/.config/systemd/user/dbus.service", Caller: "systemctl edit"}},
		},
		{
			"a leftover of systemd's form, another parent",
			[]string{drop},
			[]string{"bash"},
			[]Copy{none},
		},
		{
			"systemctl, not hexadecimal",
			[]string{"/etc/x/.#a.confZZZZZZZZZZZZZZZZ"},
			systemctl,
			[]Copy{none},
		},
		{"systemctl, too short", []string{"/etc/x/.#0123456789abcdef"}, systemctl, []Copy{none}},
		{
			"sudoedit: a dotfile, two dots, no dot", edited, sudoedit,
			[]Copy{
				{Real: "/root/.rd39rc", Caller: "sudoedit"},
				{Real: "/root/rd39.tar.gz", Caller: "sudoedit"},
				{Real: "/etc/hostname", Caller: "sudoedit"},
			},
		},
		{
			"sudoedit: the same name in two folders",
			[]string{"/var/tmp/sameihiqXx5Z.conf", "/var/tmp/same7e6lmLXt.conf"},
			[]string{"sudoedit", "/root/a/same.conf", "/root/b/same.conf"},
			[]Copy{
				{Real: "/root/a/same.conf", Caller: "sudoedit"},
				{Real: "/root/b/same.conf", Caller: "sudoedit"},
			},
		},
		{
			"sudoedit: an option's value named like the file",
			[]string{"/var/tmp/rootAb3dE6gH"},
			[]string{"sudoedit", "-u", "root", "/etc/hosts"},
			[]Copy{none},
		},
		{
			"sudo with -e among short options",
			[]string{"/var/tmp/hostnameAb3dE6gH"},
			[]string{"/usr/bin/sudo", "-ne", "/etc/hostname"},
			[]Copy{{Real: "/etc/hostname", Caller: "sudoedit"}},
		},
		{
			"sudoedit: one pair does not fit, so none is named",
			[]string{"/var/tmp/hostnameAb3dE6gH", "/var/tmp/other"},
			[]string{"sudoedit", "/etc/hostname", "/etc/hosts"},
			[]Copy{none, none},
		},
		{
			"sudoedit, seven letters",
			[]string{"/var/tmp/hostnameAb3dE6g"},
			sudoedit[:3],
			[]Copy{none},
		},
		{
			"another parent",
			[]string{"/var/tmp/hostnameAb3dE6gH"},
			[]string{"git", "/etc/hostname"},
			[]Copy{none},
		},
		{"no parent", []string{"/var/tmp/hostnameAb3dE6gH"}, nil, []Copy{none}},
		{
			"crontab -e on macOS and FreeBSD, whose command line cannot be read",
			[]string{"/tmp/crontab.Ab3dE6gH9z"},
			nil,
			[]Copy{{Real: "crontab", Caller: "crontab"}},
		},
		{
			"crontab's copy among others",
			[]string{"/etc/hosts", "/tmp/crontab.0123456789"},
			[]string{"crontab", "-e"},
			[]Copy{none, {Real: "crontab", Caller: "crontab"}},
		},
		{
			"Debian's crontab, whose copy already has the name",
			[]string{"/tmp/crontab.Ab3dE6/crontab"},
			[]string{"crontab", "-e"},
			[]Copy{none},
		},
		{
			"cronie's and dcron's crontab, through dash, which keeps its process",
			[]string{"/tmp/crontab.u3Xk9Q"},
			[]string{"/bin/sh", "-c", "/home/u/.local/bin/redit /tmp/crontab.u3Xk9Q"},
			[]Copy{cron},
		},
		{
			"cronie's crontab, through bash, which hands over",
			[]string{"/tmp/crontab.u3Xk9Q"},
			[]string{"crontab", "-e"},
			[]Copy{cron},
		},
		{
			"a file of the form, named in the user's shell",
			[]string{"/tmp/crontab.backup"},
			[]string{"-bash"},
			[]Copy{none},
		},
		{
			"a file of macOS's form, named in zsh",
			[]string{"/tmp/crontab.1766400000"},
			[]string{"-zsh"},
			[]Copy{none},
		},
		{
			"a shell's command naming another file",
			[]string{"/tmp/crontab.u3Xk9Q"},
			[]string{"/bin/sh", "-c", "redit /tmp/crontab.u3Xk9Q.old"},
			[]Copy{none},
		},
		{
			"a crontab form under sudoedit",
			[]string{"/tmp/crontab.u3Xk9Q"},
			[]string{"sudoedit", "/etc/hosts"},
			[]Copy{none},
		},
		{
			"BusyBox's crontab, another spool folder",
			[]string{"/etc/crontabs.4242"},
			[]string{"crontab", "-e"},
			[]Copy{cron},
		},
		{
			"crontab by its path",
			[]string{"/tmp/crontab.u3Xk9Q"},
			[]string{"/usr/bin/crontab", "-e"},
			[]Copy{cron},
		},
		{
			"BusyBox's crontab, run as busybox crontab",
			[]string{"/var/spool/cron/crontabs.4242"},
			[]string{"busybox", "crontab", "-e"},
			[]Copy{cron},
		},
		{
			"another BusyBox applet",
			[]string{"/var/spool/cron/crontabs.4242"},
			[]string{"busybox", "vi"},
			[]Copy{none},
		},
		{
			"a shell without -c",
			[]string{"/tmp/crontab.u3Xk9Q"},
			[]string{"sh", "-x", "redit /tmp/crontab.u3Xk9Q"},
			[]Copy{none},
		},
		{
			"not a shell, with -c",
			[]string{"/tmp/crontab.u3Xk9Q"},
			[]string{"python3", "-c", "redit /tmp/crontab.u3Xk9Q"},
			[]Copy{none},
		},
		{
			"the user's own sh -c, a known limit",
			[]string{"/tmp/crontab.backup"},
			[]string{"sh", "-c", "redit /tmp/crontab.backup"},
			[]Copy{cron},
		},
		{
			"BusyBox's form, eleven digits",
			[]string{"/var/spool/cron/crontabs.12345678901"},
			nil,
			[]Copy{none},
		},
		{"systemd-cron's form, not a letter", []string{"/tmp/crontab_u3Xk9-"}, nil, []Copy{none}},
		{"systemd-cron's crontab", []string{"/tmp/crontab_u3Xk9Q"}, nil, []Copy{cron}},
		{
			"BusyBox's crontab",
			[]string{"/var/spool/cron/crontabs.4242"},
			[]string{"crontab", "-e"},
			[]Copy{cron},
		},
		{"crontab's form, five letters", []string{"/tmp/crontab.u3Xk9"}, nil, []Copy{none}},
		{"crontab's form, seven letters", []string{"/tmp/crontab.u3Xk9Qa"}, nil, []Copy{none}},
		{
			"systemd-cron's form, ten letters",
			[]string{"/tmp/crontab_Ab3dE6gH9z"},
			nil,
			[]Copy{none},
		},
		{
			"systemd-cron's form, another folder",
			[]string{"/var/tmp/crontab_u3Xk9Q"},
			nil,
			[]Copy{none},
		},
		{"BusyBox's form, no number", []string{"/var/spool/cron/crontabs."}, nil, []Copy{none}},
		{
			"BusyBox's form, not a number",
			[]string{"/var/spool/cron/crontabs.new"},
			nil,
			[]Copy{none},
		},
		{"BusyBox's spool folder itself", []string{"/var/spool/cron/crontabs"}, nil, []Copy{none}},
		{"crontab's form, nine letters", []string{"/tmp/crontab.Ab3dE6gH9"}, nil, []Copy{none}},
		{"crontab's form, eleven letters", []string{"/tmp/crontab.Ab3dE6gH9zX"}, nil, []Copy{none}},
		{"crontab's form, not a letter", []string{"/tmp/crontab.Ab3dE6gH9_"}, nil, []Copy{none}},
		{
			"crontab's form, another folder",
			[]string{"/var/tmp/crontab.Ab3dE6gH9z"},
			nil,
			[]Copy{none},
		},
		{
			"more files than arguments",
			[]string{"/a", "/b"},
			[]string{"sudoedit"},
			[]Copy{none, none},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := CopiesOf(tt.files, tt.parent); !slices.Equal(got, tt.want) {
				t.Errorf("CopiesOf(%q, %q) = %+v, want %+v", tt.files, tt.parent, got, tt.want)
			}
		})
	}
}

func TestOpenAppName(t *testing.T) {
	t.Parallel()
	tests := []struct {
		command []string
		name    string
		ok      bool
	}{
		{[]string{"open", "-a", "TextEdit"}, "TextEdit", true},
		{[]string{"/usr/bin/open", "-n", "-a", "/Applications/BBEdit.app/"}, "BBEdit", true},
		{[]string{"open", "-a", "/Applications/Sublime Text.app"}, "Sublime Text", true},
		{[]string{"open", "-a", "TextEdit.APP"}, "TextEdit", true},
		{[]string{"open", "-b", "com.barebones.bbedit", "--args", "-a", "x"}, "", false},
		{[]string{"open", "-a", "-n"}, "", false},
		{[]string{"open", "-t"}, "", false},
		{[]string{"open", "-a"}, "", false},
		{[]string{"open", "-a", "/"}, "", false},
		{[]string{"/usr/local/bin/code", "--wait"}, "", false},
		{nil, "", false},
	}
	for _, tt := range tests {
		if name, ok := OpenAppName(tt.command); name != tt.name || ok != tt.ok {
			t.Errorf("OpenAppName(%q) = %q, %v; want %q, %v", tt.command, name, ok, tt.name, tt.ok)
		}
	}
}

func TestFolderToMake(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct{ folder, link, target, want string }{
		{"/srv/site", "/srv/site", "/srv/releases/5", "/srv/releases/5"},
		{"/srv/site/conf", "/srv/site", "/srv/releases/5", "/srv/releases/5/conf"},
		{"/srv/site/conf/", "/srv/site", "/srv/releases/5", "/srv/releases/5/conf"},
		{"/srv/site//conf", "/srv/site", "/srv/releases/5", "/srv/releases/5/conf"},
		{"/srv/site/..", "/srv/site", "/srv/releases/5", "/srv/releases/5/.."},
		{"/srv/site/sub/..", "/srv/site", "/srv/releases/5", "/srv/releases/5/sub/.."},
		{"/srv/site/../x", "/srv/site", "/srv/releases/5", "/srv/releases/5/../x"},
		{"site/conf", "site", "releases/5", "releases/5/conf"},
		{"/srv/site/conf", "/srv/site", "", ""},
	} {
		if got := FolderToMake(tt.folder, tt.link, tt.target); got != tt.want {
			t.Errorf(
				"FolderToMake(%q, %q, %q) = %q, want %q",
				tt.folder,
				tt.link,
				tt.target,
				got,
				tt.want,
			)
		}
	}
}
