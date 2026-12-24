#!/bin/sh
# The test command of loom-engine: unit and integration tests.
#
# The integration tests need Docker. They start an engine of Loom of their own
# and leave it for the next time. They give the model a stand-in key, so they
# call no model and cost nothing. The end-to-end scripts in test/ are not part
# of this command.
#
# Usage: sh scripts/test.sh
set -eu

cd "$(git rev-parse --show-toplevel)"

echo "== Go unit tests"
go test ./...

echo "== Python unit tests"
python3 -m unittest discover -s modules/tools/tests
python3 -m unittest discover -s modules/plannotator/tests
for suite in workflows/*/modules/*/tests; do
  [ -d "$suite" ] && python3 -m unittest discover -s "$suite"
done
python3 -m unittest discover -s modules/role/tests
python3 -m unittest discover -s modules/code/tests
python3 -m unittest discover -s modules/code-build/tests
python3 -m unittest discover -s modules/snapshot/tests
# The programs of the lesson test (milestone 8). The folder can be deleted, and this line then does nothing.
if [ -d eval/lessons/tests ]; then python3 -m unittest discover -s eval/lessons/tests; fi

echo "== Go integration tests"
go test -tags integration ./...

echo "== All tests passed"
