#!/bin/sh
# Fails when the `openspec` on the PATH is not the repo's pinned copy.
# Part of the check command.
#
# Usage: sh scripts/check-openspec.sh
set -eu

cd "$(git rev-parse --show-toplevel)"

pin=$(sed -n 's/.*"@fission-ai\/openspec": *"\([^"]*\)".*/\1/p' tools/openspec/package.json)
want="$(pwd)/tools/openspec/node_modules/.bin/openspec"

if [ ! -x "$want" ]; then
  echo "OpenSpec $pin is not installed. Run: npm ci --prefix tools/openspec" >&2
  exit 1
fi

# Compare physical folders, not PATH strings: a PATH entry may reach the
# pinned copy through a linked folder (on some machines /home links to
# /var/home). Only the folder is resolved, not the openspec link inside .bin.
want_dir=$(cd -P tools/openspec/node_modules/.bin && pwd -P)
have_path=$(command -v openspec || true)
have_dir=""
if [ -n "$have_path" ]; then
  have_dir=$(cd -P "$(dirname "$have_path")" 2>/dev/null && pwd -P) || have_dir=""
fi
if [ -z "$have_path" ] || [ "$have_dir" != "$want_dir" ]; then
  echo "The openspec on the PATH is '$have_path', not the repo's copy '$want'." >&2
  echo "In a shell, run 'direnv allow' once. In Claude Code, the SessionStart hook sets the PATH." >&2
  exit 1
fi

have=$(openspec --version)
if [ "$have" != "$pin" ]; then
  echo "OpenSpec is $have, and the pin is $pin. Run: npm ci --prefix tools/openspec" >&2
  exit 1
fi

echo "OpenSpec $have, pinned."
