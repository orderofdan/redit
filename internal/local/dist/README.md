# redit for Linux, built into redit-local

`go run ./internal/dev dist` builds `redit` for Linux into this folder, as `redit-linux-amd64` and `redit-linux-arm64`, and then builds `redit-local`, which embeds them so that `redit-local setup` can install the right one on a server (decision 0009). git ignores the two programs. A `redit-local` built without them works, but its setup says it has no `redit` to install.
