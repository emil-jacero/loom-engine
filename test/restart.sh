#!/bin/sh
# The end-to-end restart test (docs/test-strategy.md): a run waits at its
# gate, the kernel and the Dagger engine stop, both start again, and the run
# is delivered with one unbroken journal. It runs the workflow folder
# workflows/stub, whose steps call no model. It needs go, dagger and docker.
# The engine is one of its own, which it takes away at the end.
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
loom="$work/loom"
export LOOM_HOME="$work/home" LOOM_ENGINE_NAME=loom-restart-test DAGGER_NO_NAG=1
unset LOOM_ENGINE
trap '"$loom" engine remove > /dev/null || true; rm -rf "$work"' EXIT
CGO_ENABLED=0 go build -o "$loom" ./cmd/loom

id=$("$loom" start workflows/stub "Does a run survive a restart?")
"$loom" serve --drain # the kernel runs scope, finds nothing ready and stops
"$loom" status "$id" | grep -q '^status    waiting$' || fail "the run does not wait at the gate"

# The engine stops while the run waits. Nothing holds the run.
running() { docker ps -q --filter "name=^$LOOM_ENGINE_NAME\$"; }
[ -n "$(running)" ] || fail "the engine of Loom is not running"
docker stop "$LOOM_ENGINE_NAME" > /dev/null
[ -z "$(running)" ] || fail "the engine of Loom did not stop"

# A new kernel process and a new engine take the run from the store.
"$loom" answer "$id" approve > /dev/null
"$loom" serve --drain
"$loom" status "$id" | grep -q '^status    delivered$' || fail "the run was not delivered after the restart"

want="loom.run.start scope
loom.step.start scope
loom.step.end scope
loom.gate.answer plan
loom.step.start research
loom.step.end research
loom.step.start write
loom.step.end write
loom.run.end write"
# The number of an entry counts over the whole store, so only the order counts.
# What the engine did is on record too, and it differs with what it has built.
got=$("$loom" status "$id" | sed -n 's/^journal   [0-9]* //p' | awk '{ print $1, $2 }' | grep -v '^loom\.\(engine\|outside_call\)')
[ "$got" = "$want" ] || fail "the journal is not one unbroken history:
$got"

report=$("$loom" status "$id" | sed -n 's/^artifact  report.md (write): //p')
grep -q "Does a run survive a restart?" "$report" || fail "the report is missing at $report"

echo "restart test: PASS ($id delivered after a restart of the kernel and the engine)"
