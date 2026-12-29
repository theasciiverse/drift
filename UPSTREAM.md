# For upstream

What could go back to [phlx0/drift](https://github.com/phlx0/drift). Nothing has
been sent; David decides.

1. `beginTransition` during a fade-out: the scene changes at once, then the old fade
   ends and puts its own target back, so a quick second key press is lost.
2. SIGTERM, SIGHUP and SIGINT leave the terminal in raw mode on the alternate screen.
3. `drawHUD` places runes by their byte index, so the arrows leave gaps in the hint.
4. The maze draws a double wall at the right and bottom in windows with an even side.
5. `plasma` sends nearly every cell in every frame (2.2 MB a second at 100x30);
   rounding the field to a hundred steps halves that and looks the same.
6. `fade_seconds = 0` for the maze passes validation and divides by zero.
7. `hide_tmux_status` turns the status bar on again even if it was off before.
8. The README and `--help` name Go 1.23; `go.mod` needs 1.24.
9. A showcase that moves on by itself, with a theme for each scene.
