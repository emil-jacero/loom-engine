#!/bin/sh
# A stand-in for the dagger CLI in tests. It answers
#   dagger api call --silent -m MODULE FUNCTION [--bundle FILE] [--flag value]...
# from files in MODULE: FUNCTION.json is printed as the function's result.
# FUNCTION.N.json, when it exists, is printed in its place for the Nth call
# of FUNCTION, counted from 1, so a step can return another envelope when it
# runs again.
#
# The function fail, or a file FUNCTION.fail, makes the call fail with "boom"
# on stderr. The function hang, or a file FUNCTION.hang, makes it hang.
#
# It keeps what the last call of FUNCTION was handed, in MODULE:
#   bundle-FUNCTION.json     the file after --bundle;
#   folder-FUNCTION/ARGUMENT a copy of each folder that the call was handed.
#                            A folder is the value of a flag --ARGUMENT that
#                            is a directory. A call that is handed no folder
#                            leaves no folder-FUNCTION, also when an earlier
#                            call of FUNCTION was handed one.
set -eu
module=$5
function=$6
shift 6
echo "$function $*" >> "$module/calls.log"
# What the runner gave this call: its model settings and its directory.
env | grep -E '^(ANTHROPIC|OPENAI|OPENROUTER|GEMINI|LOCAL)_' | sort > "$module/env-$function.txt" || true
pwd > "$module/cwd-$function.txt"

bundle=""
rm -rf "$module/folder-$function"
while [ $# -gt 0 ]; do
	case "$1" in
	--bundle)
		bundle=$2
		shift 2
		;;
	--*)
		if [ $# -ge 2 ] && [ -d "$2" ]; then
			# -P keeps a link as a link, so the copy shows what the folder
			# holds and not what a link in it points at. The copy is made
			# writable, so that the next call and the test can remove it.
			kept="$module/folder-$function/${1#--}"
			mkdir -p "$kept"
			cp -RP "$2/." "$kept/"
			chmod -R u+w "$kept"
			shift 2
		else
			shift
		fi
		;;
	*) shift ;;
	esac
done
if [ -n "$bundle" ]; then
	cp "$bundle" "$module/bundle-$function.json"
fi

# A file FUNCTION.model.bg.json in MODULE is a model call that the stand-in
# sends in the background and never waits for, as a Dagger engine that ends
# while a call of the launch still passes through the proxy. The stand-in
# goes on once a file FUNCTION.model.bg.arrived exists in MODULE (the test's
# model API writes it when the call reaches it), or after ten seconds. It
# writes its own process id to pid-FUNCTION.txt first.
if [ -f "$module/$function.model.bg.json" ]; then
	echo $$ > "$module/pid-$function.txt"
	curl -sS -o /dev/null -X POST \
		-H "content-type: application/json" \
		-H "anthropic-version: 2023-06-01" \
		-H "x-api-key: ${ANTHROPIC_API_KEY:-}" \
		--data-binary "@$module/$function.model.bg.json" \
		"$ANTHROPIC_BASE_URL/v1/messages" </dev/null >/dev/null 2>&1 &
	waited=0
	while [ ! -f "$module/$function.model.bg.arrived" ] && [ "$waited" -lt 500 ]; do
		sleep 0.02
		waited=$((waited + 1))
	done
fi

# A file FUNCTION.model.json in MODULE is one model call: the stand-in sends
# it to the model API at ANTHROPIC_BASE_URL, as Dagger would, with the key of
# ANTHROPIC_API_KEY, before it answers. It keeps the reply in
# reply-FUNCTION.json.
if [ -f "$module/$function.model.json" ]; then
	curl -sS -o "$module/reply-$function.json" -X POST \
		-H "content-type: application/json" \
		-H "anthropic-version: 2023-06-01" \
		-H "x-api-key: ${ANTHROPIC_API_KEY:-}" \
		--data-binary "@$module/$function.model.json" \
		"$ANTHROPIC_BASE_URL/v1/messages"
fi

# A file FUNCTION.fail or FUNCTION.hang in MODULE makes the call fail or
# hang as the function fail or hang does. A manifest step always calls run,
# so a test of a manifest step asks for a failure this way.
mode=$function
if [ -f "$module/$function.fail" ]; then
	mode=fail
elif [ -f "$module/$function.hang" ]; then
	mode=hang
fi

case "$mode" in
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
