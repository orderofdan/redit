# `redit` for the servers, built into redit-local

`go run ./internal/dev dist` builds `redit` for Linux, macOS and FreeBSD servers into this folder, each on x86_64 and arm64, as `redit-linux-amd64`, `redit-darwin-arm64`, `redit-freebsd-amd64` and so on, and then builds `redit-local`, which embeds them so that `redit-local setup` can install the right one on a server, chosen by the server's `uname -s` and `uname -m` (decision 0009, RD-52). git ignores the programs. A `redit-local` built without them works, but its setup says it has no `redit` to install.
