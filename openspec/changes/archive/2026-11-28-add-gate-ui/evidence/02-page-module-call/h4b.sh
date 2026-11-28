#!/bin/bash
# H4b: how long the container lives after the group kill
cd "$(dirname "$0")"
setsid ./run-h1b.sh > h4.log 2>&1 &
for i in $(seq 1 300); do curl -s -m1 -o /dev/null http://127.0.0.1:18081/ && break; sleep 0.1; done
P=$(pgrep -f "dagger api call --silent -m .*serve-direct" | head -1)
T0=$(date +%s.%N); kill -KILL -- -$(ps -o pgid= -p $P | tr -d ' ')
for i in $(seq 1 600); do [ "$(ps -eo args | grep -c '[a]pp/server.py')" = 0 ] && break; sleep 0.05; done
echo "container gone after $(echo "$(date +%s.%N)-$T0" | bc) s"
