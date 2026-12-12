#!/bin/sh
# Runs wrangler with its login kept inside this project, in .cloudflare/,
# so it never reads or replaces a global Cloudflare login on this machine.
#   sh scripts/cf.sh login      sign in to the Cloudflare account for tokenhog
#   sh scripts/cf.sh whoami     show which account this project is using
set -eu
cd "$(dirname "$0")/.."
export XDG_CONFIG_HOME="$PWD/.cloudflare"
mkdir -p "$XDG_CONFIG_HOME"
exec npx --yes wrangler@4.173.1 "$@"
