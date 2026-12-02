#!/bin/sh
set -u
S=$(cd "$(dirname "$0")" && pwd)
echo "=== 1. dagger api call --help (flags) ==="
dagger api call --help 2>&1 | head -n 45

echo ""
echo "=== 2. Direct absolute path -m from outside workspace (like loom today) ==="
(cd "$S/launch-cwd" && dagger api call --silent -m "$S/wf/modules/step_a" scope --bundle "$S/launch-cwd/bundle.json") 2>&1
echo "exit=$?"

echo ""
echo "=== 3. Workspace -W + module alias via -m step-a ==="
(cd "$S/launch-cwd" && dagger api call --silent -W "$S/wf" -m step-a scope --bundle "$S/launch-cwd/bundle.json") 2>&1
echo "exit=$?"

echo ""
echo "=== 4. Workspace -W + direct top-level module name (no -m) ==="
(cd "$S/launch-cwd" && dagger api call --silent -W "$S/wf" step-a scope --bundle "$S/launch-cwd/bundle.json") 2>&1
echo "exit=$?"

echo ""
echo "=== 5. Workspace -W + relative -m ./modules/step_a ==="
(cd "$S/launch-cwd" && dagger api call --silent -W "$S/wf" -m ./modules/step_a scope --bundle "$S/launch-cwd/bundle.json") 2>&1
echo "exit=$?"

echo ""
echo "=== 6. OCI module reference check (-m oci://... and -m docker.io/...) ==="
(cd "$S/launch-cwd" && dagger api call --silent -m oci://ghcr.io/example/step:v1 scope --bundle "$S/launch-cwd/bundle.json") 2>&1 | head -n 10
echo "exit_oci=$?"
(cd "$S/launch-cwd" && dagger api call --silent -m docker.io/library/alpine:3.20 scope --bundle "$S/launch-cwd/bundle.json") 2>&1 | head -n 10
echo "exit_docker=$?"
