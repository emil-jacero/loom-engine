#!/bin/sh
# The check command of loom-engine. Run it before every commit.
#
# Usage: sh scripts/check.sh
#
# It runs four parts in order and stops at the first one that fails:
#   1. the OpenSpec pin (scripts/check-openspec.sh);
#   2. the OpenSpec config check (scripts/kit/check-config.mjs);
#   3. the verify block check (scripts/kit/verify-block.sh check);
#   4. go vet ./..., skipped in a checkout with no go.mod (no Go code).
#
# It does not run the tests. A slice's tests commit holds tests that fail on
# purpose, and this command must pass before that commit too. The test
# command is sh scripts/test.sh, and the code commit runs it as well.
set -eu

here=$(dirname "$0")
root=$(cd -P "$here/.." && pwd -P)
cd "$root"

part() {
  name=$1
  shift
  echo "== check: $name"
  if ! "$@"; then
    echo "check.sh: FAILED at part '$name'. Fix it and run sh scripts/check.sh again." >&2
    exit 1
  fi
}

part "OpenSpec pin" sh scripts/check-openspec.sh
part "OpenSpec config" node scripts/kit/check-config.mjs
part "verify block" sh scripts/kit/verify-block.sh check
if [ -f go.mod ]; then
  part "go vet" go vet ./...
else
  echo "== check: go vet skipped: no go.mod in this checkout"
fi

echo "== check: all parts passed"
