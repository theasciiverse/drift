"""drift in a pseudo-terminal on any system, for play-check.py and
record-preview.py: real keys go in, the screen and the session log come out.
Needs pyte and ptyprocess (on Windows pywinpty).
"""
import os
import re
import subprocess
import sys
import threading
import time

import pyte

WINDOWS = sys.platform == "win32"
KEYS = {"up": "\x1b[A", "down": "\x1b[B", "right": "\x1b[C", "left": "\x1b[D",
        "enter": "\r", "esc": "\x1b", "space": " ", "ctrl-c": "\x03"}


def environment(home, **more):
    env = {k: v for k, v in os.environ.items()
           if not k.startswith(("VTE_", "TERM_PROGRAM", "KITTY_", "WT_", "TMUX", "XDG_")) and k != "NO_COLOR"}
    config = os.path.join(home, "config")
    env.update(HOME=home, USERPROFILE=home, XDG_STATE_HOME=os.path.join(home, "state"),
               XDG_CONFIG_HOME=config, APPDATA=config, LOG_LEVEL="debug", TERM="xterm-256color",
               COLORTERM="truecolor", LANG="C.UTF-8", USER="player", LOGNAME="player")
    env.update(more)
    return env


def ask(program, home, *args):
    """What the program prints with these arguments, and its exit status."""
    done = subprocess.run([program, *args], env=environment(home), capture_output=True,
                          stdin=subprocess.DEVNULL, timeout=60)
    return (done.stdout + done.stderr).decode("utf-8").replace("\r\n", "\n"), done.returncode


class Show:
    def __init__(self, program, home, cols=100, rows=30, args=("--showcase",), **more):
        self.log = os.path.join(home, f"drift-{time.time_ns()}.log")
        open(self.log, "w").close()
        self.screen = pyte.Screen(cols, rows)
        self.stream = pyte.Stream(self.screen)
        self.lock = threading.Lock()
        self.output = []  # (seconds since the start, text)
        self.started = time.time()
        command, env = [program, *args], environment(home, **more)
        if WINDOWS:
            from winpty import PtyProcess
            script = os.path.join(home, "drift.cmd")
            with open(script, "w", encoding="utf-8") as file:
                file.write(f"@chcp 65001 >nul\n@{subprocess.list2cmdline(command)} 2>\"{self.log}\"\n@exit %errorlevel%\n")
            self.pty = PtyProcess.spawn(["cmd.exe", "/c", script], dimensions=(rows, cols), env=env)
        else:
            from ptyprocess import PtyProcessUnicode
            self.pty = PtyProcessUnicode.spawn(
                ["/bin/sh", "-c", 'log=$1; shift; exec "$@" 2>"$log"', "sh", self.log, *command],
                dimensions=(rows, cols), env=env)
        self.reader = threading.Thread(target=self.read, daemon=True)
        self.reader.start()

    def read(self):
        while True:
            try:
                text = self.pty.read(65536)
            except Exception:
                return
            for query, answer in (("\x1b[6n", "\x1b[1;1R"), ("\x1b[c", "\x1b[?62;22c")):
                if query in text:
                    self.pty.write(answer)
            self.output.append((time.time() - self.started, text))
            with self.lock:
                self.stream.feed(text)

    def key(self, *names):
        for name in names:
            self.pty.write(KEYS.get(name, name))

    def resize(self, cols, rows):
        with self.lock:
            self.screen.resize(rows, cols)
        self.pty.setwinsize(rows, cols)

    def lines(self):
        with self.lock:
            return [line.rstrip() for line in self.screen.display]

    def shows(self, text):
        return any(text in line for line in self.lines())

    def drawn(self, rows=None):
        """How many cells of the screen, or of its first rows, aren't blank."""
        return sum(not c.isspace() and c != "\u2800" for line in self.lines()[:rows] for c in line)

    def text(self):
        with open(self.log, encoding="utf-8", errors="replace") as file:
            return file.read()

    def events(self, kind):
        """The log's lines of this kind, each as a dict."""
        return [dict(re.findall(r'(\w+)=("[^"]*"|\S*)', line))
                for line in self.text().splitlines() if f" msg={kind} " in line + " "]

    def scenes(self):
        """The scenes shown so far."""
        return [e["scene"] for e in self.events("start")] + [e["name"] for e in self.events("scene")]

    def wait(self, what, true, seconds=20):
        until = time.time() + seconds
        while not (result := true()):
            if time.time() > until:
                self.stop()
                sys.exit(f"MISSING: {what}\n{self.text()[-1500:]}\n" + "\n".join(self.lines()))
            time.sleep(0.05)
        return result

    def ended(self):
        """Waits for the end; the exit status."""
        self.wait("the end", lambda: not self.pty.isalive())
        self.reader.join(2)
        return self.pty.exitstatus

    def stop(self):
        if self.pty.isalive():
            self.pty.terminate(force=True)
