#!/usr/bin/env python3
"""Unpacks the UX specification into one HTML page for each artboard.

The specification is one page that holds every artboard, packed. To compare a
built screen with its artboard (ADR-0032), the artboard must open alone, at
its own size. This writes each artboard to the folder you name and prints
which file is which.

    python3 docs/architecture/ux/unpack.py <folder>
    python3 -m http.server 8399 --bind 127.0.0.1 --directory <folder>

Then open http://127.0.0.1:8399/<file> in the browser. Write to a folder
outside the repository: the pages are copies.
"""
import base64
import gzip
import json
import os
import re
import sys

PAGE = os.path.join(os.path.dirname(os.path.abspath(__file__)), "Factory admin console - Page 2.html")


def block(lines, kind):
    """The text of the script block of this kind."""
    start = lines.index('<script type="__bundler/%s">' % kind) + 1
    end = lines.index("</script>", start)
    return "\n".join(lines[start:end])


def main():
    if len(sys.argv) != 2:
        sys.exit(__doc__)
    out = sys.argv[1]
    os.makedirs(out, exist_ok=True)
    lines = [line.strip() for line in open(PAGE, encoding="utf-8").read().split("\n")]
    manifest = json.loads(block(lines, "manifest"))
    template = json.loads(block(lines, "template"))

    frame = re.compile(r'<h2>(.*?)</h2><iframe src="about:blank#([0-9a-f-]+)"[^>]*width="(\d+)" height="(\d+)"')
    for title, key, width, height in frame.findall(template):
        entry = manifest[key]
        data = base64.b64decode(entry["data"])
        if entry.get("compressed"):
            data = gzip.decompress(data)
        name = key + ".html"
        with open(os.path.join(out, name), "wb") as page:
            page.write(data)
        print("%s  %4s x %-4s  %s" % (name, width, height, title))


if __name__ == "__main__":
    main()
