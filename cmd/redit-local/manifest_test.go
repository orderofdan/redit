package main

import (
	"bytes"
	"encoding/binary"
	"flag"
	"os"
	"testing"
)

// update rewrites the resource objects from manifest.xml.
var update = flag.Bool("update", false, "rewrite the .syso files from manifest.xml")

// The manifest's resource objects, one per Windows architecture, which Go
// links into redit-local.exe; the COFF machine and the relocation type each
// needs.
var manifestObjects = []struct {
	file      string
	machine   uint16
	relocType uint16
}{
	{"rsrc_windows_amd64.syso", 0x8664, 3}, // IMAGE_FILE_MACHINE_AMD64, IMAGE_REL_AMD64_ADDR32NB
	{"rsrc_windows_arm64.syso", 0xaa64, 2}, // IMAGE_FILE_MACHINE_ARM64, IMAGE_REL_ARM64_ADDR32NB
}

// The .syso files hold manifest.xml as the program's manifest, as
// resourceObject makes them; go test -update rewrites them after a change to
// the manifest. Each is checked again by reading a built program on Windows.
func TestManifestObjects(t *testing.T) {
	t.Parallel()
	manifest, err := os.ReadFile("manifest.xml")
	if err != nil {
		t.Fatal(err)
	}
	for _, o := range manifestObjects {
		want := resourceObject(o.machine, o.relocType, manifest)
		if *update {
			if err := os.WriteFile(o.file, want, 0o600); err != nil {
				t.Fatal(err)
			}
		}
		if got, err := os.ReadFile(o.file); err != nil || !bytes.Equal(got, want) {
			t.Errorf(
				"%s is not manifest.xml's resource object (%v); run go test ./cmd/redit-local -update",
				o.file,
				err,
			)
		}
	}
}

// resourceObject is a COFF object file with one .rsrc section that holds
// data as resource 1 of type RT_MANIFEST, in US English, which is how a
// program's manifest is kept. The section is a resource directory three
// levels deep (type, name, language) leading to one data entry, whose offset
// the linker makes an address relative to the image through one relocation
// against the section's own symbol.
func resourceObject(machine, relocType uint16, data []byte) []byte {
	const (
		rtManifest   = 24
		subdirectory = 0x80000000
		dataEntry    = 72 // three directories with one entry each: 3 × (16 + 8)
		dataStart    = dataEntry + 16
	)
	var section bytes.Buffer
	for _, level := range []struct{ id, next uint32 }{
		{rtManifest, subdirectory | 24}, {1, subdirectory | 48}, {0x0409, dataEntry},
	} {
		// Characteristics, time and version, then no entry by name and one by
		// ID, then that entry.
		put(&section, [3]uint32{}, uint16(0), uint16(1), level.id, level.next)
	}
	dataSize := uint32(len(data)) //nolint:gosec // G115: a manifest of a few hundred bytes.
	put(&section, uint32(dataStart), dataSize, uint32(0), uint32(0))
	section.Write(data)
	section.Write(make([]byte, (8-section.Len()%8)%8))
	var object bytes.Buffer
	sectionStart := uint32(20 + 40)
	sectionSize := uint32(section.Len()) //nolint:gosec // G115: as above.
	relocations := sectionStart + sectionSize
	symbols := relocations + 10
	put(&object, machine, uint16(1), uint32(0), symbols, uint32(1), uint16(0), uint16(0))
	put(
		&object,
		[8]byte{'.', 'r', 's', 'r', 'c'},
		uint32(0),
		uint32(0),
		sectionSize,
		sectionStart,
		relocations,
		uint32(0),
		uint16(1),
		uint16(0),
		uint32(0x40000040),
	) // initialized data, readable
	object.Write(section.Bytes())
	put(
		&object,
		uint32(dataEntry),
		uint32(0),
		relocType,
	) // the data entry's offset
	put(
		&object,
		[8]byte{'.', 'r', 's', 'r', 'c'},
		uint32(0),
		int16(1),
		uint16(0),
		uint8(3),
		uint8(0),
	) // static
	put(
		&object,
		uint32(4),
	) // an empty string table
	return object.Bytes()
}

// put writes each value in little-endian order, as COFF keeps them.
func put(b *bytes.Buffer, values ...any) {
	for _, v := range values {
		_ = binary.Write(b, binary.LittleEndian, v) // a bytes.Buffer never fails
	}
}
