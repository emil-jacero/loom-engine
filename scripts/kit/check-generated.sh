#!/bin/sh
# Fails when `openspec update` would change a generated skill: a hand edit, a
# missing skill, or a machine whose OpenSpec profile would write other skills.
# It writes nothing. Part of the check command.
#
# Usage: sh scripts/kit/check-generated.sh
set -eu

here=$(dirname "$0")
root=$(cd -P "$here/../.." && pwd -P)
cd "$root"

CI=1
OPENSPEC_NO_UPDATE_CHECK=1
OPENSPEC_TELEMETRY=0
export CI OPENSPEC_NO_UPDATE_CHECK OPENSPEC_TELEMETRY

sh scripts/kit/check-profile.sh

plan=$(openspec update --dry-run --json)
if printf '%s' "$plan" | node -e '
  const p = JSON.parse(require("fs").readFileSync(0, "utf8"));
  const n = (p.changes || []).length + (p.failures || []).length;
  process.exit(n ? 1 : 0);
'; then
  echo "check-generated: the generated skills match OpenSpec's text."
else
  printf '%s\n' "$plan" >&2
  echo "check-generated: an openspec update would change the files above. Never edit a generated skill by hand. Run: sh scripts/kit/openspec-update.sh" >&2
  exit 1
fi
