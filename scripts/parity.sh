#!/bin/sh
# Checks the website draws exactly what the program draws, for many settings.
set -eu
cd "$(dirname "$0")/.."
go build -o build/tokenhog .
fail=0
for cfg in '{}' '{"style":"plain","shimmer":false}' '{"theme":"aurora","bar":"dots"}' '{"theme":"neon","shimmer":true,"bar_cells":12}' \
  '{"theme":"mono","style":"plain","parts":["model","branch","context","limit","week","cost","cache","task","tokens","hog","health"]}' \
  '{"theme":"radiant","bar":"shade","parts":["health","hog","tokens","model"]}' '{"theme":"nord","warn_at":30,"alert_at":45}' '{"theme":"catppuccin","style":"rounded"}' '{"theme":"daylight","style":"rounded","shimmer":false}'; do
  go_out=$(./build/tokenhog demo-ansi "$cfg")
  js_out=$(node scripts/parity.mjs "$cfg")
  if [ "$go_out" = "$js_out" ]; then echo "same   $cfg"; else echo "DIFFER $cfg"; fail=1; fi
done
exit $fail
