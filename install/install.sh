#!/bin/sh
# Installs redit-local from the latest release on GitHub into ~/.local/bin,
# after checking it against the release's SHA256SUMS (decision 0018). Each
# release publishes this script; run it with:
#
#   curl -fsSL https://github.com/orderofdan/redit/releases/latest/download/install.sh | sh
#
# Everything is in main, called on the last line, so a download cut short
# runs nothing.

set -u

url=https://github.com/orderofdan/redit/releases/latest/download

problem() {
	echo "Problem: $*" >&2
	exit 1
}

# sha256 prints the checksum of the file named, with the tool main found.
sha256() {
	$hasher "$1" | cut -d ' ' -f 1
}

# pathAdvice says how to put ~/.local/bin on PATH, in the startup file the
# user's login shell reads: zsh's ~/.zprofile, or the first of bash's three
# that exists. A terminal on Linux does not start a login shell, so there the
# change counts from the next login, and on macOS from the next window.
pathAdvice() {
	after='open a new Terminal window'
	[ "$os" = linux ] && after='log out and in again'
	case ${SHELL:-} in
	*/zsh) profile=.zprofile ;;
	*)
		profile=
		for f in .bash_profile .bash_login .profile; do
			if [ -f "$HOME/$f" ]; then
				profile=$f
				break
			fi
		done
		if [ -z "$profile" ]; then
			profile=.profile
			[ "$os" = darwin ] && profile=.bash_profile
		fi
		;;
	esac
	if grep -Eqs '^[[:space:]]*(export[[:space:]]+)?PATH=[^#]*\.local/bin([:"[:space:]]|$)' "$HOME/$profile"; then
		echo "Next: ~/$profile mentions ~/.local/bin in PATH. Please $after and check with command -v redit-local."
		return
	fi
	echo "Next: ~/.local/bin is not on your PATH. Run this line, then $after:"
	echo "echo 'export PATH=\"\$HOME/.local/bin:\$PATH\"' >> ~/$profile"
}

main() {
	case $(uname -s) in
	Darwin) os=darwin ;;
	Linux) os=linux ;;
	*) problem "there is no redit-local for $(uname -s). Releases are for Windows, macOS and Linux." ;;
	esac
	case $(uname -m) in
	x86_64 | amd64) arch=amd64 ;;
	arm64 | aarch64) arch=arm64 ;;
	*) problem "there is no redit-local for this processor, $(uname -m). Releases are for x86_64 and arm64." ;;
	esac
	# A terminal under Rosetta says x86_64 on Apple Silicon.
	if [ "$os" = darwin ] && [ "$(sysctl -n hw.optional.arm64 2>/dev/null)" = 1 ]; then
		arch=arm64
	fi
	if command -v sha256sum >/dev/null 2>&1; then
		hasher=sha256sum
	elif command -v shasum >/dev/null 2>&1; then
		hasher='shasum -a 256'
	else
		problem "checking the download needs sha256sum or shasum, and this computer has neither. Install one, then run this again."
	fi
	name=redit-local-$os-$arch
	dir=$HOME/.local/bin
	[ ! -d "$dir/redit-local" ] ||
		problem "$dir/redit-local is a folder. Move it aside, then run this again."

	tmp=$(mktemp -d) || problem "making a temporary folder failed. Check that TMPDIR, or /tmp, is a folder you can write to, then run this again."
	trap 'rm -rf "$tmp" "$dir/.redit-local.new"' EXIT
	trap 'exit 1' HUP INT TERM
	for file in "$name" SHA256SUMS; do
		curl -fsSL --proto '=https' --tlsv1.2 -o "$tmp/$file" "$url/$file" ||
			problem "downloading $file failed. Check the connection and run this again."
	done
	want=$(awk -v name="$name" '$2 == name { print $1 }' "$tmp/SHA256SUMS")
	if [ -z "$want" ] || [ "$(sha256 "$tmp/$name")" != "$want" ]; then
		problem "$name does not match SHA256SUMS, so nothing was installed. Run this again."
	fi

	# A new name, then a rename, so a running redit-local keeps its program.
	mkdir -p "$dir" &&
		cp "$tmp/$name" "$dir/.redit-local.new" &&
		chmod 755 "$dir/.redit-local.new" &&
		mv -f "$dir/.redit-local.new" "$dir/redit-local" &&
		[ -f "$dir/redit-local" ] && [ -x "$dir/redit-local" ] ||
		problem "installing $dir/redit-local failed. Check that you can write to $dir, then run this again."
	echo "Installed: $dir/redit-local."
	case :$PATH: in
	*:"$dir":*) ;;
	*) pathAdvice ;;
	esac
}

main
