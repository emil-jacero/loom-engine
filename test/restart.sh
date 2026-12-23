#!/bin/sh
# The end-to-end restart test (docs/test-strategy.md): a run waits at its
# gate, the kernel and the Dagger engine stop, both start again, and the run
# is delivered with one unbroken journal. It runs the workflow folder
# workflows/stub, whose steps call no model. It needs go, dagger and docker.
# It stops every container whose name holds dagger-engine. To stop only an
# engine of your own, name its container in LOOM_TEST_ENGINE, and give the same
# one to dagger with DAGGER_ENGINE=container://<name>.
set -eu
cd "$(dirname "$0")/.."

fail() {
	echo "restart test: FAIL: $*" >&2
	exit 1
}

# The test runs on the workflow folder only: the legacy module is gone.
[ -f workflows/stub/workflow.json ] || fail "no workflow folder workflows/stub"
[ ! -e modules/stub ] || fail "modules/stub still exists; the test runs on workflows/stub only"

work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
go build -o "$work/loom" ./cmd/loom
loom="$work/loom"
export LOOM_HOME="$work/home" DAGGER_NO_NAG=1

id=$("$loom" start workflows/stub "Does a run survive a restart?")
"$loom" serve --drain # the kernel runs scope, finds nothing ready and stops
"$loom" status "$id" | grep -q '^status    waiting$' || fail "the run does not wait at the gate"

# The engine stops while the run waits. Nothing holds the run.
name=${LOOM_TEST_ENGINE:-dagger-engine}
engine=$(docker ps -q --filter "name=$name")
[ -n "$engine" ] || fail "no Dagger engine is running"
docker stop $engine > /dev/null
[ -z "$(docker ps -q --filter "name=$name")" ] || fail "the Dagger engine did not stop"
# The dagger command starts its own engine again, but not one that was named.
[ -z "${LOOM_TEST_ENGINE:-}" ] || docker start $engine > /dev/null

# A new kernel process and a new engine take the run from the store.
"$loom" answer "$id" approve > /dev/null
"$loom" serve --drain
"$loom" status "$id" | grep -q '^status    delivered$' || fail "the run was not delivered after the restart"

# The number of an entry counts over the whole store, so only the order counts.
want="loom.run.start scope
loom.step.start scope
loom.step.end scope
loom.gate.answer plan
loom.step.start research
loom.step.end research
loom.step.start write
loom.step.end write
loom.run.end write"
got=$("$loom" status "$id" | sed -n 's/^journal   [0-9]* //p')
[ "$got" = "$want" ] || fail "the journal is not one unbroken history:
$got"

report=$("$loom" status "$id" | sed -n 's/^artifact  report.md (write): //p')
grep -q "Does a run survive a restart?" "$report" || fail "the report is missing at $report"

echo "restart test: PASS ($id delivered after a restart of the kernel and the engine)"
