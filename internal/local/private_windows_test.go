package local

import (
	"path/filepath"
	"slices"
	"testing"
	"unsafe"

	"golang.org/x/sys/windows"
)

// fileAllAccess is FILE_ALL_ACCESS, the FA of SDDL, which x/sys/windows does
// not name.
const fileAllAccess = 0x1F01FF

// security reads who owns a file or folder and whom its access list allows,
// as security identifiers. Windows writes some identifiers as aliases in
// SDDL, such as LA for the built-in Administrator, so they are compared as
// identifiers, not as text.
func security(t *testing.T, name string) (owner string, allowed []string, protected bool) {
	t.Helper()
	sd, err := windows.GetNamedSecurityInfo(name, windows.SE_FILE_OBJECT,
		windows.OWNER_SECURITY_INFORMATION|windows.DACL_SECURITY_INFORMATION)
	if err != nil {
		t.Fatal(err)
	}
	ownerSID, _, err := sd.Owner()
	if err != nil {
		t.Fatal(err)
	}
	dacl, _, err := sd.DACL()
	if err != nil {
		t.Fatal(err)
	}
	for i := range uint32(dacl.AceCount) {
		var ace *windows.ACCESS_ALLOWED_ACE
		if aceErr := windows.GetAce(dacl, i, &ace); aceErr != nil {
			t.Fatal(aceErr)
		}
		if ace.Header.AceType != windows.ACCESS_ALLOWED_ACE_TYPE || ace.Mask != fileAllAccess {
			t.Errorf("%s has an entry of type %d with mask %#x", name, ace.Header.AceType, ace.Mask)
		}
		//nolint:gosec // G103: an ACE holds its SID in place, starting at SidStart.
		sid := (*windows.SID)(unsafe.Pointer(&ace.SidStart))
		allowed = append(allowed, sid.String())
	}
	control, _, err := sd.Control()
	if err != nil {
		t.Fatal(err)
	}
	return ownerSID.String(), allowed, control&windows.SE_DACL_PROTECTED != 0
}

// A session folder is owned by the current user and gives that user full
// control and no one else anything, protected from what its parent grants;
// a file made inside allows that user alone. The file's owner comes from the
// process's token: for an elevated administrator it is the Administrators
// group, which does not widen who can read it.
func TestSessionIsPrivateOnWindows(t *testing.T) {
	t.Parallel()
	sid, err := currentUser()
	if err != nil {
		t.Fatal(err)
	}
	s := newSession(t, "/etc/hosts")
	if owner, allowed, protected := security(
		t,
		s.Dir,
	); owner != sid || !slices.Equal(allowed, []string{sid}) ||
		!protected {
		t.Errorf(
			"the folder is owned by %s, allows %v, protected %v; want %s alone, protected",
			owner,
			allowed,
			protected,
			sid,
		)
	}
	if err := s.Write(0, []byte("x")); err != nil {
		t.Fatal(err)
	}
	if _, allowed, _ := security(t, s.Files[0]); !slices.Equal(allowed, []string{sid}) {
		t.Errorf("the file allows %v, want %s alone", allowed, sid)
	}
	if err := makePrivateDir(s.Dir); err == nil {
		t.Error("an existing folder was made again")
	}
}

// The sessions and settings live in the folders Windows gives each user.
func TestPlacesOnWindows(t *testing.T) {
	t.Setenv("LOCALAPPDATA", `D:\Local`)
	t.Setenv("APPDATA", `D:\Roaming`)
	if root, err := SessionsRoot(); err != nil || root != `D:\Local\redit\sessions` {
		t.Errorf("sessions root %s, %v", root, err)
	}
	if file, err := SettingsFile(); err != nil || file != `D:\Roaming\redit\settings.toml` {
		t.Errorf("settings file %s, %v", file, err)
	}
}

// The key setup makes is owned by the user and allows that user alone, and
// an existing key is never replaced.
func TestCreateKeyIsPrivateOnWindows(t *testing.T) {
	t.Parallel()
	sid, err := currentUser()
	if err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(t.TempDir(), "redit", "key")
	if _, err = CreateKey(file); err != nil {
		t.Fatal(err)
	}
	if owner, allowed, _ := security(
		t,
		file,
	); owner != sid ||
		!slices.Equal(allowed, []string{sid}) {
		t.Errorf("the key is owned by %s and allows %v; want %s alone", owner, allowed, sid)
	}
	if _, err = CreateKey(file); err == nil {
		t.Error("an existing key was replaced")
	}
}

// The log is made with the same access list as the key: its owner alone.
func TestLogIsPrivateOnWindows(t *testing.T) {
	t.Parallel()
	sid, err := currentUser()
	if err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(t.TempDir(), "redit", "redit-local.log")
	if err = appendLog(file, []byte("Ready.\n")); err != nil {
		t.Fatal(err)
	}
	if owner, allowed, _ := security(
		t,
		file,
	); owner != sid ||
		!slices.Equal(allowed, []string{sid}) {
		t.Errorf("the log is owned by %s and allows %v; want %s alone", owner, allowed, sid)
	}
}
