package core

import (
	"encoding/binary"
	"slices"
	"testing"
)

// FreeBSD's kinfo_proc gives the parent at its place on 64-bit systems, and
// one whose size field is not the length read is not read.
func TestFreeBSDParent(t *testing.T) {
	t.Parallel()
	kinfo := func(size, structSize, parent uint32) []byte {
		b := make([]byte, size)
		binary.LittleEndian.PutUint32(b, structSize)
		if size > 80 {
			binary.LittleEndian.PutUint32(b[76:], parent)
		}
		return b
	}
	tests := []struct {
		name   string
		kinfo  []byte
		parent int
		ok     bool
	}{
		{"64-bit", kinfo(1088, 1088, 4321), 4321, true},
		{"another size field", kinfo(1088, 1000, 4321), 0, false},
		{"a 32-bit struct", kinfo(768, 768, 4321), 0, false},
		{"short", kinfo(40, 40, 0), 0, false},
		{"a parent out of range", kinfo(1088, 1088, 0x80000000), 0x80000000, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if parent, ok := FreeBSDParent(tt.kinfo); ok != tt.ok || (ok && parent != tt.parent) {
				t.Errorf("%d, %v", parent, ok)
			}
		})
	}
}

// macOS's procargs2 gives the count, the program's path and padding, the
// arguments, then the environment, which is left out.
func TestProcArgs2(t *testing.T) {
	t.Parallel()
	raw := binary.LittleEndian.AppendUint32(nil, 3)
	raw = append(
		raw,
		"/usr/bin/sudo\x00\x00\x00\x00sudoedit\x00/etc/hosts\x00/etc/a b\x00HOME=/var/root\x00"...)
	if got := ProcArgs2(raw); !slices.Equal(got, []string{"sudoedit", "/etc/hosts", "/etc/a b"}) {
		t.Errorf("%q", got)
	}
	for _, tt := range []struct {
		name string
		raw  []byte
	}{
		{"short", []byte{1, 0}},
		{"no path end", append(binary.LittleEndian.AppendUint32(nil, 1), "/bin/x"...)},
		{"fewer than said", append(binary.LittleEndian.AppendUint32(nil, 3), "/bin/x\x00a\x00"...)},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := ProcArgs2(tt.raw); got != nil {
				t.Errorf("%q", got)
			}
		})
	}
}

// A NUL-separated command line splits at each NUL, without an empty last one.
func TestNULArgs(t *testing.T) {
	t.Parallel()
	if got := NULArgs(
		[]byte("sudoedit\x00/etc/hosts\x00"),
	); !slices.Equal(
		got,
		[]string{"sudoedit", "/etc/hosts"},
	) {
		t.Errorf("%q", got)
	}
	if got := NULArgs(nil); got != nil {
		t.Errorf("%q", got)
	}
}
