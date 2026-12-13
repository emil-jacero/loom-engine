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
python3 -m unittest discover -s modules/role/tests
python3 -m unittest discover -s modules/snapshot/tests
python3 -m unittest discover -s modules/recall/tests
python3 -m unittest discover -s modules/cve/tests
python3 -m unittest discover -s modules/tender/tests

echo "== Go integration tests"
go test -tags integration ./...

echo "== All tests passed"
