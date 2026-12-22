# When a file on Windows is private, as OpenSSH for Windows decides it

Researched 2026-12-21 on the owner's Windows 11 PC (build 26200), with Go 1.27.5 and golang.org/x/sys v0.51.0, for RD-16, where redit-local refuses its own key when other users can read it.

## Answer

OpenSSH for Windows decides whether a private key is safe in `check_secure_file_permission` ([contrib/win32/win32compat/w32-sshfileperm.c](https://github.com/PowerShell/openssh-portable/blob/latestw_all/contrib/win32/win32compat/w32-sshfileperm.c), branch latestw_all, read 2026-12-21, no commit shown). redit-local follows the same rule, with one difference noted below:

- The owner must be the user, LocalSystem, the built-in Administrators group, or NT SERVICE\TrustedInstaller; any other owner fails ("Bad owner").
- Every allow entry (`ACCESS_ALLOWED_ACE_TYPE`) whose trustee is not one of those fails, whatever its access mask, when the caller asks for a private file; with its `read_ok` flag set, only entries that grant one of `FILE_WRITE_DATA`, `FILE_WRITE_ATTRIBUTES`, `FILE_WRITE_EA`, `FILE_APPEND_DATA`, `WRITE_DAC`, `WRITE_OWNER` or `DELETE` fail. Which value ssh passes for private keys is not in that file (unverified); the stricter one is taken here.
- Other entry types, deny entries and conditional (callback) allow entries alike, are skipped, and the entry flags are not read, so inherit-only entries are checked like any other.
- A file without an access list fails, through `IsValidAcl` on a missing list (inferred from the code, not tested).

redit-local differs in three small ways, each on the safe side or without effect on its own files: it also counts conditional allow entries (`ACCESS_ALLOWED_CALLBACK_ACE_TYPE`, 9), which can grant access under a condition; it skips inherit-only entries, which do not apply to the file itself; and it does not accept TrustedInstaller, which never owns a file redit-local makes. Its keys are made with an access list that holds the user alone (`writePrivateFile`), so they pass.

## What was checked on this PC

- `TestSharedBy` reads security descriptors written as SDDL with `windows.SecurityDescriptorFromString` and checks the rule above for the user alone, with SYSTEM and Administrators, and with Everyone, Authenticated Users and Users given read, generic read, generic all, only `SYNCHRONIZE`, an inherit-only entry, a conditional entry and a deny entry, with Administrators and Everyone as owner, and with no access list.
- `TestSharedWithOthersOnWindows` checks a real file through its open handle (`GetSecurityInfo`), before and after giving Everyone read, and after `makePrivate`, which sets the owner and a protected list for the user alone with `SetNamedSecurityInfo`.
- Files in this PC's temp folder inherit allow entries for several other local accounts that another program added, so a key written there the plain way is rightly refused; the tests write keys as setup does.

## Not tested

- What ssh itself says about a key file in each of these states; only the source was read.
- Domain accounts, SID history (OpenSSH also compares account names to catch it) and keys on network drives.
