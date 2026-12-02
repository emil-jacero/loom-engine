#!/bin/bash
# PROTOTYPE, throwaway. Run from this folder, after `git init` and `dagger generate -y`.
cd "$(dirname "$0")"; E="env -u ANTHROPIC_API_KEY -u ANTHROPIC_AUTH_TOKEN -u ANTHROPIC_BASE_URL"
for m in one two; do $E dagger api call --silent -m "$PWD/modules/$m" hello; echo; done
