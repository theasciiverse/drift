# drift

Fourteen quiet scenes for your terminal, one after another: planets circle a sun,
plasma glows, a bonsai grows and sheds its leaves, waves breathe, a maze carves
itself. Start it, lean back, and it plays until you stop it.

This is the Asciiverse edition: `PATCHES.md` lists what it changes. drift is by phlx0,
from https://github.com/phlx0/drift

## Play

    av install drift
    av play drift

It runs on Linux, macOS and Windows, in any window from **50x14**; bigger is better.
It is one small program: a release archive from this repository works on its own.

## Keys

| Key | |
| --- | --- |
| `n`, `Space`, `Enter` or `Down` | Next scene |
| `p` or `Up` | Previous scene |
| `t` or `Right` | Next theme |
| `Left` | Previous theme |
| `h` | Hold this scene, or let the show go on |
| `q`, `Esc` or `Ctrl+C` | Quit |

Each scene comes in a theme that suits it. Pick one with `t` and all scenes wear it;
`auto` gives each its own again.

## Scenes and themes

`orrery` `plasma` `bonsai` `waveform` `life` `rain` `maze` `pipes` `boids` `starfield`
`clock` `constellation` `dvd` `particles`

`cosmic` `nord` `dracula` `catppuccin` `gruvbox` `forest` `wildberries` `mono`
`rosepine` `ansi` (your terminal's own 16 colors)

## Options

    drift --showcase                  the show, as av starts it
    drift --showcase --scene clock    start with a scene and stay there
    drift --showcase --theme nord     every scene in one theme
    drift --showcase --duration 60    seconds for each scene, 0 to stay
    drift                             random order, until you press any key
    drift list scenes                 all scenes; drift list themes shows the colors
    drift config --init               write a configuration file to edit

The file is `~/.config/drift/config.toml` (`$XDG_CONFIG_HOME` counts; on Windows
`%APPDATA%\drift\config.toml`). It sets the order and speed of the scenes, how many
stars, birds or pipes there are, and themes of your own. `drift config` says
which file is in use.

`LOG_LEVEL=info drift --showcase 2>drift.log` logs what happens, `debug` every key
too.

The `drift` command that av installs adds `--showcase` itself; `drift --showcase=false`
is the random screensaver there.

## Building

With [Go](https://go.dev/) 1.24 or newer: `go build -o out/drift .`. `go test ./...`
runs the tests.

MIT, see `LICENSE`.
