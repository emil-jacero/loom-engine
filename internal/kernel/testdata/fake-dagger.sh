#!/bin/sh
# A stand-in for the dagger CLI in tests. It answers
#   dagger api call --silent -m MODULE FUNCTION [--bundle FILE] [--flag value]...
# from files in MODULE: FUNCTION.json is printed as the function's result.
set -eu
module=$5
function=$6
shift 6
echo "$function $*" >> "$module/calls.log"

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
*) cat "$module/$function.json" ;;
esac
