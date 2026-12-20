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
		file, name string
		ok         bool
	}{
		{"redit-pc.sock", "pc", true},
		{"redit-dan-laptop2.sock", "dan-laptop2", true},
		{"redit-.sock", "", false},
		{"redit-PC.sock", "PC", false},
		{"redit-a.b.sock", "a.b", false},
		{"redit-pc.socket", "", false},
		{"pc.sock", "", false},
		{"redit--x.sock", "-x", false},
	}
	for _, tt := range tests {
		if name, ok := SocketName(tt.file); ok != tt.ok || ok && name != tt.name {
			t.Errorf("SocketName(%q) = %q, %v; want %q, %v", tt.file, name, ok, tt.name, tt.ok)
		}
	}
}

func TestLinuxArch(t *testing.T) {
	t.Parallel()
	tests := []struct {
		machine, want string
		ok            bool
	}{
		{"x86_64", "amd64", true},
		{"amd64", "", false},
		{"aarch64", "arm64", true},
		{"arm64", "", false},
		{"aarch64_be", "", false},
		{"armv7l", "", false},
		{"i686", "", false},
		{"", "", false},
	}
	for _, tt := range tests {
		t.Run(tt.machine, func(t *testing.T) {
			t.Parallel()
			if got, ok := LinuxArch(tt.machine); got != tt.want || ok != tt.ok {
				t.Errorf("LinuxArch(%q) = %q, %v", tt.machine, got, ok)
			}
		})
	}
}

// Every processor redit is built for has a uname name that maps to it.
func TestLinuxArchitectures(t *testing.T) {
	t.Parallel()
	for _, arch := range LinuxArchitectures {
		found := false
		for _, machine := range []string{"x86_64", "aarch64"} {
			if got, ok := LinuxArch(machine); ok && got == arch {
				found = true
			}
		}
		if !found || ReditProgram(arch) != "redit-linux-"+arch {
			t.Errorf("%s has no uname name or program", arch)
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
