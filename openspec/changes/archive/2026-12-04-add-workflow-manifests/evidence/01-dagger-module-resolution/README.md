# Dagger v1.0.0-beta.28 module resolution check

## Hypothesis

Dagger v1.0.0-beta.28 lets `dagger api call` invoke modules by workspace alias from a workflow `dagger.toml` via `-W <dir>`, and accepts OCI references via `-m`.

## Setup

Copied `modules/stub` and `dagger.lock` from `loom-engine` at commit `ef56e9c` into `/tmp/loom-m3-dagger-spike-RMKtH6/wf/` (with a minimal `dagger.toml` naming `step-a`) and `/tmp/loom-m3-dagger-spike-RMKtH6/standalone/step_a` (with no `dagger.toml` or `dagger.lock`), plus a minimal `launch-cwd/bundle.json`. Ran against local Dagger CLI and engine `v1.0.0-beta.28`.

## Run

```sh
sh /tmp/loom-m3-dagger-spike-RMKtH6/run.sh
sh /tmp/loom-m3-dagger-spike-RMKtH6/run2.sh
sh /tmp/loom-m3-dagger-spike-RMKtH6/run3.sh
```

## Outcome

- `dagger api call --silent -m <abs-path-to-module> scope --bundle <file>` succeeded (`exit=0`) both inside a workspace and on a standalone copy with no `dagger.toml` or `dagger.lock`.
- `dagger api call -W <dir> -m step-a` and `dagger api call -W <dir> step-a scope` both failed (`exit=1`: `local path "step-a" does not exist` and `unknown command "step-a"`).
- `dagger install --here ./modules/step_a` failed (`exit=1`: `ref "./modules/step_a" does not point to an initialized module`).
- `-m oci://ghcr.io/example/step:v1` failed (`local path ... does not exist`), and `-m docker.io/library/alpine:3.20` tried Go-import Git resolution (`no go-import meta tags`).
- `-m github.com/dagger/dagger@v0.0.0-nonexistent` entered Git ref resolution (`no Git ref matches version query`), confirming `-m` accepts local paths and remote Git refs.
- `dagger api call --help` also surfaced `--allow-llm`, required for remote modules that call Dagger's LLM API.

Hypothesis refuted. Dagger `v1.0.0-beta.28` resolves `dagger api call -m` directly from local paths and remote Git refs (not workspace aliases and not OCI references), and runs standalone `dagger-module.toml` modules without a parent `dagger.toml`.
