package local

import (
	"fmt"
	"unsafe"

	"golang.org/x/sys/windows"
)

// makePrivateDir makes a new folder only its owner can use. Windows ignores
// Unix modes, so the folder is created with an access list of its own: one
// entry, full control for the current user, protected from what the parent
// grants and inherited by everything made inside (O:SID D:P(A;OICI;FA;;;SID)).
// Creating it with the list, rather than adding one after, leaves no moment
// in which others could open it. It fails when the folder exists.
func makePrivateDir(dir string) error {
	sid, err := currentUser()
	if err != nil {
		return err
	}
	sd, err := windows.SecurityDescriptorFromString(privateACL(sid))
	if err != nil {
		return fmt.Errorf("make an access list for %s: %w", dir, err)
	}
	path, err := windows.UTF16PtrFromString(dir)
	if err != nil {
		return fmt.Errorf("make %s: %w", dir, err)
	}
	attributes := windows.SecurityAttributes{SecurityDescriptor: sd}
	attributes.Length = uint32(
		unsafe.Sizeof(attributes),
	)
	if err := windows.CreateDirectory(path, &attributes); err != nil {
		return fmt.Errorf("make %s: %w", dir, err)
	}
	return nil
}

// privateACL is the security descriptor that makes one user the owner of a
// folder, with full control of it and what is inside, and no one else
// anything. Without the owner, an elevated administrator's folders would be
// owned by the Administrators group.
func privateACL(sid string) string {
	return "O:" + sid + "D:P(A;OICI;FA;;;" + sid + ")"
}

// currentUser is the security identifier of the user running redit-local.
func currentUser() (string, error) {
	user, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		return "", fmt.Errorf("find the current user: %w", err)
	}
	return user.User.Sid.String(), nil
}
