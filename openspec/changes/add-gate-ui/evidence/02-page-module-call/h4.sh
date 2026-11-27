#!/bin/bash
# H4: start page via setsid (own process group), kill the group, time until port stops answering.
cd "$(dirname "$0")"
setsid ./run-h1b.sh > h4.log 2>&1 &
for i in $(seq 1 300); do curl -s -m1 -o /dev/null http://127.0.0.1:18081/ && break; sleep 0.1; done
P=$(pgrep -f "dagger api call --silent -m .*serve-direct" | head -1)
G=$(ps -o pgid= -p $P | tr -d ' ')
echo "pid=$P pgid=$G status_before=$(curl -s -m2 -o /dev/null -w %{http_code} http://127.0.0.1:18081/)"
echo "server procs before: $(ps -eo args | grep -c '[a]pp/server.py')"
T0=$(date +%s.%N); kill -KILL -- -$G
for i in $(seq 1 500); do curl -s -m1 -o /dev/null http://127.0.0.1:18081/ || break; sleep 0.02; done
echo "port down after $(echo "$(date +%s.%N)-$T0" | bc) s"
for s in 1 3 8; do sleep $s; echo "t+$s server procs: $(ps -eo args | grep -c '[a]pp/server.py') dagger procs: $(pgrep -fc 'dagger api call')"; done
