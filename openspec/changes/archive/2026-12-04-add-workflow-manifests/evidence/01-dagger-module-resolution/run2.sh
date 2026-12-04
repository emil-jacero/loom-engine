#!/bin/sh
set -u
S=$(cd "$(dirname "$0")" && pwd)

echo "=== A. dagger module list -W wf ==="
(cd "$S/launch-cwd" && dagger module list -W "$S/wf") 2>&1
echo "exit=$?"

echo ""
echo "=== B. dagger api functions -W wf ==="
(cd "$S/launch-cwd" && dagger api functions -W "$S/wf") 2>&1
echo "exit=$?"

echo ""
echo "=== C. dagger api call -W wf stub scope ==="
(cd "$S/launch-cwd" && dagger api call --silent -W "$S/wf" stub scope --bundle "$S/launch-cwd/bundle.json") 2>&1
echo "exit=$?"

echo ""
echo "=== D. dagger api call -W wf step-a (or step_a) ==="
(cd "$S/launch-cwd" && dagger api call --silent -W "$S/wf" scope --bundle "$S/launch-cwd/bundle.json") 2>&1
echo "exit=$?"

echo ""
echo "=== E. Standalone module outside any workspace (no dagger.toml parent) ==="
mkdir -p "$S/standalone"
cp -r "$S/wf/modules/step_a" "$S/standalone/step_a"
(cd "$S/launch-cwd" && dagger api call --silent -m "$S/standalone/step_a" scope --bundle "$S/launch-cwd/bundle.json") 2>&1 | head -n 15
echo "exit=$?"
