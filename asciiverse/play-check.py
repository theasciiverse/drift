"""Checks the built drift in a pseudo-terminal: every scene draws at several
sizes, the show runs by itself, every key does what it says, and each way out
gives the terminal back. About half a minute, in scratch folders of its own.

    python3 asciiverse/play-check.py out/drift
"""
import concurrent.futures
import os
import signal
import sys
import tempfile
import time

from show import WINDOWS, Show, ask

sys.stdout.reconfigure(encoding="utf-8")
program = os.path.abspath(sys.argv[1])
SCENES = ("orrery plasma bonsai waveform life rain maze pipes boids starfield clock constellation "
          "dvd particles").split()
KEYS = "n next   p previous   t theme   h hold   q quit"


def check(true, what):
    if not true:
        sys.exit(f"WRONG: {what}")


def restored(show):
    """The alternate screen left and the cursor back, on the way out."""
    if WINDOWS:
        return True  # the console does this itself; nothing in the output to see
    text = "".join(text for _, text in show.output)
    return text.rfind("\x1b[?1049l") > text.rfind("\x1b[?1049h") >= 0 and text.rfind("\x1b[?25h") > text.rfind("\x1b[?25l")


def scene(name, cols, rows, home):
    show = Show(program, home, cols, rows, ("--showcase", "--scene", name, "--fps", "10"))
    show.wait("the keys", lambda: show.shows("q quit"))
    show.wait(f"{name} at {cols}x{rows}", lambda: show.drawn(rows - 2) > 20)
    check(show.scenes() == [name], f"{name} stays")
    show.key("q")
    check(show.ended() == 0 and restored(show), f"{name} quits cleanly")
    return f"{name} {cols}x{rows}"


def runs_by_itself(home):
    show = Show(program, home, args=("--showcase", "--duration", "1"))
    show.wait("a whole round", lambda: len(show.scenes()) > len(SCENES), 60)
    check(show.scenes()[:15] == SCENES + SCENES[:1], f"the order {show.scenes()}")
    check(len({e["theme"] for e in show.events("scene")}) >= 6, "scenes in themes of their own")
    show.key("esc")
    check(show.ended() == 0 and restored(show), "Esc quits cleanly")
    return "the show runs by itself, all fourteen scenes"


def keys(home):
    show = Show(program, home, 80, 24)
    show.wait("the keys", lambda: show.shows(KEYS))
    at = 0
    for key, step in (("n", 1), ("space", 1), ("down", 1), ("enter", 1), ("p", -1), ("up", -1)):
        at += step
        show.key(key)
        show.wait(f"{key} leads to {SCENES[at]}", lambda: show.scenes()[-1] == SCENES[at])
        time.sleep(0.7)
    show.key("t")
    show.wait("a theme", lambda: show.events("theme") and show.shows("theme: ansi"))
    show.key("left")
    show.wait("the scene's own theme", lambda: show.shows("theme: auto"))
    show.key("h")
    show.wait("held", lambda: show.shows("held"))
    if not WINDOWS:  # winpty reports a new size late or not at all
        for cols, rows in ((120, 40), (40, 12), (12, 4), (100, 30)):
            show.resize(cols, rows)
            show.wait(f"{cols}x{rows}", lambda: show.events("resize") and show.events("resize")[-1]["cols"] == str(cols))
            time.sleep(0.3)
        check(show.drawn() > 60, "drawn after a resize")
    show.key("ctrl-c")
    check(show.ended() == 0 and restored(show), "Ctrl+C quits cleanly")
    return "keys" if WINDOWS else "keys and resizing"


def signals(home):
    for number in (signal.SIGTERM, signal.SIGINT, signal.SIGHUP):
        show = Show(program, home)
        show.wait("a picture", lambda: show.shows("q quit"))
        show.pty.kill(number)
        check(show.ended() == 0 and restored(show), f"{number.name} quits cleanly")
        check("signal=" in show.text(), f"{number.name} is in the log")
    return "SIGTERM, SIGINT and SIGHUP"


def colors(home):
    show = Show(program, home, args=("--showcase", "--scene", "plasma", "--fps", "10"), COLORTERM="")
    show.wait("a picture", lambda: show.drawn() > 500)
    show.key("q")
    show.ended()
    text = "".join(text for _, text in show.output)
    check("38;2;" not in text and "38;5;" in text, "256 colors without COLORTERM")
    return "256 colors"


def screensaver(home):
    show = Show(program, home, args=("--duration", "1"))
    show.wait("three scenes", lambda: len(show.scenes()) > 2)
    show.key("x")
    check(show.ended() == 0 and restored(show), "any key quits")
    return "without --showcase any key quits"


def words(home):
    text, status = ask(program, home, "--help")
    check(status == 0 and "shell" not in text and "completion" not in text, "the help has no shell hooks")
    check(ask(program, home, "shell-init", "bash")[1] != 0, "there is no shell-init")
    listed = [line.strip() for line in ask(program, home, "list", "scenes")[0].splitlines()[1:]]
    check(sorted(listed) == sorted(SCENES), f"the scenes: {listed}")
    text, status = ask(program, home, "config", "--init")
    path = os.path.join(home, "config", "drift", "config.toml")
    check(status == 0 and os.path.exists(path), "the configuration is in the configuration folder")
    show = Show(program, home)
    show.wait("the scene's own theme with a fresh configuration", lambda: show.shows("theme: auto"))
    show.key("q")
    show.ended()
    with open(path, encoding="utf-8") as file:
        fresh = file.read()
    with open(path, "w", encoding="utf-8") as file:
        file.write(fresh.replace("[engine]", '[engine]\ntheme = "nord"', 1))
    show = Show(program, home)
    show.wait("the theme of the configuration", lambda: show.shows("theme: nord"))
    show.key("q")
    show.ended()
    return "help, lists and configuration"


def run(job):
    name, *args = job
    return globals()[name](*args, tempfile.mkdtemp())


if __name__ == "__main__":
    jobs = [("runs_by_itself",), ("keys",), ("screensaver",), ("words",)]
    jobs += [] if WINDOWS else [("signals",), ("colors",)]  # a Windows console is always in 24 bits
    jobs += [("scene", name, *size) for size in ((80, 24), (140, 45)) for name in SCENES]
    # processes, not threads: reading the plasma takes pyte all of a core
    with concurrent.futures.ProcessPoolExecutor(6) as pool:
        for done in pool.map(run, jobs):
            print("ok ", done, flush=True)
    print("All right.")
