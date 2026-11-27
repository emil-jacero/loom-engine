"""The entry of the page's container: run the review, then hand in its result.

It runs Plannotator on the artifact, on port 8080, and waits until the
person ends the review. When the kernel handed the page marked comments, it
posts them to Plannotator once its server answers, so that the person sees
them again (assumption A21). Then it turns Plannotator's result into the result
of a page with review.page_result, adds the token and posts it to /result of
the kernel's listener (ADR 0009). It uses only the standard library.

With the arguments `check <file> <sha256>` it checks the binary against its
pin instead, and fails when the SHA-256 differs.
"""

from __future__ import annotations

import json
import os
import socket
import subprocess
import sys
import time
import urllib.error
import urllib.request

import review

RESULT_FILE = "/tmp/plannotator-result.json"
# Plannotator's port in the container, and its endpoint for comments from
# outside (evidence/03-plannotator-research/preload.md).
PORT = int(os.environ.get("PLANNOTATOR_PORT", "8080"))
EXTERNAL = "/api/external-annotations"


def check(path: str, pinned: str) -> int:
    with open(path, "rb") as f:
        data = f.read()
    try:
        review.check_sha256(data, pinned)
    except ValueError as e:
        print(f"plannotator page: {e}", file=sys.stderr)
        return 1
    return 0


def run() -> int:
    artifact = os.environ["LOOM_ARTIFACT"]
    name = os.environ["LOOM_NAME"]
    # Plannotator refuses a result file that is already there.
    if os.path.exists(RESULT_FILE):
        os.remove(RESULT_FILE)
    done = subprocess.Popen(
        ["plannotator", "annotate", artifact, "--gate", "--json", "--result-file", RESULT_FILE],
        stdout=subprocess.DEVNULL,
    )
    comments = os.environ.get("LOOM_COMMENTS")
    if comments and os.path.exists(comments):
        with open(comments, encoding="utf-8") as f:
            show_again(done, f.read())
    done.wait()
    try:
        with open(RESULT_FILE, encoding="utf-8") as f:
            raw = f.read()
        with open(artifact, encoding="utf-8", errors="replace") as f:
            source = f.read()
        result = review.page_result(raw, source, name)
    except (OSError, ValueError) as e:
        # Without a result the kernel would wait with no end. The page hands
        # in "none", which stores nothing and leaves a gate waiting.
        reason = f"Plannotator exited with {done.returncode} and gave no result that the page can read: {e}"
        print(f"plannotator page: {reason}", file=sys.stderr)
        result = {"result": "none", "comment": reason, "records": []}
    return post(result)


def post_comments(base_url: str, handed: str) -> None:
    """Post each handed comment to Plannotator's endpoint for comments from
    outside, as a general comment that starts with its record's id.

    handed is the file of --comments, {"records": [...]}. All comments go in
    one post, as a batch. It raises OSError when Plannotator does not take
    them.
    """
    annotations = review.shown_comments(handed)
    if not annotations:
        return
    body = json.dumps({"annotations": annotations}).encode()
    request = urllib.request.Request(
        base_url.rstrip("/") + EXTERNAL, data=body, method="POST", headers={"Content-Type": "application/json"}
    )
    try:
        with urllib.request.urlopen(request, timeout=30) as resp:
            resp.read()
    except urllib.error.HTTPError as e:
        raise OSError(f"Plannotator answered {e.code}: {e.read().decode(errors='replace')}") from None


def show_again(proc: subprocess.Popen, handed: str) -> None:
    """Wait until Plannotator's server answers on its port, then post the
    handed comments to it. A comment that is not shown is reported, and the
    review goes on without it."""
    deadline = time.monotonic() + 120
    while proc.poll() is None and time.monotonic() < deadline:
        try:
            socket.create_connection(("127.0.0.1", PORT), timeout=1).close()
            break
        except OSError:
            time.sleep(0.2)
    else:
        print("plannotator page: Plannotator's server did not answer, and no comment is shown again", file=sys.stderr)
        return
    try:
        post_comments(f"http://127.0.0.1:{PORT}", handed)
    except (OSError, ValueError) as e:
        print(f"plannotator page: the marked comments are not shown again: {e}", file=sys.stderr)


def post(result: dict) -> int:
    body = json.dumps({"token": os.environ["LOOM_TOKEN"], **result}).encode()
    request = urllib.request.Request(
        os.environ["LOOM_CALLBACK"], data=body, method="POST", headers={"Content-Type": "application/json"}
    )
    for attempt in range(5):
        try:
            with urllib.request.urlopen(request, timeout=30) as resp:
                print(f"plannotator page: the listener answered {resp.status}", file=sys.stderr)
                return 0
        except urllib.error.HTTPError as e:
            print(f"plannotator page: the listener answered {e.code}: {e.read().decode(errors='replace')}", file=sys.stderr)
            return 1
        except OSError as e:
            print(f"plannotator page: the listener is not reached: {e}", file=sys.stderr)
            time.sleep(2**attempt)
    return 1


if __name__ == "__main__":
    if len(sys.argv) == 4 and sys.argv[1] == "check":
        sys.exit(check(sys.argv[2], sys.argv[3]))
    sys.exit(run())
