#!/bin/sh
# The test command of loom-engine: unit and integration tests.
#
# The integration tests need a running Dagger engine. They give the model a
# stand-in key, so they call no model and cost nothing. The end-to-end scripts
# in test/ are not part of this command.
#
# Usage: sh scripts/test.sh
set -eu

cd "$(git rev-parse --show-toplevel)"

echo "== Go unit tests"
go test ./...

echo "== Python unit tests"
python3 -m unittest discover -s modules/research/tests
python3 -m unittest discover -s modules/tools/tests
python3 -m unittest discover -s modules/plannotator/tests
for suite in workflows/*/modules/*/tests; do
  [ -d "$suite" ] && python3 -m unittest discover -s "$suite"
done
python3 -m unittest discover -s modules/role/tests
python3 -m unittest discover -s modules/snapshot/tests
python3 -m unittest discover -s modules/recall/tests
python3 -m unittest discover -s modules/cve/tests
python3 -m unittest discover -s modules/tender/tests
# Only the test files at the top of eval/, named one by one. A discover run on
# eval/ would walk into its record folders, which hold no unit tests.
eval_tests=$(cd eval && for f in test_*.py; do [ -f "$f" ] && printf '%s ' "${f%.py}"; done; true)
if [ -n "$eval_tests" ]; then
  # shellcheck disable=SC2086 # one word per module name
  (cd eval && python3 -m unittest $eval_tests)
fi

echo "== Go integration tests"
go test -tags integration ./...

echo "== All tests passed"
