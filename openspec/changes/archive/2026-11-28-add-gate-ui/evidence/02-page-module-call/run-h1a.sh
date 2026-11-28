#!/bin/bash
# H1 + H2a: listener on 127.0.0.1:18099 passed as a Service argument. Needs: python3 -I listener.py 127.0.0.1 18099 cb-a.txt tok1 &
cd "$(dirname "$0")"
exec dagger api call --silent -m "$PWD/modules/page" serve --bundle "$PWD/bundle.json" --cb tcp://127.0.0.1:18099 --cb-port 18099 --token tok1 up --ports 18080:8000
