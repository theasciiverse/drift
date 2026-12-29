# Changes from upstream

This is the Asciiverse packaging of [drift](https://github.com/phlx0/drift) by
phlx0, a terminal screensaver in Go (MIT, `LICENSE`). Upstream is the `upstream`
remote; this build is its `main` at 0f2ee80 (October 15, 2026), four commits after
v1.3.0. The `asciiverse` branch carries the changes below. The fourteen scenes and
the ten themes are upstream's.

## Code

- **The show** (`internal/scenes/show.go`, new; `internal/engine/engine.go`):
  `--showcase` stood still until a key was pressed. Now it runs by itself, the best
  scenes first, each in a theme that suits it until the player picks one (`t`, an
  option or the configuration). `n`, Space, `p`, `t` and `h` (hold) are new beside
  upstream's arrows and letters; the keys are shown at the start. `--scene` and
  `scenes` in the configuration count here too.
- **Quick key presses** (`beginTransition`): a second press during the fade to the
  next scene was lost.
- **Shorter turns** (`internal/config/config.go`): a scene plays for 30 seconds, not
  60.
- **No shell integration** (`cmd/drift/root.go`): `shell-init`, its hooks for zsh,
  bash and fish, and the generated `completion` command are gone, with the texts
  about them. `drift` without options still plays until any key is pressed.
- **Clean exit** (`engine.go`): a closed window, SIGTERM and SIGINT give the terminal
  back, as `q` and Ctrl+C do.
- **Windows** (`config.go`, `root.go`): the configuration is in `%APPDATA%\drift`, not
  in `.config`; a double click starts drift instead of a note about command lines.
- **maze** (`maze.go`): no double wall at the edge of windows with an even side.
- **plasma** (`plasma.go`): drawn in a hundred steps of color, which look the same and
  send half as much to the terminal.
- **Tiny windows**: a window reported as 0x0 counts as one cell.
- **Session log** (`internal/engine/session.go`, new): `LOG_LEVEL=info` writes the
  events of a session to stderr, `debug` also every key and the state each second.
- `showcase_test.go`, `root_test.go` (new): the show, its keys, every scene at sizes
  from 0x0 to 200x1, and no word about shell hooks in the help.

drift opens no connections, makes no sound and looks for no updates. It writes only
the configuration file, when asked to (`drift config --init`), and starts another
program (`tmux`) only when `hide_tmux_status` is set there.

## Packaging

- Upstream's workflows, GoReleaser, AUR and Nix files, its recordings (`demo/`, 100
  MB) and its contact pages are removed on this branch.
- `.github/workflows/asciiverse-release.yml`, `asciiverse/build.sh` (new): av
  archives for Linux (static), macOS and Windows, on x86-64 and ARM64, plus
  SHA256SUMS, on a `*-av.*` tag.
- `.github/workflows/asciiverse-smoke.yml`, `asciiverse/smoke-local.py`,
  `asciiverse/play-check.py`, `asciiverse/show.py` (new): hub's smoke test against
  this repo's own release, then every scene, key and way out in the real program.
- `asciiverse/record-preview.py` (new): the catalog preview.
- `asciiverse/drift.toml`, `.md`, `.cast` (new): the catalog manifest, store page and
  preview.
- `README.md` is about this edition; `CLAUDE.md`, `PATCHES.md` and `UPSTREAM.md` are
  new.
