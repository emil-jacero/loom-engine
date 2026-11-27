# PROTOTYPE (throwaway, never commit): a module function that returns a Service

## Hypothesis
A Python Dagger module function that returns a `Service` can be kept running by `dagger api call ... up --ports H:C` in the kernel's style; the host browser reaches it, the container can call back to a host listener (by Service argument or by the docker0 address), an input `File` arrives from a host path, and killing the process group stops it quickly.

## Setup
- `modules/page/`: copy of `loom-engine/modules/stub` (HEAD 7075649, working tree), renamed `page`; `src/page/__init__.py` and `src/page/server.py` replaced. `dagger.toml` + `dagger.lock` copied from loom-engine, scope changed to `modules/page` (without a workspace `dagger.toml`, `dagger generate` does nothing and the module keeps the stub's functions). Generated with `dagger generate -y`. The `.git` I made was removed again; not tested whether the workspace needs it.
- Functions: `serve(bundle: File, cb: Service, cb_port: int, token: str) -> Service` (H2a), `serve-direct(bundle: File, cb_url: str, token: str) -> Service` (H2b). Both: `python:3-slim`, bundle at `/in/bundle.json`, `python /app/server.py` on 8000; `GET /` echoes the bundle; `GET /done` POSTs `{"decision":"approved","bundle_bytes":N}` with `Authorization: Bearer <token>` to the callback, answers with the result, then exits.
- `listener.py <ip> <port> <outfile> <token>`: host listener, appends the body and whether the token matched.
- Dagger v1.0.0-beta.28, local engine container. Ports 18080-18099 only.

## Run
```sh
cd <this folder>
python3 -I listener.py 127.0.0.1 18099 cb-a.txt tok1 &          # H2a listener
setsid ./run-h1a.sh > h1a.log 2>&1 &                             # H1/H2a/H3
curl http://127.0.0.1:18080/ ; curl http://127.0.0.1:18080/done ; cat cb-a.txt
# H2b: listener on docker0, then ./run-h1b.sh the same way (port 18081, cb 18098)
python3 -I listener.py 172.17.0.1 18098 cb-b.txt tok2 &
./h4.sh      # H4: group kill, time until port stops answering (needs run-h1b.sh, listener on 18098 optional)
./h4b.sh     # H4: time until the container is gone
```
The working command (H1), from `run-h1a.sh`:
`dagger api call --silent -m <abs>/modules/page serve --bundle <abs>/bundle.json --cb tcp://127.0.0.1:18099 --cb-port 18099 --token tok1 up --ports 18080:8000`

## Outcome
| | Result | Evidence |
|---|---|---|
| H1 module function returns Service, kept up with `up --ports` | Held | `curl http://127.0.0.1:18080/` -> `<h1>page</h1><pre>bundle: {"question":"hello bundle"}</pre>`. `dagger api call --silent -m M serve-direct ... up --ports 18081:8000` and `dagger call -m M serve-direct ... up --ports 18082:8000` (no `api`, no `--silent`) both work; the latter prints nothing without a TTY. Without `up`, `api call` just prints `Service@xxh3:b063...` and exits (service not kept). `up` without `--ports` forwards the container port to the same host port (it failed with `listen tcp 0.0.0.0:8000: bind: address already in use` because the host had 8000 in use). No form failed otherwise. |
| H2a Service argument `tcp://127.0.0.1:P` + binding | Held | `/done` -> `callback ok: ok`; `cb-a.txt`: `auth=ok {"decision": "approved", "bundle_bytes": 28}`. The host listener bound to 127.0.0.1 only. The function must be told the port (`--cb-port`); the binding hostname is `cb`. |
| H2b container -> `172.17.0.1:P` | Held, only if the listener binds on docker0 (or 0.0.0.0) | listener on 172.17.0.1: `cb-b.txt`: `auth=ok {...}`. Listener on 127.0.0.1 only: `callback FAILED: URLError(ConnectionRefusedError(111, 'Connection refused'))`, nothing written. |
| H3 File arg from a host path | Held | the bundle text shows in the page and `bundle_bytes` is 28 (the file size, plus newline). Host path passed as `--bundle /abs/bundle.json`. |
| H4 group SIGKILL | Port: held. Container: not immediate | `kill -KILL -- -<pgid>` (setsid group): host port stopped answering after 0.007 s (the `up` tunnel is the dagger process). The container keeps running in the engine for about 9.4 s afterwards (`ps` on the host: `python /app/server.py` gone after 9.39 s; 8 s earlier run: 2 of 4 gone at 3 s, all at 8 s). |
| H5 time to first answer | warm 1.4 s; first run 6.6 s | warm: second function, module and image already built (1.40 s). First run after the module source changed: 6.59 s (includes module build; `python:3-slim` probably already pulled, so image pull is not measured: not run). |

Also seen: after the page exits (`/done`) the port stops answering, but the `dagger api call ... up` process stays alive until killed (same as the earlier prototype). The forwarded port listens on `*:18080` (all interfaces), not on 127.0.0.1 only.

Hypothesis held, with two limits: the host listener must bind docker0 (or use the Service argument form), and killing the group leaves the container running for about 9 s.

## Follow-up: can the host side of `up` listen on 127.0.0.1 only?
Answer: not in v1.0.0-beta.28 by any form found.
1. Help of `dagger api call -m M serve-direct up --help`: the only flags are `--ports []PortForward` ("Frontend is the port accepting traffic on the host, backend is the service port") and `--random` ("Bind each tunnel port to a random port on the host"). `dagger --help` and `dagger api call --help` contain no bind, listen or interface option; no DAGGER_* variable is set in the environment and none is documented in the help. Not searched: the online docs, the engine source.
2. `up --ports 127.0.0.1:18080:8000` fails before anything starts: `Error: invalid argument "127.0.0.1:18080:8000" for "--ports" flag: portForward frontend not a valid integer: "127.0.0.1"`.
3. `up --ports 18080:8000`: `ss -ltnp` shows `*:18080` (dagger). `up --random`: `*:38587` (dagger), also all interfaces.
4. With the tunnel up on `18080:8000`, `curl http://172.17.0.1:18080/` (docker0) returned 200, as did 127.0.0.1. So the page is reachable from the LAN and from other containers; a firewall or an in-page token is the only protection. Not run: reach from another machine.
All processes killed; no port 1808x/3858x open.
