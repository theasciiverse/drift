package scenes

import (
	"github.com/phlx0/drift/internal/config"
	"github.com/phlx0/drift/internal/scene"
)

// show is the program of the showcase: every scene, the best first and no two
// of a kind in a row, each with the theme that suits it.
var show = []struct{ scene, theme string }{
	{"orrery", "cosmic"},
	{"plasma", "wildberries"},
	{"bonsai", "forest"},
	{"waveform", "dracula"},
	{"life", "gruvbox"},
	{"rain", "mono"},
	{"maze", "catppuccin"},
	{"pipes", "dracula"},
	{"boids", "gruvbox"},
	{"starfield", "wildberries"},
	{"clock", "rosepine"},
	{"constellation", "cosmic"},
	{"dvd", "catppuccin"},
	{"particles", "nord"},
}

// Show returns every scene in the order of the showcase.
func Show(cfg config.SceneConfig) []scene.Scene {
	all := make([]scene.Scene, 0, len(show))
	for _, s := range show {
		all = append(all, ByName(s.scene, cfg))
	}
	return all
}

// ThemeFor names the theme that the showcase gives a scene.
func ThemeFor(name string) string {
	for _, s := range show {
		if s.scene == name {
			return s.theme
		}
	}
	return "cosmic"
}
