# Local editors, knowing when the user is done, and temp files for redit's helper

Researched 2026-12-18 on the owner's Windows 11 PC (Windows 11 Home 25H2, build 26200.9974). Observed on that PC: classic Notepad 10.0.26100.8457 (the Store Notepad is not installed), Notepad++ 8.9.8, Git for Windows' vim.exe, no VS Code or Sublime Text. Versions researched: Go 1.27.5, fsnotify v1.10.1, NVDA 2026.3.2, freedesktop mime-apps spec 1.0.1, XDG base directory spec 0.8, and the current online docs of each editor named below. Everything from outside this PC is linked inline. "Unverified" means reported by a source but not tested here. Nothing was installed or changed, and no editor window was opened.

## Answer

How the helper knows the user is done:

- Keep the planned default: the SSH terminal says "Press Enter to apply, or C to cancel". It works with every editor, including the ones that hand the file to an already running copy and return at once (Store Notepad, Notepad++ without flags, TextEdit, GNOME Text Editor, Mousepad, Pluma).
- When the user presses Enter, the helper reads the temp file from disk and compares a hash with what it sent. Do not rely on file-change events for correctness. If the content is unchanged, the terminal should say "The file was not changed. Did you save it? Press Enter to apply anyway, S to check again, or C to cancel." This catches the most likely mistake: the editor still holding unsaved text (Store Notepad and Notepad++ can keep unsaved text in their own session store when the window closes, without writing the file).
- File watching is optional and only for feedback, such as announcing "saved" in the terminal. If used, watch the temp folder, not the file, because many editors save by writing a new file and renaming it ([fsnotify FAQ](https://github.com/fsnotify/fsnotify)).
- No desktop OS offers a general way to learn that one document window was closed. The only reliable "closed" signals are an editor's own wait option or the editor process exiting. So wait mode is opt-in, per editor, using the built-in rules below. In wait mode, the editor returning counts as Enter; the user can still press C in the terminal to cancel.
- Before writing to the server, redit should check line endings and BOM against the original: if the original had no CR characters and the edited copy has CRLF, convert back to LF; if the original had no UTF-8 BOM and the edited copy starts with one, remove it; then tell the user what was changed. This protects config files whatever the editor does.

Default editor per OS:

- Windows: ask the shell which program opens `.txt`, using `AssocQueryString` with `ASSOCSTR_COMMAND`, and run that command with the temp file's real path. Do not read the `UserChoice` registry key yourself. On this PC that resolves to `C:\WINDOWS\system32\NOTEPAD.EXE %1` (classic Notepad). If the result is classic Notepad or Notepad++, use the matching built-in rule; anything else gets prompt mode.
- macOS: `open -t <file>`, which uses "the default text editor, as determined via LaunchServices" ([open(1)](https://keith.github.io/xcode-man-pages/open.1.html)). That is TextEdit unless the user changed it. Prompt mode. Show a one-time warning about TextEdit's smart quotes and text replacement (see the TextEdit section).
- Linux: if the session has a desktop, `xdg-mime query default text/plain` names the default editor's desktop file ([xdg-mime](https://portland.freedesktop.org/doc/xdg-mime.html)); map known desktop IDs to the built-in rules and otherwise launch that desktop file with the temp path. With no desktop, or if the user prefers, use `$VISUAL`, then `$EDITOR`, in a new terminal window. For Orca users on GNOME, suggest gedit over GNOME Text Editor (see Accessibility).
- On every OS, let the user override with a named built-in rule or an exact command line in redit's local config, and say which editor was chosen the first time.

Temp file naming and location:

- Put each session in its own new folder and keep the original file name inside it, for example `<state dir>/redit/sessions/<random id>/nginx.conf`. The title bar, which screen readers announce, then shows the real name, and two sessions never collide.
- Launch the resolved text editor with that path explicitly. Never open the file "with its default app" by type, because unusual extensions go to the wrong program or to a "Pick an app" dialog. Tested here: `.conf`, `.ini`, `.log`, `.cfg`, `.yaml`, `.toml`, `.md`, `.service` and files with no extension resolve to `OpenWith.exe` ("Pick an app"); `.json` opens Visual Studio and `.xml` opens Microsoft Edge.
- Only if the helper has to fall back to opening by type, append `.txt` (`nginx.conf.txt`) and strip it again when reading back.
- On Windows, replace characters that are not allowed in Windows file names and add a suffix to reserved names such as `CON` or `NUL` ([Microsoft: naming files](https://learn.microsoft.com/en-us/windows/win32/fileio/naming-a-file)).
- Location: `%LOCALAPPDATA%\redit\sessions` on Windows, `~/Library/Application Support/redit/sessions` on macOS, `$XDG_STATE_HOME/redit/sessions` (default `~/.local/state`) on Linux. These are per user and are not swept by temp cleaners. Keep the session folder until the server confirms the write, keep it after a failure and print its path, and delete old sessions after a set number of days.

Built-in launch rules (the exact command; `FILE` is the temp path):

- Classic Windows Notepad, wait mode: `C:\Windows\System32\notepad.exe FILE`, waiting for the process. Only when the Store Notepad is not installed or its app execution alias is off; otherwise prompt mode.
- Windows Notepad from the Store: `notepad.exe FILE`, prompt mode only.
- Notepad++, wait mode: `"C:\Program Files\Notepad++\notepad++.exe" -multiInst -nosession -notabbar FILE`, waiting for the process ([Git for Windows](https://gitforwindows.org/setting-your-core-editor-e-g-notepad-plus-plus-)).
- VS Code, wait mode: `code --wait --new-window FILE` ([VS Code CLI](https://code.visualstudio.com/docs/configure/command-line)).
- Sublime Text, wait mode: `subl --wait --new-window FILE` ([Sublime Text CLI](https://www.sublimetext.com/docs/command_line.html)).
- TextEdit: `open -t FILE` or `open -e FILE`, prompt mode only.
- BBEdit, wait mode: `bbedit --wait --resume FILE` (see the BBEdit caveat below).
- CotEditor, wait mode: `cot --wait FILE` ([cot](https://coteditor.com/cot)).
- gedit, wait mode: `gedit --wait FILE` ([gedit(1)](https://man.archlinux.org/man/gedit.1.en.txt)).
- GNOME Text Editor: `gnome-text-editor FILE`, prompt mode only.
- Kate, wait mode: `kate --block FILE` ([kate(1)](https://man.archlinux.org/man/kate.1.en.txt)).
- Pluma and Mousepad: `pluma FILE` and `mousepad FILE`, prompt mode only.
- Emacs, wait mode: `emacsclient -c FILE` ([emacsclient options](https://www.gnu.org/software/emacs/manual/html_node/emacs/emacsclient-Options.html)).
- gVim, wait mode: `gvim -f FILE` ([gui_x11](https://vimhelp.org/gui_x11.txt.html)).
- Terminal editors (vim, nvim, nano) in a local window, wait mode: on Windows start the editor in a new console and wait for the editor process; on Linux `gnome-terminal --wait -- vim FILE`; on macOS prompt mode only.

## What was checked on this PC

All checks were read-only.

- `where.exe notepad notepad++ code subl nvim vim` found `C:\Windows\System32\notepad.exe`, `C:\Windows\notepad.exe` and Git for Windows' `vim.exe`; Notepad++, VS Code, Sublime Text and Neovim are not on PATH. Notepad++ 8.9.8 is installed in `C:\Program Files\Notepad++`.
- Both `notepad.exe` files are version 10.0.26100.8457. `Get-AppxPackage *Notepad*` lists only a `NotepadPlusPlus` package (Notepad++'s shell extension); `Microsoft.WindowsNotepad` is not installed. There is no `notepad.exe` alias in `%LOCALAPPDATA%\Microsoft\WindowsApps`, and no Image File Execution Options key for `notepad.exe`. So on this PC, `notepad.exe` is the classic program.
- Three Notepad windows were already open and showed up as three separate `notepad.exe` processes. That fits classic Notepad's one-process-per-window design, which is what makes waiting on the process work. The wait itself was not tested (see Not tested).
- `cmd /c assoc .txt` gives `.txt=txtfilelegacy`. `cmd /c ftype txtfile` says the type is not found. `HKCR\txtfilelegacy\shell\open\command` is `%SystemRoot%\system32\NOTEPAD.EXE %1`.
- The `UserChoice` key for `.txt` names `AppX4ztfk9wxr86nxmzzq47px0nh0e58b8fw`, a ProgId that no longer exists (probably a removed Store Notepad). A newer sibling key, `UserChoiceLatest\ProgId`, names `txtfilelegacy`. Calling `AssocQueryString` from PowerShell gave the right answer, Notepad. Reading `UserChoice` directly would have given a dead ProgId. Windows protects these keys with an undocumented hash ([Mozilla's WindowsUserChoice.cpp](https://sources.debian.org/src/firefox/149.0-1/browser/components/shell/WindowsUserChoice.cpp)), so redit must only read associations through the shell API, never write them.
- `AssocQueryString` results for other extensions are listed in the Answer above.
- `%TEMP%` is the per-user `AppData\Local\Temp`, but its access list also grants Modify to a local group and two other accounts created by sandboxing tools on this PC. A per-user temp folder is therefore not guaranteed to be private on Windows (see the temp file section).
- Storage Sense is on, with its temporary-file cleanup on.
- Notepad++'s `config.xml` shows the new-document defaults `format="0"` (Windows line endings) and `encoding="4"`, session snapshot mode on, and multi-instance mode off (the default).
- A hidden-window wait test with classic Notepad was planned, but the session's permission system blocked it, so it was not run.

## Windows Notepad

Classic Notepad is a single-window program: each window is its own process, as seen on this PC. Starting `C:\Windows\System32\notepad.exe FILE` and waiting for that process should therefore wait until the user closes the window. Git for Windows has supported `notepad` as a commit editor since 2015, and since v2.29.2(3) "without manual configuration" ([Git for Windows release notes](https://raw.githubusercontent.com/git-for-windows/build-extra/main/ReleaseNotes.md)), which only works if the call blocks. Unverified here.

The Windows 11 Notepad from the Microsoft Store is different. When it is installed, an Image File Execution Options entry for `notepad.exe` with `AppExecutionAliasRedirect = 1` and `FilterFullPath = C:\Windows\System32\notepad.exe` sends even the full System32 path to the Store app ([Hexacorn, 2024](https://www.hexacorn.com/blog/?p=9580); a third-party analysis, not Microsoft documentation). Turning off the Notepad alias under Settings, Apps, Advanced app settings, App execution aliases brings back the classic program ([Microsoft Q&A answer](https://learn.microsoft.com/en-us/answers/questions/5656024/call-notepad)). The Store Notepad has tabs, and "a new app setting lets you customize whether files open in new tabs or a new window by default" ([Windows Insider blog](https://blogs.windows.com/windows-insider/2023/01/19/tabs-in-notepad-begins-rolling-out-to-windows-insiders/)).

I found no Microsoft statement on whether `notepad.exe FILE` blocks with the Store Notepad. A developer reported that on Windows 11, waiting on `notepad` returned exit code 0 at once, and the answer explained that the alias starts other processes ([Stack Overflow question 79605750, via a mirror](https://coderapp.vercel.app/answer/79605750); anecdotal, unverified). With "open in new tab" set and a Notepad window already open, the file goes into the existing window, so no new process could stay alive until the tab closes. My conclusion, unverified: treat the Store Notepad as prompt mode only. redit can detect it by checking for the `Microsoft.WindowsNotepad` package or the IFEO key above.

The Store Notepad also keeps unsaved text in its session when the window closes, depending on its "When Notepad starts" setting ([OSNews](https://www.osnews.com/story/136881/microsoft-adds-autosave-to-notepad/); [Microsoft Q&A](https://learn.microsoft.com/en-us/answers/questions/3873612/windows-11-notepad-session-data-location); both secondary). Closing the window therefore does not mean the file was saved, which is why the unchanged-content check in the Answer matters.

Saving: since Windows 10 1809, Notepad keeps existing files' line endings (LF, CR or CRLF); new files get CRLF ([Microsoft devblog, 2018](https://devblogs.microsoft.com/commandline/extended-eol-in-notepad/)). The Windows 11 Notepad is built on RichEdit, which detects the first line ending in the file and uses it when saving ([Murray Sargent, Microsoft, 2022](https://devblogs.microsoft.com/math-in-office/windows-11-notepad/)). A file with mixed endings may therefore be made uniform. Unverified. Since build 18298 (Windows 10 1903), new files default to UTF-8 without BOM, with "UTF-8 with BOM" a separate choice ([CDRinfo report](https://cdrinfo.com/d7/content/latest-windows-build-improves-notepad); secondary, I did not find the original Insider post). I found no source on whether Notepad adds a final newline; it is not known to, but this is unverified.

## Notepad++

The command-line options are documented as: `-multiInst` "Launch another Notepad++ instance, so user can have several Notepad++ simultaneously", `-nosession` "Launch Notepad++ without previous session", and `-notabbar` "Launch Notepad++ without tabbar" ([Notepad++ manual](https://npp-user-manual.org/docs/command-prompt/)). The manual does not describe waiting. Without `-multiInst`, a running Notepad++ receives the file and the new process exits: "Plain notepad++ will only tell the already running instance to open the file before exiting" ([github/gitpad issue 24](https://github.com/github/gitpad/issues/24)). Git for Windows recommends `'C:/Program Files/Notepad++/notepad++.exe' -multiInst -notabbar -nosession -noplugin` so each call gets "a new, separate, simple window" and Git continues when it closes ([Git for Windows](https://gitforwindows.org/setting-your-core-editor-e-g-notepad-plus-plus-)).

redit should leave out `-noplugin`, because the NVDA add-on for Notepad++ works through NVDA, not as a Notepad++ plugin, and the user may rely on Notepad++ plugins. This is a judgement call; Git for Windows does not explain why it adds `-noplugin`.

The manual warns that when several instances run, "only the last instance closed saves its changed settings" and periodic backup "works only for the first instance" ([Notepad++ preferences](https://npp-user-manual.org/docs/preferences/)). With session snapshot on (the default on this PC), closing Notepad++ with unsaved changes does not prompt to save. Whether that also applies to a `-nosession` instance is unverified. Again, the unchanged-content check covers it.

Saving: the New Document preferences set the line ending and encoding for new files only ([Notepad++ preferences](https://npp-user-manual.org/docs/preferences/)). The manual does not say in so many words that opened files keep their line endings. Notepad++ shows and keeps each file's detected format, but that is unverified from a primary source. It offers both "UTF-8" and "UTF-8 with BOM". A Notepad++ forum thread traced an unexpected added final newline to the EditorConfig plugin's `insert_final_newline` setting, not Notepad++ itself ([Notepad++ community](https://community.notepad-plus-plus.org/topic/26625/why-is-a-n-appended-at-the-end-of-my-txt-file/5)).

## VS Code and Sublime Text

VS Code documents `-w` or `--wait` as "Wait for the files to be closed before returning", and `-n` or `--new-window` as opening a new session instead of restoring the previous one ([VS Code CLI](https://code.visualstudio.com/docs/configure/command-line)). It waits for the file's tab, not the window, and works with a running copy because the `code` command talks to it. redit's rule is `code --wait --new-window FILE`.

Sublime Text documents `--wait` as "Wait for the files to be closed before returning" and `--new-window` as "Open a new window", and suggests `subl -w` as `$EDITOR` ([Sublime Text CLI](https://www.sublimetext.com/docs/command_line.html)). On Windows the helper is `subl.exe` in the install folder. Sublime saves atomically by default through its `atomic_save` setting ([Sublime forum](https://forum.sublimetext.com/t/why-is-atomic-save-useful/9291)).

## Notepad4, Notepad2 and EdSharp

Notepad4's wiki only lists the `/g` switches and points to Help, Command Line Help for the rest ([Notepad4 wiki](https://github.com/zufuliu/notepad4/wiki/Command-Line-Switches)). Its ancestor Notepad2 4.2.25 documents `/n` "Always open a new Notepad2 window" and `/r` "Reuse Notepad2 window" ([Notepad2.txt](https://user.it.uu.se/~hesc0353/notepad2/@flos-freeware.ch/Notepad2.txt)). If Notepad4 kept `/n`, then `Notepad4.exe /n FILE` with a process wait should work. Unverified; leave it as a user-defined command rather than a built-in rule.

EdSharp, a Windows editor written for screen reader users by Jamal Mazrui, has a user guide from version 4.0 (May 2017) and no later release that I found ([EdSharp on GitHub](https://www.github.com/jhomme/EdSharp)). A December 2024 thread on a blind programmers' list reported trouble using it with JAWS and recommended VS Code instead ([NFBCS list](https://nfbnet.org/pipermail/nfbcs_nfbnet.org/2024-December/018526.html)). Not a built-in rule. I found no other maintained screen-reader-specific Windows text editor.

## TextEdit, BBEdit and CotEditor on macOS

`open` options, from the man page ([open(1)](https://keith.github.io/xcode-man-pages/open.1.html)): `-W` "Causes open to wait until the applications it opens (or that were already open) have exited", `-n` "Open a new instance of the application(s) even if one is already running", `-e` "Causes the file to be opened with the TextEdit application", `-t` "Causes the file to be opened with the default text editor, as determined via LaunchServices", and `-F` opens the app without restoring windows. This confirms that `open -W -n -a TextEdit FILE` waits for that TextEdit process to quit, not for the document to close. Closing the window does not normally quit TextEdit, so the user would have to press Command-Q, and macOS may also quit an idle app with no windows on its own. Both points are unverified. TextEdit gets prompt mode only.

TextEdit's settings ([Apple: TextEdit settings](https://support.apple.com/guide/textedit/change-textedit-settings-txted1063/mac)) include "Smart quotes", "Smart dashes" (double hyphen becomes an em dash), "Text replacement" (for example "teh" becomes "the"), and "Smart quotes and dashes in rich text documents only". If that last option is deselected, the substitutions apply "in rich text, plain text, and HTML documents". Any of these could corrupt a config file. The page does not state the defaults. There is also a per-document menu, Edit, Substitutions. Users report smart quotes still appearing in plain-text mode after turning settings off ([cocoa-dev, 2014](https://lists.apple.com/archives/cocoa-dev/2014/Jun/msg00372.html); [Apple Community](https://discussions.apple.com/thread/6436023); anecdotal). Opening a `.txt` or other non-RTF file makes it a plain-text document, but that alone does not turn off substitutions. redit should warn TextEdit users once and point to Edit, Substitutions and the "rich text documents only" setting. The extension does not control this, and I found no way to force it per launch.

TextEdit's "Add '.txt' extension to plain text files" setting applies when saving ([Apple: TextEdit settings](https://support.apple.com/guide/textedit/change-textedit-settings-txted1063/mac)). Whether it renames an existing file with another extension on a plain Save is unverified; the helper should also look for `FILE.txt` in the session folder if `FILE` is unchanged. TextEdit saves through NSDocument's safe save, which "minimizes the danger of leaving the disk ... in an inconsistent state" and renames the old revision ([Apple: writeSafely](https://developer.apple.com/documentation/appkit/nsdocument/writesafely(to:oftype:for:))). In practice that is a write-then-replace, so the file's identity changes on save.

BBEdit: the command-line tool must be installed from BBEdit's menu, and `bbedit --wait --resume` is the usual `$EDITOR` setting. `--wait` waits for the document to close and `--resume` brings the terminal back to the front ([BBEdit Talk thread](https://groups.google.com/g/bbedit/c/wv5bTAzmkPQ); [git-config thread](https://groups.google.com/g/bbedit/c/sdSpihITPH8); community posts, not Bare Bones staff). One user reported the tool returning at once when BBEdit was not already running. That is old and unverified; redit's rule can protect against it by treating a return within a second or two as "not waited" and falling back to the prompt.

CotEditor: `cot --help` lists `-w, --wait  wait for opened file to be closed`. The `cot` tool is inside the app and is linked with `ln -s /Applications/CotEditor.app/Contents/SharedSupport/bin/cot /usr/local/bin/cot` ([cot](https://coteditor.com/cot)).

## Linux GUI editors

gedit: `-w, --wait` "Open files and block the gedit process", and `-s, --standalone` "Run gedit in standalone mode" ([gedit(1)](https://man.archlinux.org/man/gedit.1.en.txt)). The wait follows the files it opened, not the whole app. It has broken in the past (a 2014 report of Git no longer waiting, [gedit-list](https://mail.gnome.org/archives/gedit-list/2014-November/msg00017.html); a 2014 fix, [commits-list](https://lists.gnome.org/archives/commits-list/2014-February/msg02864.html)). Use the same "returned too fast" fallback.

GNOME Text Editor has been GNOME's default since GNOME 42 and Ubuntu's since 22.10 ([Ubuntu Discourse](https://discourse.ubuntu.com/t/proposal-gnome-text-editor-as-default-text-editor/28286)). It has an open request titled "Add support for --wait flag" ([GNOME Text Editor issue 449](https://gitlab.gnome.org/GNOME/gnome-text-editor/-/issues/449)); I could not load the issue to check whether it is still open. Prompt mode only. Whether `--standalone` makes the process last as long as the window is unverified.

Kate: `-b, --block` "If using an already running Kate instance, block until it exits, if URLs given to open", and `-n, --new` forces a new instance ([kate(1)](https://man.archlinux.org/man/kate.1.en.txt)). Kate is widely used as `kate -b` for Git, and in practice it returns when the opened document is closed, but the man page wording is ambiguous. Unverified.

Pluma lists `--new-window` and `--new-document` and nothing about waiting ([pluma(1)](https://dyn.manpages.debian.org/unstable/pluma/pluma.1.en.html)). Mousepad's man page lists `--disable-server` but no wait option ([mousepad(1)](https://dyn.manpages.debian.org/unstable/mousepad/mousepad.1.en.html)). Both get prompt mode.

## Emacs, Vim and terminal editors

`emacsclient` waits by default until the buffer is finished with `C-x #`; `-c` "Create a new graphical client frame", and `-n` makes it exit at once ([emacsclient options](https://www.gnu.org/software/emacs/manual/html_node/emacs/emacsclient-Options.html)). Rule: `emacsclient -c FILE`, with `-a ""` if the user wants a daemon started when none is running.

gVim forks and returns unless started with `-f` or `--nofork`; the help names exactly the case of "a mail program that waits for gvim to exit" ([gui_x11](https://vimhelp.org/gui_x11.txt.html)). Vim's `'backupcopy'` option decides whether a save overwrites the file in place (`yes`) or renames it and writes a new one (`no`); with `auto`, inotify-based watchers can miss the change ([options.txt](https://vimhelp.org/options.txt.html)). This is one more reason to watch the folder and to rely on the hash check.

A terminal editor in a local window needs a terminal that can be waited on:

- Windows: `wt.exe` is "merely a small alias launcher" for the Store-packaged Windows Terminal ([Rick Strahl](https://weblog.west-wind.com/posts/2021/Feb/04/Opening-an-Admin-Windows-Terminal-from-Visual-Studio)), and I found no documented way to wait on it. Instead, the helper should start the editor itself (for example `vim.exe FILE`) with a new console (`CREATE_NEW_CONSOLE`) and wait for that process. Whichever program hosts the console, the editor process stays the helper's child. Unverified.
- Linux: `gnome-terminal --wait -- vim FILE` waits "until the terminal's child exits". Old versions (3.28) could hang if the window was closed with the mouse ([Launchpad bug 1871805](https://bugs.launchpad.net/bugs/1871805); [GNOME issue 16](https://gitlab.gnome.org/GNOME/gnome-terminal/issues/16)). `xterm -e vim FILE` blocks by design.
- macOS: Terminal.app has no documented wait. Prompt mode.

## Detecting saves and closes

fsnotify backends ([fsnotify README](https://github.com/fsnotify/fsnotify)): inotify on Linux, kqueue on BSD and macOS, ReadDirectoryChangesW on Windows. FSEvents on macOS and polling are not supported yet. The README says: "Watching individual files (rather than directories) is generally not recommended as many programs (especially editors) update files atomically", and recommends watching the parent directory and filtering on `Event.Name`. It also says to ignore Chmod events, and that "The current NFS and SMB protocols does not provide network level support for file notifications". kqueue needs one open file descriptor per watched file. The Windows buffer defaults to 64 KB and can be raised with `WithBufferSize` ([pkg.go.dev](https://pkg.go.dev/github.com/fsnotify/fsnotify)). v1.10.1 (May 2026) requires Go 1.23 or newer, so it works with Go 1.27.

Save styles that matter for a watcher:

- In place (same file, new content): classic Notepad and Notepad++ are believed to do this (unverified); Vim with `backupcopy=yes`.
- Write a new file and rename it over the old one: Sublime Text with `atomic_save` ([Sublime forum](https://forum.sublimetext.com/t/why-is-atomic-save-useful/9291)), TextEdit and other NSDocument apps ([Apple](https://developer.apple.com/documentation/appkit/nsdocument/writesafely(to:oftype:for:))), Vim with `backupcopy=no` ([options.txt](https://vimhelp.org/options.txt.html)). gedit and Kate are believed to do this too (unverified).

A watcher on the session folder sees both styles, as long as it re-reads by name after a short quiet period. The helper's own folder is on a local disk, so the network-drive limitation does not apply.

Whether a document window was closed: I found no OS API for it. On Windows, macOS and Linux, a process can only learn that another process has exited, or ask that app through its own scripting interface. The documented per-document waits all come from the editors themselves: VS Code and Sublime "wait for the files to be closed", CotEditor waits for the file, gedit installs "wait handlers" on its documents, and emacsclient waits for `C-x #`. This supports the design: wait mode only through an editor's own option, prompt mode everywhere else.

## Accessibility

Update 2026-12-18: the owner uses LINDA on Linux, their own port of NVDA to the Linux desktop, not Orca. LINDA and Orca both read applications through AT-SPI, so the GTK and Qt findings below are a starting point for LINDA, not a result; none of them was tested with LINDA.

Sources here are thin and often old or anecdotal; each is marked.

- Windows Notepad (classic and Windows 11): NVDA 2026.1 fixed caret location reporting in "classic versions of Notepad and other Win32 edit controls" ([NVDA changes](https://download.nvaccess.org/documentation/changes.html)), so NV Access maintains support for it. Notepad is the usual baseline for NVDA users. That is general knowledge, not a cited test. I found no NV Access statement specific to the Windows 11 Notepad.
- Notepad++: NVDA 2026.3 fixed IME composition reporting in Notepad++ ([NVDA changes](https://download.nvaccess.org/documentation/changes.html)), so NV Access treats it as supported. A community NVDA add-on adds Notepad++-specific features ([nvda-notepadPlusPlus](https://github.com/derekriemer/nvda-notepadPlusPlus)). Widely used by NVDA users (anecdotal).
- VS Code: Microsoft documents testing with NVDA and JAWS on Windows, VoiceOver on macOS and Orca on Linux, and a "Screen Reader Optimized" mode. On Linux, if Orca is silent, set `editor.accessibilitySupport` to `on` or the environment variable `ACCESSIBILITY_ENABLED=1` ([VS Code accessibility](https://code.visualstudio.com/docs/configure/accessibility/accessibility)). This is the best-documented option on all three OSes. A 2024 blind programmers' list thread also recommended it ([NFBCS list](https://nfbnet.org/pipermail/nfbcs_nfbnet.org/2024-December/018526.html); anecdotal).
- Sublime Text: users report the editing area is not read by JAWS or NVDA ([Sublime forum](https://forum.sublimetext.com/t/screen-reader/33313); [another thread](https://forum.sublimetext.com/t/screen-reader-accessibility/15530); anecdotal). Do not suggest it to screen reader users.
- TextEdit: a native Cocoa text view. AppleVis users call native apps like TextEdit the most reliable with VoiceOver ([AppleVis thread](https://www.applevis.com/comment/185971); anecdotal). One commenter reports indentation trouble.
- BBEdit: older reports say its text area was inaccessible to VoiceOver (2016-2017, [WebAIM list](https://webaim.org/discussion/mail_message?id=35172); anecdotal). A changelog mirror lists later VoiceOver fixes ([Softpedia changelog](https://mac.softpedia.com/progChangelog/BBEdit-Changelog-1267.html); secondary). The current state is unknown and needs a VoiceOver test before redit suggests it.
- CotEditor: no meaningful accessibility reports found.
- gedit and GNOME Text Editor with Orca: Ubuntu's 24.04 screen-reader guide says GTK4 apps may not expose document content, and for Text Editor says "Replace with Gedit" ([Ubuntu 24.04 guide](https://ubuntu.com/desktop/docs/en/24.04/how-to/troubleshoot/improve-screen-reader-usability)). The current guide says "Many accessibility issues have been resolved with Ubuntu 26.04 LTS" and no longer lists the swap ([current guide](https://ubuntu.com/desktop/docs/en/latest/how-to/troubleshoot/improve-screen-reader-usability)). GNOME's accessibility blog in 2024 called Orca "basically usable" with Text Editor on Wayland ([GNOME a11y blog](https://blogs.gnome.org/a11y/2024/06)). Suggest gedit on 24.04 and older; either on 26.04 and newer.
- Kate with Orca: a 2018 report by Orca's maintainer found line reading and speech interruption problems ([orca-list](https://lists.gnome.org/archives/orca-list/2018-October/msg00375.html)). I found nothing newer. Unknown today.
- Emacs and Vim: usable through a terminal screen reader, or Emacspeak for Emacs. Not researched further.

## Choosing the default editor

Windows: `AssocQueryString` is the documented wrapper around `IQueryAssociations` for reading the association for an extension, ProgID or executable ([Microsoft Learn](https://learn.microsoft.com/en-us/windows/win32/api/shlwapi/nf-shlwapi-assocquerystringw)). `assoc` and `ftype` only show the machine-wide classes and ignore the user's choice, which on this PC gave a misleading `ftype` result. `UserChoice` can be stale, as seen here, and is hash-protected. Use the shell API from Go through `golang.org/x/sys/windows` or a small syscall.

macOS: `open -t FILE` needs no code and asks LaunchServices for the default text editor ([open(1)](https://keith.github.io/xcode-man-pages/open.1.html)). To show the user which app that is, `NSWorkspace` has `urlForApplication(toOpen:)` for a file URL (macOS 10.6 and later, [Apple](https://developer.apple.com/documentation/appkit/nsworkspace/urlforapplication(toopen:)-7qkzf)) and `URLForApplicationToOpenContentType:` for a type such as `public.plain-text` ([NSWorkspace](https://developer.apple.com/documentation/appkit/nsworkspace)). The older `LSCopyDefaultApplicationURLForContentType` is deprecated ([Apple forums](https://developer.apple.com/forums/thread/741305)). From Go without cgo, these can be reached through `osascript -l JavaScript`. Unverified.

Linux: the mime-apps spec looks up `mimeapps.list` in order: `$XDG_CONFIG_HOME/$desktop-mimeapps.list`, `$XDG_CONFIG_HOME/mimeapps.list`, the same two under `$XDG_CONFIG_DIRS`, then deprecated and distribution locations under the data directories. If no default is listed, the implementation "should pick the most-preferred .desktop files associated with the mimetype" ([mime-apps spec: file locations](https://specifications.freedesktop.org/mime-apps/latest/file.html), [default application](https://specifications.freedesktop.org/mime-apps/latest/default.html)). `xdg-mime query default text/plain` returns that desktop file, and `xdg-open` "is for use inside a desktop session only" ([xdg-open](https://portland.freedesktop.org/doc/xdg-open.html)). Do not use `xdg-open FILE` for redit: it chooses by file type, so `.json` or `.xml` may open in a browser. For terminal editors, Debian's `sensible-editor` order is `$VISUAL`, `$EDITOR`, `~/.selected_editor`, `editor`, then `nano-tiny` ([sensible-editor(1)](https://manpages.debian.org/bookworm/sensible-utils/sensible-editor.1.en.html)). redit's helper can follow the first two.

Extension pitfalls: shown on Windows in the checks above. On macOS, `open FILE` uses the type's default app, and an unknown extension may have none; `open -t` avoids that. Unverified. On Linux, MIME detection sniffs content when the extension is unknown, so `.conf` and extensionless files usually come out as `text/plain`. Unverified. Launching the text editor explicitly avoids all of these.

## Temp file location and safety

Go: `os.MkdirTemp` creates the directory "with mode 0o700 (before umask)" and `os.CreateTemp` creates files with 0o600 ([os package, Go 1.27.5](https://pkg.go.dev/os)). On Windows these Unix modes do not set an access list, so the folder inherits its parent's permissions; Go's `os.Chmod` on Windows only uses the read-only bit ([os.Chmod](https://pkg.go.dev/os#Chmod)). On this PC, the parent `%TEMP%` grants Modify to other principals, so the helper should create its session folder and set an explicit owner-only access list with `golang.org/x/sys/windows`.

Windows temp: `GetTempPath2` takes `TMP`, then `TEMP`, then `USERPROFILE`, then the Windows folder; for a SYSTEM process it returns `C:\Windows\SystemTemp` ([Microsoft Learn](https://learn.microsoft.com/en-us/windows/win32/api/fileapi/nf-fileapi-gettemppath2w)). Storage Sense "will clean up unnecessary temporary files" ([Microsoft Support](https://support.microsoft.com/en-us/windows/manage-drive-space-with-storage-sense-654f6ada-7bfc-45e5-966b-e24aded96ad5)). It is on, with temp cleanup, on this PC. A recovery copy should not live in `%TEMP%`.

macOS temp: `$TMPDIR` is a per-user folder under `/var/folders`. The `dirhelper` daemon deletes files there that have not been accessed for 3 days ([Apple developer forums](https://developer.apple.com/forums/thread/71382); older sources, and the threshold is unverified on current macOS). A session left open over a long weekend could lose its file.

Linux temp: systemd's default `tmp.conf` has `q /tmp 1777 root root 10d` and `q /var/tmp 1777 root root 30d` ([systemd tmp.conf](https://raw.githubusercontent.com/systemd/systemd/main/tmpfiles.d/tmp.conf)), so `/tmp` is shared by all users and aged out after 10 days. `$XDG_RUNTIME_DIR` is private (mode 0700) but tied to the login session and "MAY be subjected to periodic clean-up". `$XDG_STATE_HOME`, default `~/.local/state`, is meant for "user-specific state files" ([XDG base directory spec 0.8](https://specifications.freedesktop.org/basedir/latest/)).

Hence the recommendation in the Answer: session folders under a per-user state location (`%LOCALAPPDATA%`, `~/Library/Application Support`, `$XDG_STATE_HOME`), not the system temp folder. Create them with 0700 on Unix and an owner-only access list on Windows. Keep the folder until the server confirms the write. After a failed upload, keep it and tell the user the full path. Prune sessions older than a configurable number of days at helper start-up. Also keep a copy of the original as sent, next to the working file but outside the editor's view (for example `<session>/.original`), so the hash check and any later "what changed" report have a baseline.

## Update 2026-12-19: how the helper starts the editor on Windows

Found while building RD-2.4.3, with Go 1.27.5 on the same PC. On Windows a program receives its whole command line as one string. Go's `exec.Command` quotes arguments the way `CommandLineToArgvW` reads them, and its documentation names cmd.exe, and so every batch file, as an exception with a different unquoting algorithm (the doc comment of `Command` in `os/exec/exec.go` of go1.27.5). A batch file started with a file name from the server as an argument would therefore let characters such as `&`, `%` and `^` in that name run commands. This is the BatBadBut class of flaw ([Flatt Security, BatBadBut](https://flatt.tech/research/posts/batbadbut-you-cant-securely-execute-commands-on-windows/)); Rust's fix for it was bypassed by a trailing dot or space, which Windows drops from a name ([CVE-2024-43402](https://github.com/rust-lang/rust/security/advisories/GHSA-2xg3-7mm6-98jj)).

`exec.Command` replaces its `Path` with the program it found only for a bare name; for a full or relative path without an extension it finds the `.cmd` itself later and leaves `Path` as given (`os/exec/exec.go`, `Command` and `Start`). `exec.LookPath` applies `PATHEXT` to bare, relative and full names alike (`os/exec/lp_windows.go`).

So the helper finds the program with `exec.LookPath` first, drops trailing dots and spaces from what it found, and starts it only when it ends in `.exe` or `.com`, the programs `CreateProcess` starts without cmd.exe. It then starts that exact path. Tested on this PC: a `.cmd`, a `.BAT`, a bare name found on `PATH`, a full and a relative path without the extension, and a name with a trailing dot are all refused before anything runs.

This rules out `code`, which on Windows is `bin\code.cmd` in VS Code's folder, so a built-in VS Code rule on Windows must start `Code.exe` itself. Whether `Code.exe --wait` waits like `code --wait` is unverified.

On macOS and Linux the editor is started in a session of its own (`Setsid`), so Ctrl+C in redit-local's terminal, or closing that terminal, does not reach it; this is tested. On Windows it is started in a process group of its own (`CREATE_NEW_PROCESS_GROUP`), which only makes a console editor ignore Ctrl+C: Ctrl+Break and closing the console still reach every program attached to that console. GUI editors such as Notepad and Notepad++ are not attached to it, so neither applies to them. The Windows flag is not tested.

## Not tested

- Whether `C:\Windows\System32\notepad.exe FILE` blocks until its window closes on this PC. The planned test opened Notepad in a hidden window on a scratch file and closed it by process ID; the permission system blocked it.
- Anything about the Store Notepad: it is not installed here. Whether it returns at once, how the "open in new tab" setting affects it, and its BOM, final-newline and mixed-line-ending behaviour.
- Notepad++ `-multiInst -nosession -notabbar`: whether the process exits only when the window closes, whether closing with unsaved changes prompts in that mode, and whether saving is in place. No GUI editor was launched.
- VS Code, Sublime Text, Notepad4 and EdSharp: not installed here.
- Everything on macOS and Linux: TextEdit substitutions and defaults, `open -t` with unknown extensions, BBEdit `--wait` when BBEdit is not running, `cot --wait`, `gedit --wait`, `kate --block`, GNOME Text Editor `--standalone`, `gnome-terminal --wait`, `xdg-mime` results, and MIME detection of `.conf` and extensionless files.
- All accessibility claims: none were tested with NVDA, VoiceOver or Orca for this document.
- fsnotify behaviour with each editor's save style.
- Waiting on a terminal editor started in a new Windows console when Windows Terminal is the default terminal.
- The Stack Overflow question on the Store Notepad and Java's `waitFor` was read only through a third-party mirror, because Stack Overflow could not be fetched; the mirror was rate-limited when rechecked.

## Update 2026-12-19, finding where an editor is installed

On Windows, an installer records where its program is under `SOFTWARE\Microsoft\Windows\CurrentVersion\App Paths\NAME.exe`, the list the Run box and ShellExecute use to start a program by name ([App Paths](https://learn.microsoft.com/en-us/windows/win32/shell/app-registration)). On this PC, Notepad++ 8.9's 64-bit installer wrote `C:\Program Files\Notepad++\notepad++.exe` there under HKLM, `C:\Program Files\Notepad++` as the default value of `HKLM\SOFTWARE\Notepad++`, and an uninstall entry whose `DisplayIcon` is the program (read with PowerShell). redit-local reads App Paths for the user, then for the machine in the 64-bit and 32-bit registry views, then tries the usual folders (RD-10.1). Not tested: a 32-bit or per-user Notepad++ install, and which App Paths entries other editors write.

## Update 2026-12-20, the tab bar

redit's Notepad++ rule no longer passes `-notabbar` (RD-3.1). redit now sends several files in one session, and the owner usually works with them as tabs in one window, so the rule starts Notepad++ as `-multiInst -nosession` with every file, and the tab bar shows; a one-file session shows a single tab. The setting `several_files = "windows"` starts Notepad++ once per file instead. The flags above are unchanged in what they do.

## Update 2026-12-20, starting at a line

Read on 2026-12-20 in the Notepad++ user manual's command-line page, which shows no date or version for the page as a whole ([Notepad++ manual](https://npp-user-manual.org/docs/command-prompt/)). `-n` is "Scroll to indicated line (_LineNumber_) on `filepath`", written `[-nLineNumber]` in the usage line, so the number follows with no space, as in `-n42`. `-c` does the same for a column, `[-cColumnNumber]`. The page says "The order of the options is not important", and that options are case sensitive. It does not say whether `-n` applies to every file on the command line or to one, so redit passes it only when a session has one file (RD-3.3). No option to start classic Notepad or the Notepad from the Microsoft Store at a line was found; this is unverified, as no documentation of Notepad's command line was read for it. Not tested here: running Notepad++ with `-n`, which would open a window.

## Update 2026-12-20, wait mode

Wait mode is built (RD-4.1): the rules for classic Notepad and Notepad++ (with `-multiInst`) wait for the editor's process, and closing it applies. Two guards against a launcher that hands the file on and exits, as the Store Notepad's does. redit-local reads the Image File Execution Options key of `notepad.exe` under `HKLM\SOFTWARE\Microsoft\Windows NT\CurrentVersion`, and when one of its subkeys has `AppExecutionAliasRedirect` set, as the analysis above describes, the notepad rule does not wait; an entry it cannot read counts as the Store Notepad's too. And any editor process that exits within three seconds of starting is taken as having handed the files on, not closed. The three seconds were chosen, not measured. On this PC there is no such key, so classic Notepad waits here. Not tested: a PC with the Store Notepad, where the key's layout is taken from the analysis cited above; closing classic Notepad or Notepad++ for real, since tests open no window.

## Update 2026-12-20, the system's default editor

RD-4.2 made the system's own text editor the default, and these results come from building it on this PC (Windows 11 26200, Go 1.27.5).

- `AssocQueryStringW` with `ASSOCSTR_EXECUTABLE` and the open verb gives `C:\WINDOWS\system32\NOTEPAD.EXE` for `.txt`, matching the notepad rule's place. With no flags, an extension nothing opens gives `C:\WINDOWS\system32\OpenWith.exe`, the "Pick an app" dialog. With `ASSOCF_INIT_IGNOREUNKNOWN` (0x400) the call fails for such an extension instead, which is what redit-local now passes, together with `ASSOCF_NOTRUNCATE` (0x20) so a long path fails rather than coming back cut ([AssocQueryStringW](https://learn.microsoft.com/en-us/windows/win32/api/shlwapi/nf-shlwapi-assocquerystringw), [ASSOCF](https://learn.microsoft.com/en-us/windows/win32/shell/assocf_str)). redit-local still refuses an `OpenWith.exe` answer by name.
- Not tested: what the call gives on a PC where the Microsoft Store Notepad is the `.txt` default. Unverified and not observed here: it may give an error, or the app's program under `C:\Program Files\WindowsApps`, which is not meant to be started directly. redit-local treats either, and any `notepad.exe`, as the notepad rule, which already handles the Store Notepad through its alias check. A manual check on such a PC is still needed.
- Linux: redit-local runs `xdg-mime query default text/plain`, then reads the named `.desktop` file from `$XDG_DATA_HOME/applications` and each `$XDG_DATA_DIRS` folder's `applications`, also as a subfolder when the ID has dashes (`kde4-kate.desktop` is `kde4/kate.desktop`), as the [Desktop Entry Specification](https://specifications.freedesktop.org/desktop-entry-spec/latest/file-naming.html) says. An entry that is `Hidden`, not of `Type=Application`, whose `TryExec` program is missing, or that runs in a terminal is not used. Tested with a stand-in `xdg-mime` in WSL only; a real desktop's answer, and how its editor reads with LINDA, are not tested.
- macOS: `open -t` opens the file in the default text editor and returns at once ([open(1)](https://ss64.com/mac/open.html)). Not tested, as there is no Mac here.
