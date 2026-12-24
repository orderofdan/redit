package local

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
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

// setSecurity gives the file the owner and access list of the SDDL text,
// %s standing for the user.
func setSecurity(t *testing.T, file, sddl string) {
	t.Helper()
	sid, err := currentUser()
	if err != nil {
		t.Fatal(err)
	}
	sd, err := windows.SecurityDescriptorFromString(strings.ReplaceAll(sddl, "%s", sid))
	if err != nil {
		t.Fatal(err)
	}
	dacl, _, err := sd.DACL()
	if err != nil {
		t.Fatal(err)
	}
	err = windows.SetNamedSecurityInfo(
		file,
		windows.SE_FILE_OBJECT,
		windows.DACL_SECURITY_INFORMATION|windows.PROTECTED_DACL_SECURITY_INFORMATION,
		nil,
		nil,
		dacl,
		nil,
	)
	if err != nil {
		t.Fatal(err)
	}
}

// shareWithOthers lets everyone read the file, as a key copied by hand into
// a folder others can read might.
func shareWithOthers(t *testing.T, file string) {
	t.Helper()
	setSecurity(t, file, "D:P(A;;FA;;;%s)(A;;FR;;;WD)")
}

// The rule for a private file, OpenSSH for Windows' for a private key: the
// owner must be the user, SYSTEM or Administrators, and any allow entry for
// anyone else counts, whatever it grants, a conditional one too; entries
// that only pass to a folder's contents do not.
func TestSharedBy(t *testing.T) {
	t.Parallel()
	me, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		t.Fatal(err)
	}
	mine := "O:" + me.User.Sid.String() + "D:P(A;;FA;;;" + me.User.Sid.String() + ")"
	tests := []struct {
		name, sddl string
		shared     bool
	}{
		{"the user alone", mine, false},
		{"with SYSTEM and Administrators", mine + "(A;;FA;;;SY)(A;;FA;;;BA)", false},
		{"Everyone reads", mine + "(A;;FR;;;WD)", true},
		{"Authenticated Users read", mine + "(A;;FR;;;AU)", true},
		{"Users, generic read", mine + "(A;;GR;;;BU)", true},
		{"Everyone, generic all", mine + "(A;;GA;;;WD)", true},
		{"Everyone, only synchronize", mine + "(A;;0x100000;;;WD)", true},
		{"Everyone, for the contents only", mine + "(A;OICIIO;FR;;;WD)", false},
		{"Everyone, with a condition", mine + "(XA;;FR;;;WD;(Member_of {SID(BA)}))", true},
		{"Everyone denied", mine + "(D;;FA;;;WD)", false},
		{"owned by Administrators", "O:BAD:P(A;;FA;;;" + me.User.Sid.String() + ")", false},
		{"owned by Everyone", "O:WDD:P(A;;FA;;;" + me.User.Sid.String() + ")", true},
		{"no access list", "O:" + me.User.Sid.String() + "D:NO_ACCESS_CONTROL", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			sd, err := windows.SecurityDescriptorFromString(tt.sddl)
			if err != nil {
				t.Fatal(err)
			}
			if shared, err := sharedBy(sd, me.User.Sid); err != nil || shared != tt.shared {
				t.Errorf("%s: %v, %v; want %v", tt.sddl, shared, err, tt.shared)
			}
		})
	}
}

// The check reads the open file's own owner and access list: a file made
// private is private, one everyone may read is not, and makePrivate makes it
// private again.
func TestSharedWithOthersOnWindows(t *testing.T) {
	t.Parallel()
	file := filepath.Join(t.TempDir(), "key")
	if err := writePrivateFile(file, []byte("x")); err != nil {
		t.Fatal(err)
	}
	check := func(want bool) {
		t.Helper()
		f, err := os.Open(file) //nolint:gosec // G304: the test's own file.
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close() //nolint:errcheck // read only.
		if shared, err := sharedWithOthers(f); err != nil || shared != want {
			t.Errorf("shared %v, %v; want %v", shared, err, want)
		}
	}
	check(false)
	shareWithOthers(t, file)
	check(true)
	if err := makePrivate(file); err != nil {
		t.Fatal(err)
	}
	check(false)
}

// openFilesRefuseRemoval says whether removing a file fails while another
// process has it open: Windows refuses to remove a file another process has open (RD-86).
const openFilesRefuseRemoval = true
