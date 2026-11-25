#!/bin/sh
# The repo's one command for `openspec update`. It runs the pinned update
# only on a machine whose OpenSpec profile writes every generated skill that
# this repo commits, and then checks that all twelve are still there. It
# writes into no generated skill.
#
# Usage: sh scripts/kit/openspec-update.sh
#
# It fails when the openspec first on the PATH is not the repo's pinned copy
# (scripts/check-openspec.sh). It never runs an upgrade or an install, and it
# never changes the global OpenSpec config: the owner sets the profile and the
# workflow list once per machine (AGENTS.md, "OpenSpec").
# CI=1 and OPENSPEC_NO_UPDATE_CHECK=1 turn off OpenSpec's check for a newer
# version (OpenSpec 2.1.1 honours both), so the update prints no upgrade
# command. If it ever prints one, do not run it: it moves OpenSpec off the pin.
set -eu

here=$(dirname "$0")
root=$(cd -P "$here/../.." && pwd -P)
cd "$root"

sh scripts/check-openspec.sh

CI=1
OPENSPEC_NO_UPDATE_CHECK=1
OPENSPEC_TELEMETRY=0
export CI OPENSPEC_NO_UPDATE_CHECK OPENSPEC_TELEMETRY

# A machine whose profile is core, or whose workflow list lacks a workflow,
# makes the update delete that generated skill (OpenSpec 2.1.1).
sh scripts/kit/check-profile.sh

echo "== openspec update"
openspec update

missing=0
for d in $(sh scripts/kit/check-profile.sh --skills); do
  if [ ! -f ".agents/skills/$d/SKILL.md" ] || [ ! -L ".claude/skills/$d" ]; then
    echo "openspec-update: the generated skill $d or its link in .claude/skills is missing." >&2
    missing=1
  fi
done
[ "$missing" -eq 0 ] || exit 1
git status --short -- .agents/skills .claude/skills
