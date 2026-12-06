#!/usr/bin/env python3
"""Compile-only stub of the policy test script (slice S4 of recall-policy-test).

Task 4.2 replaces each body with the code. Every function raises NotImplementedError.
"""

import pathlib

# The folder of the script, and the data folder of the policy test with its notices file.
EVAL = pathlib.Path(__file__).resolve().parent
DATA = EVAL / "policy"
NOTICES = DATA / "notices.json"


def search(body):
    """The request to the search API of TED: post body, a dict, and return the answer as a dict."""
    raise NotImplementedError("policy.search")


def main():
    raise NotImplementedError("policy.main")


if __name__ == "__main__":
    main()
