#!/bin/sh
set -u
S=$(cd "$(dirname "$0")" && pwd)
mkdir -p "$S/wf2/modules"
cp -r "$S/wf/modules/step_a" "$S/wf2/modules/step_a"
cp "$S/wf/dagger.lock" "$S/wf2/dagger.lock"

echo "=== 1. dagger install ./modules/step_a --name step-a in wf2 ==="
(cd "$S/wf2" && dagger install --here ./modules/step_a --name step-a) 2>&1
echo "exit=$?"

echo ""
echo "=== 2. resulting wf2/dagger.toml ==="
cat "$S/wf2/dagger.toml" 2>&1

echo ""
echo "=== 3. dagger module list -W wf2 ==="
(cd "$S/launch-cwd" && dagger module list -W "$S/wf2") 2>&1

echo ""
echo "=== 4. dagger api functions -W wf2 ==="
(cd "$S/launch-cwd" && dagger api functions -W "$S/wf2") 2>&1

echo ""
echo "=== 5. dagger api call -W wf2 (testing stub / step-a) ==="
(cd "$S/launch-cwd" && dagger api call --silent -W "$S/wf2" step-a scope --bundle "$S/launch-cwd/bundle.json") 2>&1
echo "exit_stepa=$?"
(cd "$S/launch-cwd" && dagger api call --silent -W "$S/wf2" stub scope --bundle "$S/launch-cwd/bundle.json") 2>&1
echo "exit_stub=$?"
