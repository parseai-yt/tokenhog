#!/bin/sh
# Copies the shared catalog into the website. Run after editing catalog/catalog.json.
set -eu
cd "$(dirname "$0")/.."
{ printf 'window.CATALOG = '; cat catalog/catalog.json; printf ';\n'; } > site/catalog.js
echo "site/catalog.js updated"
