package output

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"regexp"
	"strings"
	"syscall"
	"testing"
	"unicode"

	"github.com/orderofdan/redit/internal/core"
	"github.com/orderofdan/redit/internal/proto"
)

func TestRedit(t *testing.T) {
	t.Parallel()
	one, two := []string{"nginx.conf"}, []string{"a.conf", "b.conf"}
	diskFull := &fs.PathError{Op: "write", Path: "/etc/hosts", Err: syscall.ENOSPC}
	tests := []lineTest{
		{
			"opened",
			Opened(one, "Notepad++", "", nil, false),
			"Opened nginx.conf in Notepad++. Press Enter to apply, or C to cancel.",
		},
		{
			"not opened",
			NotOpened(one),
			"Problem: redit-local could not open nginx.conf in your editor. Look at redit-local on your computer " +
				"for why, then run redit again.",
		},
		{
			"copy not read",
			CopyNotRead(one),
			"Problem: redit-local could not read your edited copy of nginx.conf. Look at redit-local on your " +
				"computer for why, then press Enter to apply again, or C to cancel.",
		},
		{
			"copies not read",
			CopyNotRead(two),
			"Problem: redit-local could not read one of your edited copies. Look at redit-local on your " +
				"computer for why, then press Enter to apply again, or C to cancel.",
		},
		{
			"opened in an editor whose close applies",
			Opened(one, "Notepad++", "", nil, true),
			"Opened nginx.conf in Notepad++. Close the editor or press Enter to apply, or C to cancel.",
		},
		{
			"opened several", Opened([]string{"a", "b", "c"}, "Notepad", "", nil, false),
			"Opened a, b and c in Notepad. Press Enter to apply, or C to cancel.",
		},
		{
			"nothing changed",
			NothingChanged(one),
			"Unchanged: nginx.conf. If you have not saved yet, " +
				"save in your editor and press Enter again; press C to leave it as it is.",
		},
		{
			"nothing changed in several",
			NothingChanged(two),
			"Unchanged: a.conf and b.conf. If you have not saved yet, " +
				"save in your editor and press Enter again; press C to leave them as they are.",
		},
		{"saved", Saved("nginx.conf", core.Repairs{}), "Saved nginx.conf."},
		{
			"saved with line endings", Saved("nginx.conf", core.Repairs{LineEndings: true}),
			"Saved nginx.conf. Changed the editor's Windows line endings back to Unix ones.",
		},
		{
			"saved with a byte-order mark", Saved("x", core.Repairs{ByteOrderMark: true}),
			"Saved x. Removed the byte-order mark the editor added.",
		},
		{
			"saved with both",
			Saved("x", core.Repairs{LineEndings: true, ByteOrderMark: true}),
			"Saved x. Changed the editor's Windows line endings back to Unix ones, and removed the byte-order mark it added.",
		},
		{"unchanged", Unchanged(one), "Unchanged: nginx.conf. Nothing was written."},
		{"cancelled", Cancelled(one), "Cancelled: nginx.conf is untouched."},
		{"cancelled several", Cancelled(two), "Cancelled: a.conf and b.conf are untouched."},
		{
			"not a server system",
			NotServerSystem(),
			"Problem: redit runs on Linux, macOS and FreeBSD servers only. On your own computer, use redit-local.",
		},
		{
			"no terminal",
			NoTerminal(),
			"Problem: redit needs a terminal to ask whether to apply, and has none. " +
				"Run it from an SSH session.",
		},
		{
			"missing at the write",
			Missing("/etc/x.conf", CopyStays),
			"Problem: /etc/x.conf does not exist any more; it was removed after redit opened it. " +
				"Your edited copy stays on your computer. Run redit again to create it.",
		},
		{
			"missing folder",
			MissingFolder("/tmp/my notes/a.txt", "/tmp/my notes"),
			"Problem: /tmp/my notes does not exist, so redit cannot create /tmp/my notes/a.txt in it. " +
				"Create the folder first, for example with: mkdir -p '/tmp/my notes'",
		},
		{
			"waiting",
			Waiting("nginx.conf", 5),
			"Waiting: another program holds a lock on nginx.conf, such as another redit writing it; redit tries " +
				"again for up to 5 seconds.",
		},
		{
			"lock failed",
			LockFailed("/etc/hosts", errors.New("input/output error"), CopyStays),
			"Problem: redit could not lock /etc/hosts (input/output error), so it did not change it. Your edited " +
				"copy stays on your computer. Run redit again; if it still fails, check the file system that " +
				"holds /etc/hosts.",
		},
		{
			"link appeared",
			LinkAppeared("/tmp/new.conf", CopyStays),
			"Problem: a link appeared at /tmp/new.conf after redit opened it, and redit does not write through it, " +
				"so nothing was written. Your edited copy stays on your computer. " +
				"Find out who made it and remove it, then run redit again.",
		},
		{
			"replaced",
			LeadsElsewhere("/etc/nginx/nginx.conf", CopyStays),
			"Problem: /etc/nginx/nginx.conf now leads to another file than the one redit opened, such as through " +
				"a link changed since, so nothing was written. Your edited copy stays on your computer. Look at " +
				"what /etc/nginx/nginx.conf leads to now, then run redit again.",
		},
		{
			"parent not a folder",
			ParentNotFolder("/etc/hosts/x", "/etc/hosts"),
			"Problem: /etc/hosts is a file, not a folder, so /etc/hosts/x cannot be in it. " +
				"Check the path, then run redit again.",
		},
		{
			"link in the path leads nowhere",
			LinkInPathBroken("/srv/site/new.conf", "/srv/site", "", ""),
			"Problem: /srv/site is a link to a folder that does not exist, so redit cannot create /srv/site/new.conf " +
				"through it. " +
				"Create the folder it leads to first, or remove the link.",
		},
		{
			"link in the path leads nowhere, named",
			LinkInPathBroken(
				"/srv/site/new.conf",
				"/srv/site",
				"/srv/releases/my site",
				"/srv/releases/my site",
			),
			"Problem: /srv/site is a link to /srv/releases/my site, a folder that does not exist, so redit cannot " +
				"create /srv/site/new.conf through it. Remove the link, or create what is missing with: " +
				"mkdir -p '/srv/releases/my site'",
		},
		{
			"link in the path leads nowhere, deeper",
			LinkInPathBroken(
				"/srv/site/conf/new.conf",
				"/srv/site",
				"/srv/releases/5",
				"/srv/releases/5/conf",
			),
			"Problem: /srv/site is a link to /srv/releases/5, a folder that does not exist, so redit cannot create " +
				"/srv/site/conf/new.conf through it. Remove the link, or create what is missing with: mkdir -p " +
				"/srv/releases/5/conf",
		},
		{
			"broken link",
			BrokenLink("/etc/x.conf", ""),
			"Problem: /etc/x.conf is a link to a file that does not exist. " +
				"Create the file it leads to first, or remove the link.",
		},
		{
			"broken link, named",
			BrokenLink("/etc/x.conf", "/opt/conf/x.conf"),
			"Problem: /etc/x.conf is a link to /opt/conf/x.conf, which does not exist. " +
				"Create that file first, or remove the link.",
		},
		{
			"nothing changed, new",
			NothingChangedWithNew(nil, []string{"new.conf"}),
			"Empty: new.conf. If you have not saved yet, save in your editor and press Enter again; " +
				"press Enter again to leave it uncreated, or C to cancel.",
		},
		{
			"nothing changed, both",
			NothingChangedWithNew([]string{"hosts"}, []string{"new.conf"}),
			"Unchanged: hosts, and new.conf is empty. If you have not saved yet, save in your editor and press " +
				"Enter again; press Enter again to leave them as they are, or C to cancel.",
		},
		{
			"nothing changed, new ones",
			NothingChangedWithNew(nil, []string{"a.conf", "b.conf"}),
			"Empty: a.conf and b.conf. If you have not saved yet, save in your editor and press Enter again; " +
				"press Enter again to leave them uncreated, or C to cancel.",
		},
		{
			"cancelled, new ones",
			CancelledWithNew(nil, []string{"a.conf", "b.conf"}),
			"Cancelled: a.conf and b.conf were not created.",
		},
		{
			"nothing changed, existing",
			NothingChangedWithNew([]string{"hosts"}, nil),
			NothingChanged([]string{"hosts"}),
		},
		{
			"cancelled, new",
			CancelledWithNew(nil, []string{"new.conf"}),
			"Cancelled: new.conf was not created.",
		},
		{
			"cancelled, both", CancelledWithNew([]string{"hosts"}, []string{"a.conf", "b.conf"}),
			"Cancelled: hosts is untouched, and a.conf and b.conf were not created.",
		},
		{
			"cancelled, existing",
			CancelledWithNew([]string{"hosts"}, nil),
			Cancelled([]string{"hosts"}),
		},
		{
			"none written, new", NoneWrittenWithNew(nil, []string{"new.conf"}),
			"Not created: new.conf. redit writes all the files or none.",
		},
		{
			"none written, both", NoneWrittenWithNew([]string{"hosts"}, []string{"new.conf"}),
			"Unchanged: hosts, and new.conf was not created. redit writes all the files or none.",
		},
		{
			"none written, existing",
			NoneWrittenWithNew([]string{"hosts"}, nil),
			NoneWritten([]string{"hosts"}),
		},
		{
			"created", Created("new.conf", core.Repairs{LineEndings: true}),
			"Created new.conf. Changed the editor's Windows line endings back to Unix ones.",
		},
		{"not created", NotCreated([]string{"new.conf"}), "Not created: new.conf was left empty."},
		{
			"not created, several",
			NotCreated([]string{"a.conf", "b.conf"}),
			"Not created: a.conf and b.conf were left empty.",
		},
		{
			"interrupted",
			Interrupted("/etc/hosts", "/root/.redit/copies/hosts.123"),
			"Kept: a write of /etc/hosts did not finish, so it may be incomplete, or hold another program's later " +
				"change; its original is kept at /root/.redit/copies/hosts.123. Press R to put the original back, " +
				"D to delete the kept copy, or Enter to leave it for now.",
		},
		{"restored", Restored("/etc/hosts"), "Restored: /etc/hosts holds its original again."},
		{
			"interrupted, damaged",
			InterruptedDamaged("/etc/hosts", "/root/.redit/copies/hosts.123"),
			"Kept: a write of /etc/hosts did not finish, and the copy of its original kept at " +
				"/root/.redit/copies/hosts.123 is damaged, so redit does not put it back. " +
				"Press D to delete the kept copy, or Enter to leave it for now.",
		},
		{
			"interrupted, part of a session",
			InterruptedPartial("/etc/a.conf", "/root/.redit/copies/a.conf.123"),
			"Kept: /etc/a.conf holds your edit, but a write of the other files edited with it did not finish; its " +
				"original is kept at /root/.redit/copies/a.conf.123. Press R to put the original back, undoing your " +
				"edit there, D to delete the kept copy, or Enter to leave it for now.",
		},
		{
			"interrupted, finished",
			InterruptedFinished("/etc/hosts", "/root/.redit/copies/hosts.123"),
			"Kept: a write of /etc/hosts finished, but redit stopped before it removed the original it kept at " +
				"/root/.redit/copies/hosts.123. Press R to put the original back, undoing your edit there, " +
				"D to delete the kept copy, or Enter to leave it for now.",
		},
		{
			"restore changed",
			RestoreChanged("/etc/hosts", "/root/.redit/copies/hosts.123"),
			"Problem: redit could not put the original of /etc/hosts back, because /etc/hosts was changed or replaced " +
				"while redit asked. It stays kept at /root/.redit/copies/hosts.123; redit asks again next time.",
		},
		{
			"interrupted, gone",
			InterruptedGone("/etc/hosts", "/root/.redit/copies/hosts.123"),
			"Kept: a write of /etc/hosts did not finish, and /etc/hosts is gone now; its original is kept at " +
				"/root/.redit/copies/hosts.123. Press D to delete the kept copy, or Enter to leave it for now.",
		},
		{
			"interrupted, changed",
			InterruptedChanged("/etc/hosts", "/root/.redit/copies/hosts.123"),
			"Kept: a write of /etc/hosts did not finish, and /etc/hosts was changed or replaced since; its original is " +
				"kept at " +
				"/root/.redit/copies/hosts.123. Press D to delete the kept copy, or Enter to leave it for now.",
		},
		{
			"interrupted, a caller's copy",
			InterruptedCopy("/etc/hosts", "/var/tmp/hostsXYZ", "/root/.redit/copies/hostsXYZ.123"),
			"Kept: a write of /etc/hosts, through the copy /var/tmp/hostsXYZ that its program made, did not finish; " +
				"/etc/hosts may be incomplete if that program installed the copy. Its original is kept at " +
				"/root/.redit/copies/hostsXYZ.123. Press D to delete the kept copy, or Enter to leave it for now.",
		},
		{"kept deleted", KeptDeleted("/etc/hosts"), "Deleted: the kept original of /etc/hosts."},
		{
			"kept left",
			KeptLeft("/etc/hosts"),
			"Left: the kept original of /etc/hosts; redit asks again next time.",
		},
		{
			"interrupted, created",
			InterruptedMade("/etc/sudoers.d/new"),
			"Kept: a write of /etc/sudoers.d/new did not finish, so it may be incomplete, or hold another " +
				"program's later change; redit created it in that write. Press R to remove it, D to keep it and " +
				"stop asking, or Enter to leave it for now.",
		},
		{
			"interrupted, created, part of a session",
			InterruptedMadePartial("/etc/b.conf"),
			"Kept: /etc/b.conf holds your edit, but a write of the other files edited with it did not finish; " +
				"redit created it in that write. Press R to remove it, undoing your edit there, " +
				"D to keep it and stop asking, or Enter to leave it for now.",
		},
		{
			"interrupted, created, finished",
			InterruptedMadeFinished("/etc/b.conf"),
			"Kept: /etc/b.conf, which redit created, holds your edit, but redit did not remove its record of that " +
				"write. Press R to remove it, undoing your edit there, D to keep it and stop asking, " +
				"or Enter to leave it for now.",
		},
		{
			"interrupted, created, changed",
			InterruptedMadeChanged("/etc/b.conf"),
			"Kept: a write of /etc/b.conf did not finish; redit created it in that write, and it was changed or " +
				"replaced since, so redit does not remove it. Press D to keep it and stop asking, " +
				"or Enter to leave it for now.",
		},
		{"removed", Removed("/etc/b.conf"), "Removed: /etc/b.conf, which redit had created."},
		{
			"made forgotten",
			MadeForgotten("/etc/b.conf"),
			"Done: /etc/b.conf stays as it is, and redit does not ask about it again.",
		},
		{
			"made left",
			MadeLeft("/etc/b.conf"),
			"Left: /etc/b.conf as it is; redit asks again next time.",
		},
		{
			"remove failed",
			RemoveFailed("/etc/b.conf", diskFull),
			"Problem: redit could not remove /etc/b.conf (no space left on device). redit asks again next time. " +
				"Remove it with: rm /etc/b.conf",
		},
		{
			"remove locked",
			RemoveLocked("/etc/b.conf"),
			"Problem: redit did not remove /etc/b.conf, because another program holds a lock on it now. " +
				"redit asks again next time.",
		},
		{
			"remove changed",
			RemoveChanged("/etc/b.conf"),
			"Problem: redit did not remove /etc/b.conf, because it was changed or replaced while redit asked. " +
				"redit asks again next time.",
		},
		{
			"busy",
			Busy("/etc/hosts", CopyStays),
			"Problem: another program holds a lock on /etc/hosts, such as another redit writing it, so redit did " +
				"not change it. Your edited copy stays on your computer. Run redit again once that program is done.",
		},
		{
			"changed meanwhile",
			ChangedMeanwhile("/etc/a.conf", "/root/.redit/copies/a.conf.123"),
			"Problem: /etc/a.conf was changed by another program after redit wrote it, so redit did not put its " +
				"original back over that change, while the other files are unchanged. Your edited copy stays on " +
				"your computer. Look at what it holds now; to put the original back over that change, use: " +
				"cp /root/.redit/copies/a.conf.123 /etc/a.conf",
		},
		{
			"changed meanwhile, created",
			ChangedMeanwhile("/etc/b.conf", ""),
			"Problem: redit created /etc/b.conf, and another program changed it after redit wrote it, so redit did " +
				"not remove it, while the other files are unchanged. Your edited copy stays on your computer. " +
				"Look at what it holds now; to remove it anyway, use: rm /etc/b.conf",
		},
		{
			"restore busy",
			RestoreBusy("/etc/hosts", "/root/.redit/copies/hosts.123"),
			"Problem: redit could not put the original of /etc/hosts back, because another program holds a lock " +
				"on it, such as another redit writing it. It stays kept at /root/.redit/copies/hosts.123; " +
				"redit asks again next time.",
		},
		{
			"helper busy",
			HelperBusy([]string{"hosts"}),
			"Problem: redit-local was busy receiving other sessions' files, so it did not open hosts. " +
				"Run redit again in a moment.",
		},
		{
			"restore failed",
			RestoreFailed("/etc/hosts", "/root/.redit/copies/hosts.123", diskFull),
			"Problem: redit could not put the original of /etc/hosts back (no space left on device). " +
				"It stays kept at /root/.redit/copies/hosts.123; redit asks again next time.",
		},
		{
			"one new file",
			NewFiles([]string{"x.conf"}),
			"New: x.conf does not exist yet; redit creates it when you apply.",
		},
		{
			"new files",
			NewFiles([]string{"a.conf", "b.conf"}),
			"New: a.conf and b.conf do not exist yet; redit creates them when you apply.",
		},
		{
			"ask to create one",
			CreateAsk([]string{"x.conf"}),
			"Create: x.conf does not exist. Press Y to open it empty, to be created when you apply, or C to cancel.",
		},
		{
			"ask to create several",
			CreateAsk([]string{"a.conf", "b.conf"}),
			"Create: a.conf and b.conf do not exist. Press Y to open them empty, to be created when you apply, " +
				"or C to cancel.",
		},
		{
			"unknown create setting",
			UnknownCreateSetting("yes"),
			"Problem: REDIT_CREATE is set to \"yes\", which redit does not know, so redit does not ask before " +
				"opening a file that does not exist. Set it to ask, or unset it.",
		},
		{
			"folder",
			Folder("/etc/nginx"),
			"Problem: /etc/nginx is a folder. Run redit with a file in it.",
		},
		{
			"no permission",
			NoPermission("/etc/hosts"),
			"Problem: no permission to change /etc/hosts. Use: sudoedit /etc/hosts",
		},
		{
			"no permission, quoted", NoPermission("/etc/it's"),
			`Problem: no permission to change /etc/it's. Use: sudoedit '/etc/it'\''s'`,
		},
		{
			"write failed",
			WriteFailed("/etc/hosts", "/home/u/.redit/copies/hosts.1", diskFull),
			"Problem: writing /etc/hosts failed partway (no space left on device), so it may be incomplete. Your edited copy " +
				"stays on your computer. The original is kept; put it back with: cp /home/u/.redit/copies/hosts.1 /etc/hosts",
		},
		{
			"write failed, created",
			WriteFailed("/etc/new.conf", "", diskFull),
			"Problem: writing /etc/new.conf, which redit created, failed (no space left on device), and redit could " +
				"not remove it. Your edited copy stays on your computer. Remove it with: rm /etc/new.conf",
		},
		{
			"not made",
			NotMade("/tmp/new.conf"),
			"Problem: another file is at /tmp/new.conf now, put there after redit created it, and redit left it " +
				"alone, so your edit is not in it. Your edited copy stays on your computer. " +
				"Look at what is there, then run redit again.",
		},
		{
			"create undone",
			CreateUndone("/etc/new.conf", diskFull),
			"Problem: creating /etc/new.conf failed (no space left on device), so redit removed it again. " +
				"Your edited copy stays on your computer. Try again once the cause is fixed.",
		},
		{
			"create left empty",
			CreateLeftEmpty("/etc/new.conf", diskFull),
			"Problem: creating /etc/new.conf failed (no space left on device), and redit left it there, empty, " +
				"since it could not check that it was the file it made. Your edited copy stays on your computer. " +
				"Look at what is there and remove it if you do not want it, then run redit again.",
		},
		{
			"not put back, created",
			NotPutBack("/etc/new.conf", "", diskFull),
			"Problem: redit created /etc/new.conf and could not remove it again (no space left on device), so it holds " +
				"your edit, while the other files are unchanged. Your edited copy stays on your computer. " +
				"Remove it with: rm /etc/new.conf",
		},
		{
			"write undone",
			WriteUndone("/etc/hosts", diskFull),
			"Problem: writing /etc/hosts failed (no space left on device), so redit put the original back, and /etc/hosts " +
				"is unchanged. Your edited copy stays on your computer. Try again once the cause is fixed.",
		},
		{
			"not regular",
			NotRegular("/dev/sda"),
			"Problem: /dev/sda is a device, a pipe or another special file. " +
				"redit edits regular files only.",
		},
		{
			"copy failed",
			CopyFailed("/etc/hosts", "/root/.redit/copies", diskFull),
			"Problem: redit could not keep a copy of /etc/hosts in /root/.redit/copies (no space left on device), so it did " +
				"not change /etc/hosts. Your edited copy stays on your computer. Make room there, or fix that folder, then run redit again.",
		},
		{
			"conflict",
			Conflict(one, 1, false),
			"Problem: nginx.conf changed on the server since redit opened it. " +
				"Press O to write your edit over it, or C to cancel and keep your edited copy.",
		},
		{
			"conflict in several",
			Conflict(two, 2, false),
			"Problem: a.conf and b.conf changed on the server since redit opened them. " +
				"Press O to write your edits over them, or C to cancel and keep your edited copies.",
		},
		{
			"conflict in one of several",
			Conflict(one, 3, false),
			"Problem: nginx.conf changed on the server since redit opened it. Press O to write all your " +
				"edits, over that too, or C to cancel all of them and keep your edited copies.",
		},
		{
			"conflict, replaced",
			Conflict(one, 1, true),
			"Problem: nginx.conf was replaced by another file on the server since redit opened it. " +
				"Press O to write your edit over it, or C to cancel and keep your edited copy.",
		},
		{
			"conflict, replaced in one of several",
			Conflict(one, 3, true),
			"Problem: nginx.conf was replaced by another file on the server since redit opened it. Press O to " +
				"write all your edits, over that too, or C to cancel all of them and keep your edited copies.",
		},
		{
			"conflict, replaced in several",
			Conflict(two, 2, true),
			"Problem: a.conf and b.conf changed on the server, or were replaced by other files, since redit " +
				"opened them. Press O to write your edits over them, or C to cancel and keep your edited copies.",
		},
		{
			"none written",
			NoneWritten(two),
			"Unchanged: a.conf and b.conf. redit writes all the files or none.",
		},
		{"also unchanged", AlsoUnchanged(one), "Unchanged: nginx.conf."},
		{
			"not put back",
			NotPutBack("/etc/a.conf", "/home/u/.redit/copies/a.conf.123", diskFull),
			"Problem: redit could not put the original of /etc/a.conf back (no space left on device), so it may be " +
				"incomplete, while the other files are unchanged. Your edited copy stays on your computer. The original is " +
				"kept; put it back with: cp /home/u/.redit/copies/a.conf.123 /etc/a.conf",
		},
		{
			"choose one computer",
			ChooseComputer([]string{"laptop"}, true)[0],
			"Choose: redit-local answers on laptop, but redit cannot tell that it is the computer you are at. " +
				"Press 1 to open the files there, T to use a terminal editor on this server, or C to cancel.",
		},
		{
			"opened on a computer",
			Opened(one, "Notepad++", "laptop", nil, false),
			"Opened nginx.conf in Notepad++ on laptop. Press Enter to apply, or C to cancel.",
		},
		{
			"opened a copy",
			Opened([]string{"override.conf"}, "Notepad++", "", []core.Copy{
				{Real: "/etc/systemd/system/ssh.service.d/override.conf", Caller: "systemctl edit"},
			}, false),
			"Opened override.conf in Notepad++ (systemctl edit of /etc/systemd/system/ssh.service.d/override.conf). " +
				"Press Enter to apply, or C to cancel.",
		},
		{
			"opened copies on a computer",
			Opened([]string{"a.conf", "b.conf"}, "Notepad++", "laptop", []core.Copy{
				{
					Real:   "/root/a.conf",
					Caller: "sudoedit",
				},
				{Real: "/root/b.conf", Caller: "sudoedit"},
			}, false),
			"Opened a.conf and b.conf in Notepad++ on laptop (sudoedit of /root/a.conf and /root/b.conf). " +
				"Press Enter to apply, or C to cancel.",
		},
		{
			"opened copies named by their paths",
			Opened([]string{"/root/a/same.conf", "/root/b/same.conf"}, "Notepad++", "", []core.Copy{
				{
					Real:   "/root/a/same.conf",
					Caller: "sudoedit",
				},
				{Real: "/root/b/same.conf", Caller: "sudoedit"},
			}, false),
			"Opened /root/a/same.conf and /root/b/same.conf in Notepad++. Press Enter to apply, or C to cancel.",
		},
		{
			"unknown choose setting",
			UnknownChooseSetting("yes"),
			`Problem: REDIT_CHOOSE_COMPUTER is set to "yes", which redit does not know, so redit asks only when ` +
				"several computers answer. Set it to ask, or unset it.",
		},
		{
			"choose computer, head",
			ChooseComputer([]string{"desktop-ab12", "laptop"}, true)[0],
			"Choose: redit-local answers on more than one computer. Press the number of the one you are at, " +
				"T to use a terminal editor on this server, or C to cancel.",
		},
		{
			"choose one computer, no terminal editor",
			ChooseComputer([]string{"laptop"}, false)[0],
			"Choose: redit-local answers on laptop, but redit cannot tell that it is the computer you are at. " +
				"Press 1 to open the files there, or C to cancel.",
		},
		{
			"choose computer, no terminal editor",
			ChooseComputer([]string{"desktop-ab12", "laptop"}, false)[0],
			"Choose: redit-local answers on more than one computer. Press the number of the one you are at, " +
				"or C to cancel.",
		},
		{
			"choose computer, first",
			ChooseComputer([]string{"desktop-ab12", "laptop"}, true)[1],
			"1, desktop-ab12.",
		},
		{
			"choose computer, second",
			ChooseComputer([]string{"desktop-ab12", "laptop"}, true)[2],
			"2, laptop.",
		},
		{
			"stale removed",
			StaleRemoved([]string{"/run/user/1000/redit-pc.sock"}, true),
			"Removed: /run/user/1000/redit-pc.sock, a socket an earlier SSH connection left behind. It may have " +
				"kept this connection from reaching redit-local; reconnect with ssh to edit on your computer.",
		},
		{
			"stales removed",
			StaleRemoved([]string{"/a/redit-pc.sock", "/a/redit-laptop.sock"}, false),
			"Removed: /a/redit-pc.sock and /a/redit-laptop.sock, sockets earlier SSH connections left behind.",
		},
		{
			"stale not removed",
			StaleNotRemoved("/run/user/1000/redit-pc.sock", syscall.EACCES, true),
			"Problem: redit could not remove /run/user/1000/redit-pc.sock, a socket an earlier SSH connection " +
				"left behind (permission denied). Remove it with: rm /run/user/1000/redit-pc.sock, then reconnect with ssh.",
		},
		{
			"stale of one connection not removed",
			StaleNotRemoved("/home/u/.redit/redit-pc.0123456789abcdef.sock", syscall.EACCES, false),
			"Problem: redit could not remove /home/u/.redit/redit-pc.0123456789abcdef.sock, a socket an earlier " +
				"SSH connection left behind (permission denied). Remove it with: rm " +
				"/home/u/.redit/redit-pc.0123456789abcdef.sock.",
		},
		{
			"named twice",
			NamedTwice("/etc/hosts"),
			"Problem: /etc/hosts is named more than once. Name each file once.",
		},
		{
			"too many",
			TooMany(21),
			"Problem: redit opens at most 20 files at once, and 21 were named. Edit fewer files at a time.",
		},
		{
			"too much",
			TooMuch(),
			"Problem: the files together are larger than 40 MiB. Edit fewer files at a time.",
		},
		{
			"key missing",
			KeyMissing("/home/u/.redit/keys/pc.key"),
			"Problem: this server has no key for your computer: " +
				"/home/u/.redit/keys/pc.key is missing. Run redit-local setup for this server again on your computer.",
		},
		{
			"key not private",
			KeyNotPrivate("/home/u/.redit/keys/pc.key"),
			"Problem: the key /home/u/.redit/keys/pc.key " +
				"is not private to you. Make it private with: chmod 600 /home/u/.redit/keys/pc.key",
		},
		{
			"key unusable",
			KeyUnusable("/k/pc.key", errors.New("it does not hold 64 hexadecimal digits")),
			"Problem: the key /k/pc.key cannot be used (it does not hold 64 hexadecimal digits). " +
				"Run redit-local setup for this server again on your computer.",
		},
		{
			"helper stopped",
			HelperStopped(two),
			"Problem: redit-local stopped answering, so nothing was written to a.conf and b.conf. Your edited copies stay on your computer. " +
				"Look at redit-local on your computer for why, then run redit again.",
		},
		{
			"connection closed",
			ConnectionClosed([]string{"hosts"}),
			"Problem: redit-local closed the connection, so nothing was written to hosts. Your edited copy stays on your computer. " +
				"Look at redit-local on your computer for why, then run redit again.",
		},
		{
			"copy kept",
			NoPermission("/etc/hosts", CopyStays),
			"Problem: no permission to change /etc/hosts. " +
				"Your edited copy stays on your computer. Use: sudoedit /etc/hosts",
		},
		{
			"fallback",
			Fallback([]string{"hosts"}, "nano", false),
			"Fallback: hosts opens in nano on this server, because redit-local did not answer.",
		},
		{
			"no fallback after T",
			NoFallback(true),
			"Problem: you chose a terminal editor here, and neither nano nor vi is installed here. " +
				"Install nano here, or set REDIT_FALLBACK to a terminal editor.",
		},
		{
			"fallback chosen",
			Fallback([]string{"hosts"}, "nano", true),
			"Fallback: hosts opens in nano on this server, as you chose.",
		},
		{
			"fallback, two files",
			Fallback([]string{"a.conf", "b.conf"}, "vi", false),
			"Fallback: a.conf and b.conf open in vi on this server, because redit-local did not answer.",
		},
		{
			"fallback missing",
			FallbackMissing("nano -R", false),
			"Problem: redit-local did not answer, and REDIT_FALLBACK names nano -R, which is not a program here. " +
				"Set REDIT_FALLBACK to the name or path of a terminal editor that runs here, without arguments.",
		},
		{
			"no fallback",
			NoFallback(false),
			"Problem: redit-local did not answer, and neither nano nor vi is installed here. " +
				"Install nano here, or set REDIT_FALLBACK to a terminal editor.",
		},
		{
			"fallback is redit",
			FallbackIsRedit("/usr/local/bin/editor", false),
			"Problem: redit-local did not answer, and the fallback editor /usr/local/bin/editor is redit itself. " +
				"Set REDIT_FALLBACK to the name or path of a terminal editor that runs here, without arguments.",
		},
		{
			"fallback loop",
			FallbackLoop(false),
			"Problem: redit-local did not answer, and the fallback editor started redit again. " +
				"Set REDIT_FALLBACK to a terminal editor itself, such as nano, not a command that starts the one EDITOR names.",
		},
		{
			"fallback not started",
			FallbackNotStarted(
				"/usr/bin/nano",
				&fs.PathError{Op: "exec", Path: "/usr/bin/nano", Err: fs.ErrPermission}, false),

			"Problem: redit-local did not answer, and the fallback editor /usr/bin/nano did not start: permission denied. " +
				"Set REDIT_FALLBACK to the name or path of a terminal editor that runs here, without arguments.",
		},
		{
			"edited as UTF-16",
			EditedNotText("hosts", core.ErrBinary),
			"Problem: your edited copy of hosts has a NUL byte, " +
				"so it is not a text file; it may have been saved as UTF-16. Save it as UTF-8 in your editor and press " +
				"Enter again, or press C to cancel.",
		},
		{
			"edited too large",
			EditedNotText("hosts", core.ErrTooLarge),
			"Problem: your edited copy of hosts is larger " +
				"than 8 MiB. Make it smaller in your editor and press Enter again, or press C to cancel.",
		},
		{
			"edited, other",
			EditedNotText("hosts", proto.ErrClosed),
			"Problem: redit-local closed the connection. " +
				"Look at redit-local on your computer for why, then run redit again.",
		},
	}
	checkLines(t, tests)
}

func TestProblem(t *testing.T) {
	t.Parallel()
	_, optionErr := core.ParseArgs([]string{"--wait", "a"})
	tests := []struct {
		name string
		err  error
		want string
	}{
		{
			"no files",
			core.ErrNoFiles,
			"Problem: no file was named. Run redit with the file to edit, for example: redit /etc/hosts",
		},
		{
			"an option",
			optionErr,
			"Problem: redit takes only file names, and --wait is an option. Set redit's options " +
				"in its REDIT_ variables, or put two dashes before a file name that starts with a dash.",
		},
		{
			"version with files",
			&core.OptionError{Arg: "--version"},
			"Problem: redit takes --version only on its own. Run redit --version, or put two dashes before a " +
				"file named --version.",
		},
		{
			"not text",
			core.ErrBinary,
			"Problem: hosts has a NUL byte, so it is not a text file. redit edits text files only.",
		},
		{
			"too large",
			fmt.Errorf("read: %w", core.ErrTooLarge),
			"Problem: hosts is larger than 8 MiB. redit edits smaller files only.",
		},
		{"wrong key", proto.ErrWrongKey, "Problem: redit and redit-local hold different keys. " +
			"Run redit-local setup for this server again on your computer."},
		{
			"older helper",
			&proto.VersionError{Ours: 2, Theirs: 1},
			"Problem: redit speaks protocol version 2 " +
				"and redit-local version 1. Update redit-local on your computer.",
		},
		{
			"older redit",
			&proto.VersionError{Ours: 1, Theirs: 2},
			"Problem: redit speaks protocol version 1 " +
				"and redit-local version 2. Update redit on this server.",
		},
		{"closed", proto.ErrClosed, "Problem: redit-local closed the connection. " +
			"Look at redit-local on your computer for why, then run redit again."},
		{
			"bad message",
			fmt.Errorf("%w: the open message has no files", proto.ErrBadMessage),
			"Problem: redit could not read what redit-local sent. Another program may be using redit-local's port, " +
				"or the two are different versions: check that redit-local run is running, and update both.",
		},
		{
			"too large a message",
			&proto.FrameSizeError{Size: 9999, Limit: 4096},
			"Problem: redit could not read what redit-local sent. Another program may be using redit-local's port, " +
				"or the two are different versions: check that redit-local run is running, and update both.",
		},
		{
			"helper's error",
			&proto.RemoteError{Code: "editor-failed", Text: "notepad++.exe was not found"},
			"Problem: redit-local reported editor failed: notepad++.exe was not found. " +
				"Look at redit-local on your computer for why, then run redit again.",
		},
		{
			"helper's code only",
			&proto.RemoteError{Code: "busy"},
			"Problem: redit-local reported busy. " +
				"Look at redit-local on your computer for why, then run redit again.",
		},
		{
			"file system",
			&fs.PathError{Op: "read", Path: "/etc/x", Err: syscall.EIO},
			"Problem: hosts: " + syscall.EIO.Error() + ". Run redit again, and if it fails the same way, report it.",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := Problem("hosts", tt.err)
			if got != tt.want {
				t.Errorf("got  %q\nwant %q", got, tt.want)
			}
			checkSpoken(t, got)
		})
	}
}

// lineTest is a line and the words it must have.
type lineTest struct{ name, got, want string }

// checkLines checks each line's words and that it reads well aloud.
func checkLines(t *testing.T, tests []lineTest) {
	t.Helper()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if tt.got != tt.want {
				t.Errorf("got  %q\nwant %q", tt.got, tt.want)
			}
			checkSpoken(t, tt.got)
		})
	}
}

// numberedChoice is a line of a list under a Choose line, such as "2,
// Notepad++.", the one kind of line without a status word: each choice is
// said on its own, with its number first.
var numberedChoice = regexp.MustCompile(`^[1-9]\d*, `)

// A redit older than redit-local that is not setup's says how to update
// the copy, with both paths quoted for the shell, and sudo only for root's.
func TestVersionOfCopy(t *testing.T) {
	t.Parallel()
	older := &proto.VersionError{Ours: 1, Theirs: 2}
	const said = "Problem: redit speaks protocol version 1 and redit-local version 2. This redit, %s, is not the one " +
		"redit-local setup installs, and setup does not update it. Run redit-local setup for this server if you have " +
		"not, then update this copy with: %sinstall -m 755 '/home/my user/.local/bin/redit' %s"
	checkLines(t, []lineTest{
		{
			"root's copy",
			VersionOfCopy(older, "/usr/local/bin/redit", "/home/my user/.local/bin/redit", true),
			fmt.Sprintf(said, "/usr/local/bin/redit", "sudo ", "/usr/local/bin/redit"),
		},
		{
			"the user's copy",
			VersionOfCopy(
				older,
				"/home/my user/bin/redit",
				"/home/my user/.local/bin/redit",
				false,
			),
			fmt.Sprintf(said, "/home/my user/bin/redit", "", "'/home/my user/bin/redit'"),
		},
	})
}

// checkSpoken checks a line for what reads badly with a screen reader: no
// status word first, control characters, or symbols drawn as tables.
func checkSpoken(t *testing.T, line string) {
	t.Helper()
	words := []string{
		"Ready: ",
		"Opened ",
		"Saved ",
		"Unchanged: ",
		"Cancelled: ",
		"Kept: ",
		"Choose: ",
		"Create: ",
		"Restored: ",
		"Deleted: ",
		"Left: ",
		"Created ",
		"Not created: ",
		"New: ",
		"Skipped: ",
		"Change: ",
		"Make this change? ",
		"Which editor? ",
		"Done: ",
		"Fallback: ",
		"Removed: ",
		"OK: ",
		"Default: ",
		"Empty: ",
		"Stopping: ",
		"Stopped: ",
		"Not running: ",
		"Version: ",
		"Checking: ",
		"Waiting: ",
		"Problem: ",
	}
	if !hasAnyPrefix(line, words) && !numberedChoice.MatchString(line) {
		t.Errorf("%q does not start with a status word", line)
	}
	if strings.ContainsFunc(line, unicode.IsControl) || strings.ContainsAny(line, "|─│┌*#") {
		t.Errorf("%q has characters that read badly", line)
	}
}

func hasAnyPrefix(s string, prefixes []string) bool {
	for _, p := range prefixes {
		if strings.HasPrefix(s, p) {
			return true
		}
	}
	return false
}

func TestSay(t *testing.T) {
	t.Parallel()
	var buf bytes.Buffer
	if err := Say(&buf, "Saved x."); err != nil || buf.String() != "Saved x.\n" {
		t.Errorf("Say wrote %q, error %v", buf.String(), err)
	}
	buf.Reset()
	if err := Say(
		&buf,
		Saved("a\nb\x1b[2J\r", core.Repairs{}),
	); err != nil ||
		buf.String() != "Saved a_b_[2J_.\n" {
		t.Errorf("Say wrote %q, error %v; want control characters replaced", buf.String(), err)
	}
	if err := Say(failingWriter{}, "x"); err == nil {
		t.Error("Say did not report a failed write")
	}
}

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, errors.New("closed") }
