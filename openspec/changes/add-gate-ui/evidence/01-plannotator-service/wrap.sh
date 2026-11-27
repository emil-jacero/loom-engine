#!/bin/sh
# PROTOTYPE: run the review, then send the result back two ways.
rm -f /cache/result.json /cache/stdout.json
echo "wrap: start $(date +%s.%N)"
plannotator annotate /review/plan.md --gate --json --result-file /tmp/result.json > /tmp/stdout.json
echo "wrap: plannotator exit $? at $(date +%s.%N)"
cp /tmp/stdout.json /cache/stdout.json; cp /tmp/result.json /cache/result.json && echo "wrap: copied to cache volume"
curl -sS -X POST --data-binary @/tmp/result.json http://hostcb:8099/result && echo "wrap: posted to host"
sleep 5
