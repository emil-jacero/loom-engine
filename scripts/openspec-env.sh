#!/bin/sh
# A SessionStart hook of Claude Code (.claude/settings.json). It puts the
# repo's pinned OpenSpec first on the PATH of every Bash command of the
# session, so that OpenSpec's generated skills run the pinned `openspec`.
#
# What this script prints goes into the session's context.
set -eu

root="${CLAUDE_PROJECT_DIR:-$(git rev-parse --show-toplevel)}"
bin="$root/tools/openspec/node_modules/.bin"

if [ ! -x "$bin/openspec" ]; then
  echo "The pinned OpenSpec is not installed in this clone. Ask the owner to run: npm ci --prefix tools/openspec"
  exit 0
fi

if [ -n "${CLAUDE_ENV_FILE:-}" ]; then
  echo "export PATH=\"$bin:\$PATH\"" >> "$CLAUDE_ENV_FILE"
else
  echo "CLAUDE_ENV_FILE is not set, so the pinned OpenSpec is not on the PATH. Start each Bash command with: export PATH=\"$bin:\$PATH\""
fi
