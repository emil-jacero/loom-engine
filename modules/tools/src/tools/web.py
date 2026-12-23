"""HTTP and text handling for the tools.

Nothing here imports Dagger or the package, so the unit tests run without
them. `get` is the one function that touches the network, and no unit test
calls it.
"""

from __future__ import annotations

import hashlib
import html
import ipaddress
import json
import re
import socket
import urllib.error
import urllib.parse
import urllib.request
import zlib
from html.parser import HTMLParser

USER_AGENT = "Mozilla/5.0 (compatible; research-fetch/0.1)"
TIMEOUT = 20  # seconds for one request
MAX_BYTES = 3_000_000  # of one answer; what comes after is cut off


def digest(text: str) -> str:
    """Return the SHA-256 of a text. The kernel stores an artifact under it."""
    return hashlib.sha256(text.encode()).hexdigest()


def blocked(url: str, *, look_up: bool = True) -> str:
    """Return why url must not be fetched, or "" if it may be.

    A model chooses the address after reading pages that anyone can write, so
    only http and https to a public address pass. An address on this machine
    or its network does not. Behind a proxy a name cannot be looked up here.
    Then the proxy refuses a name that leads to such an address, as the
    gateway of Loom does, and look_up is False.
    """
    parts = urllib.parse.urlsplit(url)
    if parts.scheme not in ("http", "https") or not parts.hostname:
        return "it is not an http or https address"
    if not look_up:
        try:
            address = ipaddress.ip_address(parts.hostname.split("%")[0])
        except ValueError:
            return ""  # a name
        return "" if address.is_global else "its host is not a public address"
    try:
        found = socket.getaddrinfo(parts.hostname, None)
    except OSError:
        return "its host was not found"
    for info in found:
        if not ipaddress.ip_address(info[4][0].split("%")[0]).is_global:
            return "its host is not a public address"
    return ""


class _Redirects(urllib.request.HTTPRedirectHandler):
    """Checks each address a page redirects to."""

    def __init__(self, private: bool, look_up: bool):
        self.private, self.look_up = private, look_up

    def redirect_request(self, req, fp, code, msg, headers, newurl):
        if not self.private and (reason := blocked(newurl, look_up=self.look_up)):
            raise urllib.error.URLError(f"it redirects to {newurl}, and {reason}")
        return super().redirect_request(req, fp, code, msg, headers, newurl)


def get(
    url: str, headers: dict[str, str] | None = None, *, private: bool = False, proxy: str = ""
) -> tuple[int, str, str, bytes]:
    """GET url and return the status, the final address, the content type and the body.

    An HTTP error status is returned, not raised. OSError means there was no
    HTTP answer at all. private lets a test reach a local server. proxy is the
    web proxy that every request goes through, such as the gateway of Loom.
    """
    if not private and (reason := blocked(url, look_up=not proxy)):
        raise OSError(reason)
    request = urllib.request.Request(url, headers={"User-Agent": USER_AGENT, "Accept-Encoding": "gzip", **(headers or {})})
    proxies = [urllib.request.ProxyHandler({"http": proxy, "https": proxy})] if proxy else []
    opener = urllib.request.build_opener(_Redirects(private, not proxy), *proxies)
    try:
        answer = opener.open(request, timeout=TIMEOUT)
    except urllib.error.HTTPError as err:
        answer = err  # it has the status, the headers and the body
    with answer:
        body = answer.read(MAX_BYTES)
        if answer.headers.get("Content-Encoding", "").lower() == "gzip":
            # decompressobj takes a stream that MAX_BYTES cut short.
            body = zlib.decompressobj(31).decompress(body, MAX_BYTES)
        return answer.status, answer.url, answer.headers.get("Content-Type", ""), body


def decode(body: bytes, content_type: str) -> str:
    """Decode a body with the charset its header or its HTML names. The default is UTF-8."""
    named = re.search(r"charset=[\"']?([\w.-]+)", content_type, re.I)
    in_html = re.search(rb"<meta[^>]+charset=[\"']?([\w.-]+)", body[:4096], re.I)
    charset = named.group(1) if named else in_html.group(1).decode("ascii") if in_html else "utf-8"
    try:
        return body.decode(charset, errors="replace")
    except LookupError:
        return body.decode("utf-8", errors="replace")


# Elements whose text is not part of what the page says.
SKIP = {"script", "style", "noscript", "template", "svg", "iframe", "nav", "footer", "aside", "form", "button", "select"}
# Elements that start on a new line.
BLOCK = {
    "p", "div", "section", "article", "main", "header", "ul", "ol", "table", "blockquote", "pre", "figure",
    "figcaption", "dl", "dt", "dd", "details", "summary", "address", "hr", "br", "tr", "li",
    "h1", "h2", "h3", "h4", "h5", "h6",
}  # fmt: skip
LINE = {"br", "li", "tr"}  # they start a new line; the other blocks leave an empty one
HEADINGS = {"h1": "# ", "h2": "## ", "h3": "### ", "h4": "#### ", "h5": "##### ", "h6": "###### "}


class _Text(HTMLParser):
    def __init__(self, base: str):
        super().__init__()
        self.base, self.out, self.title = base, [], []
        self.skip = self.pre = 0
        self.in_title = self.first_cell = False
        self.links: list[tuple[int, str]] = []  # where a link's text starts in out, and its address

    def handle_starttag(self, tag, attrs):
        if tag in SKIP:
            self.skip += 1
        if self.skip:
            return
        if tag == "title":
            self.in_title = True
        elif tag == "pre":
            self.pre += 1
        elif tag == "a":
            href = urllib.parse.urljoin(self.base, dict(attrs).get("href") or "")
            self.links.append((len(self.out), href if href.startswith(("http://", "https://")) else ""))
        if tag in BLOCK:
            self.out.append("\n" if tag in LINE else "\n\n")
        if tag in HEADINGS:
            self.out.append(HEADINGS[tag])
        elif tag == "li":
            self.out.append("- ")
        elif tag == "tr":
            self.first_cell = True
        elif tag in ("td", "th"):
            self.out.append("" if self.first_cell else " | ")
            self.first_cell = False

    def handle_endtag(self, tag):
        if tag in SKIP:
            self.skip = max(0, self.skip - 1)
        if self.skip:
            return
        if tag == "title":
            self.in_title = False
        elif tag == "pre":
            self.pre = max(0, self.pre - 1)
        elif tag == "a" and self.links:
            start, href = self.links.pop()
            text = "".join(self.out[start:]).strip()
            if href and text and "\n" not in text and href.split("#")[0] != self.base.split("#")[0]:
                self.out[start:] = [f"[{text}]({href})"]
        if tag in BLOCK and tag not in LINE:
            self.out.append("\n\n")

    def handle_data(self, data):
        if self.in_title:
            self.title.append(data)
        elif not self.skip:
            self.out.append(data if self.pre else re.sub(r"\s+", " ", data))


def html_to_text(page: str, base: str = "") -> tuple[str, str]:
    """Return the title and the text of an HTML page.

    Headings, list items and table rows keep a plain-text mark, and a link
    keeps its address as [text](address), so a reader can follow a page to
    the source it cites. Scripts, styles and navigation are left out.
    """
    parser = _Text(base)
    parser.feed(page)
    parser.close()
    lines = [re.sub(r"[ \t\xa0]+", " ", line).strip() for line in "".join(parser.out).split("\n")]
    text = re.sub(r"\n{3,}", "\n\n", "\n".join(lines)).strip()
    return " ".join("".join(parser.title).split()), text


LINE_BYTES = 1800  # Dagger cuts each line of a tool result at 2,000 bytes


def wrap(text: str, limit: int = LINE_BYTES) -> str:
    """Break every line of more than limit bytes, at a space where it has one.

    A line break in place of a space leaves the words as they are, so a quote
    is still found on the page.
    """
    out = []
    for line in text.split("\n"):
        data = line.encode()
        pos = 0
        while len(data) - pos > limit:
            cut = data.rfind(b" ", pos + 1, pos + limit)
            if cut < 0:
                cut = pos + limit
                while data[cut] & 0xC0 == 0x80:  # not inside a character
                    cut -= 1
            out.append(data[pos:cut].decode())
            pos = cut
            while pos < len(data) and data[pos] == 0x20:
                pos += 1
        out.append(data[pos:].decode())
    return "\n".join(out)


def strip_tags(text: str) -> str:
    return html.unescape(re.sub(r"<[^>]+>", "", text)).strip()


def brave_results(raw: str) -> list[dict]:
    """Return the web results of a Brave Search answer: title, url, description and age."""
    web = json.loads(raw).get("web") or {}
    return [
        {
            "title": strip_tags(r.get("title") or ""),
            "url": r["url"],
            "description": strip_tags(r.get("description") or ""),
            "age": r.get("age") or "",
        }
        for r in web.get("results") or []
        if isinstance(r, dict) and r.get("url")
    ]
