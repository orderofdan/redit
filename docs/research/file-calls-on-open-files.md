# Calls that act on an open file rather than its name

Researched on 2026-12-24 on the Windows 11 development PC, reading the man pages online and golang.org/x/sys v0.51.0, the version go.mod pins, for RD-103 and RD-104. Nothing here was run on macOS or FreeBSD; Linux's call was run in WSL Ubuntu 24.04 through the tests.

## Answer

Setting a file's modification time through an open descriptor: Linux has utimensat with no path, which acts on the descriptor, as glibc's futimens does; FreeBSD has futimens from FreeBSD 10.3; both take UTIME_OMIT to leave the access time as it is. golang.org/x/sys wraps neither on those systems, so redit makes the system call by its number. On macOS, x/sys gives futimes, which takes both times to the microsecond, and no nanosecond call through a descriptor; its only setattrlist takes a path. The call by name redit used before, os.Chtimes, goes through the C library's utimensat and keeps nanoseconds (go1.27.5 src/syscall/syscall_darwin.go), and sudoedit compares the time to the nanosecond (docs/research/editor-callers.md), so microseconds would make it install the original over the real file. redit therefore sets it by name on macOS, once the name still leads to the open file (RD-103). Whether macOS's C library has futimens was not established (unverified), and x/sys does not wrap it there.

Removing a name only while it leads to a given open file: FreeBSD has funlinkat from FreeBSD 13.0, which fails with EDEADLK when the name no longer leads to the file. Linux's unlinkat takes no flag but AT_REMOVEDIR, and has no such check. No macOS call was found that does it. x/sys v0.51.0 has no Funlinkat wrapper and no SYS_FUNLINKAT number for FreeBSD, and the call needs a folder descriptor, which Go's os.Root does not give out.

## Details

- Linux utimensat(2) (https://man7.org/linux/man-pages/man2/utimensat.2.html): "if path is NULL, then the call modifies the timestamps of the file referred to by the file descriptor dirfd", and futimens(fd, times) is "utimensat(fd, NULL, times, 0);". glibc's own utimensat wrapper refuses a NULL path, which is why redit makes the raw system call. "If the tv_nsec field of one of the timespec structures has the special value UTIME_OMIT, then the corresponding file timestamp is left unchanged." Setting explicit times needs the file's owner or CAP_FOWNER, as with a path. x/sys's Linux Futimes goes through `/proc/self/fd/N` and takes both times.
- FreeBSD futimens(2) (https://man.freebsd.org/cgi/man.cgi?query=futimens&sektion=2): the times "of the file named by path or referenced by fd are changed", UTIME_OMIT leaves one unchanged, and "The futimens() and utimensat() system calls appeared in FreeBSD 10.3." x/sys defines SYS_FUTIMENS (546) for FreeBSD but no wrapper.
- macOS utimes(2) (https://developer.apple.com/library/archive/documentation/System/Conceptual/ManPages_iPhoneOS/man2/utimes.2.html) gives utimes and futimes, with microsecond times; the page does not mention futimens.
- FreeBSD unlink(2) (https://man.freebsd.org/cgi/man.cgi?query=unlink&sektion=2): "The funlinkat() system call can be used to unlink an already-opened file, unless that file has been replaced since it was opened"; EDEADLK: "The file descriptor is not associated with the path"; "The funlinkat() system call appeared in FreeBSD 13.0."
- Linux unlink(2) (https://man7.org/linux/man-pages/man2/unlink.2.html): unlinkat's flags are 0 or AT_REMOVEDIR, "Currently, only one such flag is defined". Moving the file aside first with renameat2 and RENAME_NOREPLACE is still two calls and leaves a stray name beside the file, which redit's rules forbid.
- Go's os.Root.Remove tries unlinkat without flags and then with AT_REMOVEDIR (go1.27.5 src/os/root_unix.go), so an empty folder put at the name is removed too.

## Not tested

- futimens was not run on FreeBSD here, nor the checked call by name on macOS; CI runs the test of RD-103 on both.
- Whether macOS's C library has futimens, and since which version, and whether fsetattrlist (SYS_FSETATTRLIST, 229, which x/sys numbers but does not wrap) sets the time to the nanosecond through a descriptor; Go discourages raw system calls on macOS.
- funlinkat was not run; RD-104 only states the gap, and a draft records using it on FreeBSD.
