# redit

Edit files on your Linux servers in the text editor on your own computer.

Inside an SSH session, `redit /etc/nginx/nginx.conf` opens the file in your editor at home, for example Notepad++ on Windows. When you are done, press Enter in the SSH terminal and redit writes your changes back; press C to cancel and the file is left untouched. Set redit as the server's `EDITOR` and git, `crontab -e`, `systemctl edit` and `sudoedit` open their files on your computer too. redit never uses sudo itself: root-owned files are edited with `sudoedit`.

redit is made for screen reader users, who find terminal editors such as nano hard to use. Everything it says is short, starts with a status word, and is worded the same way each time.

Status: the first milestone, the first edit, is being built. `redit` on a server and `redit-local run` on your computer exist, each tested against a stand-in for the other, but cannot be used yet: `redit-local setup`, which makes the key and prepares a server's SSH settings, comes next, and the first test of both together through SSH follows it. The design is `docs/DESIGN.md`; the reasons are in `docs/decisions/` and the facts in `docs/research/`.

## Working on redit

You need Go 1.27 or later (the module fetches go1.27.5 by itself), Git, and Node.js for the task tracker. Run `go run ./internal/dev setup` once after cloning: it enables the git hooks in `.githooks` and builds the pinned tools. Work is tracked with Backlog.md, which `scripts/backlog` installs inside this repo on first use: `scripts/backlog task list --plain`. To build `redit-local` with the Linux `redit` it installs on servers inside it, run `go run ./internal/dev dist`, or `go run ./internal/dev dist darwin/arm64` for another system; the result is in `dist/`.

## License

GPL-3.0-only: redit is free software under the GNU General Public License, version 3 only. See `LICENSE`.
