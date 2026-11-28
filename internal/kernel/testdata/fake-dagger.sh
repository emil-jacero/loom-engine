#!/bin/sh
# A stand-in for the dagger CLI in tests. It answers
#   dagger api call --silent -m MODULE FUNCTION [--bundle FILE] [--flag value]...
# from files in MODULE: FUNCTION.json is printed as the function's result.
# FUNCTION.N.json, when it exists, is printed in its place for the Nth call
# of FUNCTION, counted from 1, so a step can return another envelope when it
# runs again.
set -eu
module=$5
function=$6
shift 6
echo "$function $*" >> "$module/calls.log"
# What the runner gave this call: its model settings and its directory.
env | grep -E '^(ANTHROPIC|OPENAI|OPENROUTER|GEMINI|LOCAL)_' | sort > "$module/env-$function.txt" || true
pwd > "$module/cwd-$function.txt"

bundle=""
while [ $# -gt 0 ]; do
	case "$1" in
	--bundle)
		bundle=$2
		shift 2
		;;
	*) shift ;;
	esac
done
if [ -n "$bundle" ]; then
	cp "$bundle" "$module/bundle-$function.json"
fi

case "$function" in
fail)
	echo "boom" >&2
	exit 3
	;;
hang)
	sleep 300 &
	echo $! > "$module/child.pid"
	wait
	;;
*)
	n=$(grep -c "^$function " "$module/calls.log" || true)
	if [ -f "$module/$function.$n.json" ]; then
		cat "$module/$function.$n.json"
	else
		cat "$module/$function.json"
	fi
	;;
esac
