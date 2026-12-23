#!/usr/bin/env python3
"""Drive Loom from a program, over its web API.

It starts a run, waits for its gates, reads what each gate shows, answers it,
and reads what the run wrote. It needs Python 3 and nothing else.

    loom up                                                 # in one terminal
    python3 examples/drive.py stub "Why is the sky blue?"   # in another

Stop it at any point and start it again with the same --key: it goes on with
the same run.
"""

import argparse
import http.client
import json
import sys
import time
import urllib.error
import urllib.parse
import urllib.request
import uuid

ENDED = ("delivered", "abandoned")


class Loom:
    """The calls of the web API that this program needs."""

    def __init__(self, url):
        # loom up prints a URL with a token when other computers can reach it.
        parts = urllib.parse.urlsplit(url)
        self.base = f"{parts.scheme}://{parts.netloc}"
        self.token = urllib.parse.parse_qs(parts.query).get("token", [""])[0]

    def open(self, path, body=None):
        request = urllib.request.Request(self.base + path)
        if self.token:
            request.add_header("Authorization", "Bearer " + self.token)
        if body is not None:
            request.data = json.dumps(body).encode()
            request.add_header("Content-Type", "application/json")
        # The news sends a sign of life every 15 seconds.
        return urllib.request.urlopen(request, timeout=60)

    def call(self, path, body=None):
        with self.open(path, body) as answer:
            return json.load(answer)

    def text(self, address, revision):
        path = f"/api/artifacts/{urllib.parse.quote(address, safe='')}/content?revision={revision}"
        with self.open(path) as answer:
            return answer.read().decode(errors="replace")

    def newest_news(self):
        """The number of the newest event. The news begins with it."""
        with self.open("/api/news") as stream:
            for line in stream:
                if line.startswith(b"id:"):
                    return int(line[3:])
        raise OSError("the news ended before its first line")

    def news(self, after):
        """Every event after the number, once and in order, for ever."""
        while True:
            try:
                with self.open(f"/api/news?after={after}") as stream:
                    number = event = data = None
                    for line in stream:
                        name, _, value = line.decode().rstrip("\r\n").partition(": ")
                        if name == "id":
                            number = int(value)
                        elif name == "event":
                            event = value
                        elif name == "data":
                            data = value
                        elif not name and data is not None:  # an empty line ends an event
                            yield event, json.loads(data)
                            after, event, data = number, None, None
            except urllib.error.HTTPError:
                raise
            except (OSError, http.client.HTTPException) as cut:
                print(f"the news was cut off ({cut}), and goes on after event {after}")
            time.sleep(1)


def answer_gates(loom, run, answer):
    """Answer the gate at which the run waits, if it waits at one."""
    for gate in loom.call("/api/gates")["gates"]:
        if gate["run"] != run:
            continue
        print(f"gate: {gate['title']}  ({', '.join(gate['answers'])})")
        for shown in gate["about"]:
            print(f"--- {shown['address']}@{shown['revision']}")
            print(loom.text(shown["address"], shown["revision"]).rstrip())
            print("---")
        try:
            # The time says which gate this answers, should it have closed by now.
            loom.call(f"/api/runs/{run}/answer", {"answer": answer, "opened": gate["opened"]})
            print(f"answered: {answer}")
        except urllib.error.HTTPError as refused:
            if refused.code != 409:
                raise
            print("somebody else answered it first")


def drive(loom, workflow, question, key, answer):
    start = {
        "workflow": workflow,
        "inputs": {"question": question},
        "started_by": {"kind": "program", "name": "drive"},
        "key": key,
    }
    # The place in the news is taken before the start, so nothing is missed.
    after = loom.newest_news()
    run = loom.call("/api/runs", start)
    name = run["id"]
    print(f"started {name} with the key {key}")

    # An event says that something changed, and then the program looks itself.
    status = run["status"]
    answer_gates(loom, name, answer)
    news = loom.news(after)
    while status not in ENDED:
        event, data = next(news)
        if event == "revision" and data["address"].startswith(f"loom:{name}/"):
            print(f"news: {data['address']}@{data['number']} was written")
        elif event == "run" and data["run"] == name:
            status = data["status"]
            print(f"news: the run is {status} at {data['step']}")
        elif event == "gate" and data["run"] == name and data["state"] == "open":
            print(f"news: a gate opened at {data['step']}")
            answer_gates(loom, name, answer)

    wrote = [row for row in loom.call("/api/artifacts?sort=time")["artifacts"] if row["name"].startswith(name + "/")]
    for row in wrote:
        print(f"{row['address']}@{row['revision']['number']}  {row['revision']['media_type']}")
    # The last text that the run wrote is its result, such as a report.
    texts = [row for row in wrote if row["revision"]["media_type"].startswith("text/markdown")]
    for row in texts[-1:]:
        print(f"--- {row['address']}")
        print(loom.text(row["address"], row["revision"]["number"]).rstrip())
        print("---")

    again = loom.call("/api/runs", start)
    if status == "abandoned":
        print(f"loom status {name} says why it was abandoned")
    print(f"the same start again gives {again['id']}, which is {again['status']}")
    return again["id"] == name and status == "delivered"


def main():
    args = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    args.add_argument("workflow")
    args.add_argument("question")
    args.add_argument("--url", default="http://127.0.0.1:7420/", help="the URL that loom up prints")
    args.add_argument("--key", default=str(uuid.uuid4()), help="a start with a key of before goes on with that run")
    args.add_argument("--answer", default="approve", help="the answer to each gate")
    args = args.parse_args()
    try:
        done = drive(Loom(args.url), args.workflow, args.question, args.key, args.answer)
    except urllib.error.HTTPError as refused:
        # An error of the web API is a JSON object with one sentence.
        sys.exit(f"{refused.url}: {refused.code}: {json.load(refused)['error']}")
    except KeyboardInterrupt:
        sys.exit(f"stopped: go on with --key {args.key}")
    except OSError as error:
        sys.exit(f"Loom does not answer at {args.url}: {error}. Is loom up running?")
    sys.exit(0 if done else 1)


if __name__ == "__main__":
    main()
