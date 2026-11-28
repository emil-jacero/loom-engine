#!/bin/bash
# usage: run-h1b.sh  (H2b variant, warm)
exec dagger api call --silent -m /var/home/emil/.cache/claude-tmp/claude-1000/-var-home-emil-dev-ai-platform/f8cac5be-67b3-4c3e-ae1f-eed23197cdb2/scratchpad/proto-page-service/modules/page serve-direct --bundle /var/home/emil/.cache/claude-tmp/claude-1000/-var-home-emil-dev-ai-platform/f8cac5be-67b3-4c3e-ae1f-eed23197cdb2/scratchpad/proto-page-service/bundle.json --cb-url http://172.17.0.1:18098/result --token tok2 up --ports 18081:8000
