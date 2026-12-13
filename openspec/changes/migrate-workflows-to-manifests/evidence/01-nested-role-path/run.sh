#!/bin/sh
# Settles one fact: can a Python step module under
# workflows/<name>/modules/<step>/ depend on loom-role by the path
# ../../../../modules/role, so that dagger generate mounts it and the
# module loads loom_role at run time?
#
# Usage: sh run.sh <repo root> <empty work folder outside the repo>
# The work folder is a copy of the layout: a dagger.toml with the repo's
# Python SDK pin, a copy of modules/role, and one step module at
# workflows/w/modules/s. It calls no model.
set -eu
REPO=$1
WS=$2

rm -rf "$WS"
mkdir -p "$WS/modules" "$WS/workflows/w/modules/s/src/probe_s"
cp -R "$REPO/modules/role" "$WS/modules/role"
rm -rf "$WS/modules/role/tests"

# The first five lines of the repo's dagger.toml pin the Python SDK.
sed -n '1,5p' "$REPO/dagger.toml" > "$WS/dagger.toml"
cat >> "$WS/dagger.toml" <<'EOF'

[sdks.python.scopes."workflows/w/modules/s"]
is-module = true
name = "probe-s"
EOF

S="$WS/workflows/w/modules/s"
cat > "$S/dagger-module.toml" <<'EOF'
name = "probe-s"

[entrypoint]
kind = "dang"
source = "./sdk/entrypoint"
EOF
cat > "$S/pyproject.toml" <<'EOF'
[project]
name = "probe-s"
version = "0.1.0"
requires-python = ">=3.14"
dependencies = ["dagger-io", "dagger-clients-core", "loom-role"]

[build-system]
requires = ["uv_build>=0.8.4,<0.14.0"]
build-backend = "uv_build"

[tool.uv.workspace]
members = ["sdk", "clients/core"]

[tool.uv.sources]
dagger-io = { workspace = true }
dagger-clients-core = { workspace = true }
loom-role = { path = "../../../../modules/role" }
EOF
cat > "$S/src/probe_s/__init__.py" <<'EOF'
"""A step module that only proves that loom_role loads."""

import loom_role
from dagger import function, object_type


@object_type
class ProbeS:
    @function
    def role(self) -> str:
        return loom_role.__name__
EOF

cd "$WS"
git init -q
git add -A
echo "== dagger generate -y"
dagger generate -y
echo "== the mount of loom-role in the entrypoint"
grep -n 'role' workflows/w/modules/s/sdk/entrypoint/main.dang || echo "NO MOUNT LINE"
echo "== dagger api call --silent -m ./workflows/w/modules/s role"
dagger api call --silent -m ./workflows/w/modules/s role
