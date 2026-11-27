"""The entry of the page's container: run the review, then hand in its result.

It runs Plannotator on the artifact, on port 8080, and waits until the
person ends the review. Then it turns Plannotator's result into the result
of a page with review.page_result, adds the token and posts it to /result of
the kernel's listener (ADR 0009). It uses only the standard library.

With the arguments `check <file> <sha256>` it checks the binary against its
pin instead, and fails when the SHA-256 differs.
"""

from __future__ import annotations

import json
import os
import subprocess
import sys
import time
import urllib.error
import urllib.request

import review

RESULT_FILE = "/tmp/plannotator-result.json"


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
    done = subprocess.run(
        ["plannotator", "annotate", artifact, "--gate", "--json", "--result-file", RESULT_FILE],
        stdout=subprocess.DEVNULL,
    )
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
    outside, as a general comment that starts with its record's id."""
    raise NotImplementedError("post_comments")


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
