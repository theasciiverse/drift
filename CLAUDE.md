# drift (Asciiverse packaging)

phlx0's terminal screensaver (Go, tcell, MIT), packaged for the Asciiverse catalog
(id `drift`, kind `art`). Not our code: keep our changes small and separate, and list
every one in PATCHES.md. Scenes and themes stay as upstream made them.

- `upstream` is github.com/phlx0/drift (branch `main`; never push its tags); ours is
  branch `asciiverse`, `origin` github.com/theasciiverse/drift. The history holds 100
  MB of upstream's recordings: clone with `--filter=blob:none` or `--depth 1`.
- Build: `go build -o out/drift .`; test: `go vet ./... && go test ./...`; all six
  archives: `asciiverse/build.sh dist`.
- av starts `drift --showcase`. Order and theme of each scene: `internal/scenes/show.go`;
  a test fails when a new upstream scene is missing there.
- `python3 asciiverse/play-check.py out/drift` checks the built program in half a
  minute, in scratch folders. Scripted runs set a scratch `HOME` and
  `XDG_CONFIG_HOME`: the configuration is shared with upstream's drift.
- No shell hooks, no contact with the network. After an upstream merge look for both,
  and read the new texts.
- Release: tag `v<version>+<date of upstream's last commit>-av.<n>`, push it, then run
  `asciiverse-smoke.yml` with that tag.
- Preview: `python3 asciiverse/record-preview.py out/drift`.
- Catalog drafts: `asciiverse/drift.toml` and `.md`, copied to hub. On our page the
  scene `dvd` is "the bouncing logo".
