#!/bin/bash
# Run from this folder. Needs the records/ folder (make-records.py) and `dagger generate -y` done once (twice).
cd "$(dirname "$0")"; E="env -u ANTHROPIC_API_KEY -u ANTHROPIC_AUTH_TOKEN -u ANTHROPIC_BASE_URL"; M=$PWD/modules/distill
$E dagger api call --silent -m $M h1 --records $PWD/records --name run-03.log
$E dagger api call --silent -m $M h3 --records $PWD/records --name run-05.log --word NEEDLE_5
ANTHROPIC_API_KEY=a-key-for-the-stand-in ANTHROPIC_BASE_URL=http://127.0.0.1:9 env -u ANTHROPIC_AUTH_TOKEN dagger api call --silent -m $M h5 --records $PWD/records | head -c 400
