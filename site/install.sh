#!/bin/sh
# Installs tokenhog, a status line for Claude Code, on macOS or Linux.
#
#   curl -fsSL https://<this site>/install.sh | sh -s -- [SETTINGS-CODE]
#
# Downloads the program for this machine from the GitHub release, checks it
# against the release's checksums, then runs `tokenhog install`, which copies
# it to ~/.local/bin, saves your settings and points Claude Code at it.
#
# Optional:
#   TOKENHOG_VERSION      a version such as 0.1.0. Default: the newest.
#   TOKENHOG_RELEASE_URL  a folder holding the release files, instead of GitHub.
set -eu

main() {
repo=parseai-yt/tokenhog
version=${TOKENHOG_VERSION:-latest}
version=${version#v}

fail() {
	printf 'tokenhog install: %s\n' "$1" >&2
	exit 1
}

case $(uname -s) in
Darwin) os=darwin ;;
Linux) os=linux ;;
*) fail "this script is for macOS and Linux" ;;
esac
case $(uname -m) in
x86_64 | amd64) arch=amd64 ;;
arm64 | aarch64) arch=arm64 ;;
*) fail "no build for this processor: $(uname -m)" ;;
esac
# A Terminal running under Rosetta reports x86_64 on an Apple silicon Mac.
if [ "$os" = darwin ] && [ "$arch" = amd64 ] && [ "$(sysctl -n hw.optional.arm64 2>/dev/null || echo 0)" = 1 ]; then
	arch=arm64
fi

archive=tokenhog_${os}_${arch}.tar.gz
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

fetch() {
	if [ -n "${TOKENHOG_RELEASE_URL:-}" ]; then
		curl -fsSL "${TOKENHOG_RELEASE_URL%/}/$1" -o "$tmp/$1"
	elif [ "$version" = latest ]; then
		curl --proto '=https' --tlsv1.2 -fsSL "https://github.com/$repo/releases/latest/download/$1" -o "$tmp/$1"
	else
		curl --proto '=https' --tlsv1.2 -fsSL "https://github.com/$repo/releases/download/v$version/$1" -o "$tmp/$1"
	fi
}

command -v curl >/dev/null 2>&1 || fail "curl is needed"
printf 'Downloading tokenhog (%s, %s/%s)\n' "$version" "$os" "$arch"
fetch "$archive" || fail "could not download $archive"
fetch checksums.txt || fail "could not download checksums.txt"

want=$(awk -v f="$archive" '$2 == f || $2 == "*" f { print $1 }' "$tmp/checksums.txt")
[ -n "$want" ] || fail "checksums.txt has no line for $archive"
if command -v sha256sum >/dev/null 2>&1; then
	got=$(sha256sum "$tmp/$archive" | awk '{ print $1 }')
else
	got=$(shasum -a 256 "$tmp/$archive" | awk '{ print $1 }')
fi
[ "$got" = "$want" ] || fail "the download does not match its checksum, so it was not installed"

tar -xzf "$tmp/$archive" -C "$tmp" tokenhog
chmod 755 "$tmp/tokenhog"
"$tmp/tokenhog" install "$@"

case ":$PATH:" in
*":$HOME/.local/bin:"*) ;;
*) printf '\n  To run tokenhog commands yourself, add ~/.local/bin to your PATH:\n    export PATH="$HOME/.local/bin:$PATH"\n' ;;
esac
}

main "$@"
