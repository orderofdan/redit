package local

import (
	"strings"
	"testing"

	"golang.org/x/sys/windows"
)

// accessList reads the access list of a file or folder, in SDDL.
func accessList(t *testing.T, name string) string {
	t.Helper()
	sd, err := windows.GetNamedSecurityInfo(name, windows.SE_FILE_OBJECT,
		windows.OWNER_SECURITY_INFORMATION|windows.DACL_SECURITY_INFORMATION)
	if err != nil {
		t.Fatal(err)
	}
	return sd.String()
}

// A session folder gives the current user full control and no one else
// anything, also for the files made inside it.
func TestSessionIsPrivateOnWindows(t *testing.T) {
	t.Parallel()
	sid, err := currentUser()
	if err != nil {
		t.Fatal(err)
	}
	s := newSession(t, "/etc/hosts")
	if got, want := accessList(t, s.Dir), privateACL(sid); got != want {
		t.Errorf("the folder's access list is %s, want %s", got, want)
	}
	if err := s.Write(0, []byte("x")); err != nil {
		t.Fatal(err)
	}
	fileACL := accessList(t, s.Files[0])
	if strings.Count(fileACL, "(A;") != 1 || !strings.HasPrefix(fileACL, "O:"+sid) ||
		!strings.Contains(fileACL, ";"+sid+")") {
		t.Errorf("the file's access list is %s, want one entry for %s", fileACL, sid)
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
