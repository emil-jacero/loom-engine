#!/bin/sh
# The check command of loom-engine. The idea-to-code:commit skill runs it
# before every commit that is not a tests commit.
#
# Usage: sh scripts/check.sh
#
# It runs five parts in order and stops at the first one that fails:
#   1. the OpenSpec pin (scripts/check-openspec.sh);
#   2. the OpenSpec config check (scripts/kit/check-config.mjs);
#   3. the generated-skills check (scripts/kit/check-generated.sh);
#   4. go vet ./...;
#   5. loom check over every workflow folder under workflows/.
#
# It runs no test. The test command is sh scripts/test.sh, and the code
# commit runs it as well.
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

check_workflows() {
  found=0
  for dir in workflows/*; do
    [ -d "$dir" ] || continue
    found=1
    go run ./cmd/loom check "$dir"
  done
  if [ "$found" -eq 0 ]; then
    echo "check.sh: no workflow folder found under workflows/" >&2
    return 1
  fi
}

part "OpenSpec pin" sh scripts/check-openspec.sh
part "OpenSpec config" node scripts/kit/check-config.mjs
part "generated skills" sh scripts/kit/check-generated.sh
part "go vet" go vet ./...
part "workflow manifests" check_workflows

echo "== check: all parts passed"
