#!/bin/sh
# The end-to-end stop test (ADR 0001, docs/test-strategy.md): a step does not
# outlive the kernel. A run sleeps in its first step, `loom serve` is stopped,
# and the test asserts that the `dagger api call` subprocess, its helper
# processes and the step's function in the Dagger engine have all ended. It
# runs once with SIGTERM and once with SIGKILL, which the kernel cannot catch.
# It runs the workflow folder workflows/stub, whose steps call no model. It
# needs go, dagger and docker, and an engine that no other session is using. It
# may be a container of your own, named in LOOM_TEST_ENGINE and, for dagger, in
# DAGGER_ENGINE=container://<name>.
set -eu
cd "$(dirname "$0")/.."

fail() {
	echo "stop test: FAIL: $*" >&2
	exit 1
}

# The test runs on the workflow folder only: the legacy module is gone.
[ -f workflows/stub/workflow.json ] || fail "no workflow folder workflows/stub"
[ ! -e modules/stub ] || fail "modules/stub still exists; the test runs on workflows/stub only"

serve=
work=$(mktemp -d)
trap '[ -z "$serve" ] || kill -KILL "$serve" 2>/dev/null || true; rm -rf "$work"' EXIT
go build -o "$work/loom" ./cmd/loom
loom="$work/loom"
export DAGGER_NO_NAG=1

# steps prints how many module functions are running in the Dagger engine.
steps() {
	n=0
	for engine in $(docker ps -q --filter "name=${LOOM_TEST_ENGINE:-dagger-engine}"); do
		n=$((n + $(docker top "$engine" -o pid,args | grep -c 'dagger.mod call' || true)))
	done
	echo "$n"
}

alive() {
	for p in "$@"; do
		if kill -0 "$p" 2> /dev/null; then return 0; fi
	done
	return 1
}

# stopped_by SIGNAL WANT_STATUS: the kernel gets SIGNAL during a launch, nothing
# of the launch is left, and the run has WANT_STATUS.
stopped_by() {
	sig=$1 want=$2
	export LOOM_HOME="$work/home-$sig"
	before=$(steps)
	id=$("$loom" start workflows/stub "sleep 300")
	"$loom" serve &
	serve=$!

	i=0
	until [ "$(steps)" -gt "$before" ]; do
		i=$((i + 1))
		[ "$i" -le 60 ] || fail "$sig: the step did not start in the engine"
		sleep 1
	done
	cli=$(pgrep -P "$serve") || fail "$sig: loom serve has no dagger subprocess"
	helpers=$(pgrep -P "$cli" || true)

	kill -"$sig" "$serve"
	code=0
	{ wait "$serve" || code=$?; } 2> /dev/null
	serve=
	i=0
	while alive $cli $helpers || [ "$(steps)" -gt "$before" ]; do
		i=$((i + 1))
		[ "$i" -le 15 ] || fail "$sig: 15 s after the kernel stopped, a part of the launch is still running:
$(ps -o pid,args -p "$(echo $cli $helpers | tr ' ' ,)" || true)
steps in the engine: $(steps), before the run: $before"
		sleep 1
	done

	got=$("$loom" status "$id" | sed -n 's/^status    //p')
	[ "$got" = "$want" ] || fail "$sig: the run is $got, want $want"
	echo "stop test: $sig: the launch ended ${i} s after the kernel (exit $code), the run is $got"
}

# A kernel that is asked to stop ends the launch itself and records it as failed.
stopped_by TERM ready
"$loom" status "$id" | grep -q '^journal   [0-9]* loom.retry scope$' || fail "TERM: the failed launch is not in the journal"

# A kernel that is killed records nothing. The run stays running, and the next
# kernel makes it ready again (the unit test covers that).
stopped_by KILL running

echo "stop test: PASS"
