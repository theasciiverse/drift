#!/usr/bin/env python3
"""Records the catalog preview, asciiverse/drift.cast (hub/RECORDING.md): the
show at 100x30, five seconds of each scene, with the keys at the start.

    python3 asciiverse/record-preview.py out/drift [out.cast]

Needs pyte and ptyprocess.
"""
import json
import os
import sys
import tempfile
import time

from show import Show

COLS, ROWS = 100, 30
ARGS = ("--showcase", "--duration", "5", "--fps", "20")
SCENES = 8
program = os.path.abspath(sys.argv[1])
target = sys.argv[2] if len(sys.argv) > 2 else os.path.join(os.path.dirname(os.path.abspath(__file__)), "drift.cast")

show = Show(program, tempfile.mkdtemp(), COLS, ROWS, ARGS)
show.wait("the scenes", lambda: len(show.scenes()) > SCENES, 120)
end = time.time() - show.started - 0.35  # before the next scene comes in
show.key("q")
show.ended()

header = {"version": 3, "term": {"cols": COLS, "rows": ROWS, "type": "xterm-256color"},
          "timestamp": int(time.time()), "idle_time_limit": 2.0,
          "command": " ".join(("drift", *ARGS)), "title": "drift",
          "env": {"TERM": "xterm-256color", "COLORTERM": "truecolor", "LANG": "C.UTF-8"}}
with open(target, "w", encoding="utf-8") as file:
    file.write(json.dumps(header) + "\n")
    before = 0.0
    for at, text in show.output:
        if at > end:
            break
        file.write(json.dumps([round(at - before, 3), "o", text], ensure_ascii=False) + "\n")
        before = at
print(f"{target}: {os.path.getsize(target)} bytes, {end:.1f} s", show.scenes()[:SCENES])
