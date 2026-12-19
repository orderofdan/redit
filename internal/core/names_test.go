package core

import "testing"

func TestSafeName(t *testing.T) {
	t.Parallel()
	tests := []struct{ name, in, want string }{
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
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := SafeName(tt.in); got != tt.want {
				t.Errorf("SafeName(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestSocketName(t *testing.T) {
	t.Parallel()
	tests := []struct {
		file, name string
		ok         bool
	}{
		{"redit-pc.sock", "pc", true},
		{"redit-bob-laptop2.sock", "bob-laptop2", true},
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
