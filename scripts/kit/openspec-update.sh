#!/bin/sh
# The repo's one command for `openspec update`. It runs the pinned update,
# then writes the verify block again and checks it. A plain update wipes the
# verify block, so never run `openspec update` on its own in this repo.
#
# Usage: sh scripts/kit/openspec-update.sh
#
# It fails when the openspec first on the PATH is not the repo's pinned copy
# (scripts/check-openspec.sh). It never runs an upgrade or an install.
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
export CI OPENSPEC_NO_UPDATE_CHECK

echo "== openspec update"
openspec update

# On a machine whose OpenSpec workflow list lacks verify, the update deletes
# the verify skill. Then the write below fails and names the cause.
echo "== verify block"
sh scripts/kit/verify-block.sh write
sh scripts/kit/verify-block.sh check
