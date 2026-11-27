# PROTOTYPE: Plannotator as a Dagger service (design B)

Throwaway. Never commit. Answers four facts for Loom milestone 2, design B.

## Hypothesis

Plannotator 0.28.32 runs as a Dagger service whose page reaches the host browser through `up --ports`. Its gate result carries each comment with its quoted text. The result can come back through a cache volume or through a host callback, and the page is usable within seconds.

## Setup

- `plannotator`: a copy of `~/.local/bin/plannotator`, version 0.28.32, licence Apache-2.0 (LICENSE-APACHE in the upstream repo).
- `plan.md`: a sample plan.
- `wrap.sh`: runs `plannotator annotate --gate --json --result-file`, then copies the result to the cache volume and POSTs it to the host.
- `callback.py`: a host listener on 127.0.0.1:8099. It saves the POST body to `host-result.json`.
- `review.dagger`: builds a `debian:bookworm-slim` container with the files above and env `PLANNOTATOR_REMOTE=1` and `PLANNOTATOR_PORT=19432`, then runs `as-service` and `up --ports 19432:19432`.
- `read-result.dagger`: mounts the same cache volume and prints `/cache/result.json`.
- Dagger v1.0.0-beta.28.

## Run

```sh
python3 -I callback.py "$PWD/host-result.json" > callback.log 2>&1 &
dagger review.dagger > review.log 2>&1 &
# open http://127.0.0.1:19432, review, press Approve
dagger read-result.dagger
```

## Outcome

| Fact | Result |
|---|---|
| Runs in a container, page reaches the host | Yes. HTTP 200 and `<title>Plannotator</title>` |
| Cold start (command to usable page) | 5.1 s, including the apt layer from cache |
| Way back: cache volume | Works. `read-result.dagger` printed `{"decision":"approved"}` |
| Way back: host callback | Works. `callback.log`: `POST /result 200`, 24 bytes, the same JSON |
| `up` ends when the service process exits | No. The page went down, but `dagger review.dagger` kept running ("3 steps running") until it was killed |
| Comments with quoted text in the result | Yes, as Markdown text, not as fields (run 2) |

Run 1 (`run1/`): no comments, Approve. Result `{"decision":"approved"}`. It says nothing about whether Approve keeps comments; that stays untested.

Run 2 (`run2/`): warm start 1.1 s. The owner left a global comment, a comment and a deletion, then pressed Send feedback. Host callback, cache volume and stdout held the same 430 bytes:

```json
{"decision":"annotated","feedback":"# File Feedback\n\nI've reviewed this file and have 3 pieces of feedback:\n\n## 1. General feedback about the file\n> Global comment\n\n## 2. (line 5) Feedback on: \"How Anthropic prompt caching works: breakpoints, TTL, what invalidates it.\"\n> Comment 1\n\n## 3. (line 6) Remove this\n```\nw OpenAI automatic caching works, and its minimum p\n```\n> I don't want this in the file.\n\n---\n"}
```

- The field is `feedback`, not `message` as the binary's help text says.
- Each item has a kind (general, comment, remove), a line number and the exact selected text, even when the selection cuts a word in half. There is no prefix, suffix or offset.

Hypothesis held, with one limit. The service and both ways back work, and every comment comes back with its line and quote, but only inside one Markdown string that a parser must split.
