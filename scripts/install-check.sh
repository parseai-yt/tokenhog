#!/bin/sh
# Runs site/install.sh the way a user does, against archives built here, in a
# throwaway home, then uninstalls. Checks the user's own status line is kept,
# quoted paths work and uninstall puts everything back.
#   sh scripts/install-check.sh [SHELL]     SHELL defaults to sh, try dash too
set -eu
cd "$(dirname "$0")/.."
shell=${1:-sh}
sh scripts/build-release.sh 0.0.0-check >/dev/null
root=$(mktemp -d)
trap 'rm -rf "$root"' EXIT
mkdir -p "$root/claude"
printf '{"model": "opus", "statusLine": {"type": "command", "command": "echo mine"}}\n' >"$root/claude/settings.json"
cp "$root/claude/settings.json" "$root/original.json"

export HOME="$root" CLAUDE_CONFIG_DIR="$root/claude" XDG_CONFIG_HOME="$root/config" XDG_CACHE_HOME="$root/cache"
export TOKENHOG_INSTALL_DIR="$root/my bin" TOKENHOG_RELEASE_URL="file://$PWD/dist"

fail() {
	printf 'install-check: %s\n' "$1" >&2
	exit 1
}

"$shell" site/install.sh >/dev/null
grep -q "my bin/tokenhog'" "$root/claude/settings.json" || fail "settings.json does not run the installed program"
grep -q '"model": "opus"' "$root/claude/settings.json" || fail "install lost another setting"
[ "$(ls -A "$TOKENHOG_INSTALL_DIR")" = tokenhog ] || fail "the download folder was left behind: $(ls -A "$TOKENHOG_INSTALL_DIR")"

command=$(sed -n 's/.*"command": "\(.*\)", "padding".*/\1/p' "$root/claude/settings.json")
line=$(printf '{"model": {"display_name": "Opus"}}' | sh -c "$command")
case $line in
mine*) ;;
*) fail "the user's own line is not shown first: $line" ;;
esac

"$TOKENHOG_INSTALL_DIR/tokenhog" uninstall >/dev/null
cmp -s "$root/claude/settings.json" "$root/original.json" || fail "uninstall did not put settings.json back exactly"
echo "install-check: install, run and uninstall all fine under $shell"
