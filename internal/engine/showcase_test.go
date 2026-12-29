package engine

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
	"github.com/phlx0/drift/internal/config"
	"github.com/phlx0/drift/internal/scene"
	"github.com/phlx0/drift/internal/scenes"
)

type player struct {
	*Engine
	t    *testing.T
	s    tcell.SimulationScreen
	w, h int
}

func showcase(t *testing.T, change func(*config.Config)) *player {
	cfg := config.Default()
	cfg.Engine.Showcase = true
	if change != nil {
		change(cfg)
	}
	e := New(*cfg)
	e.allThemes = cfg.AllThemes()
	e.setupShowcase()
	p := &player{e, t, simScreen(t, 80, 24), 80, 24}
	e.scenes[e.cur].Init(p.w, p.h, e.theme)
	return p
}

func (p *player) key(key tcell.Key, r rune) bool {
	return p.handleEvent(tcell.NewEventKey(key, r, 0), p.s, &p.w, &p.h)
}

func (p *player) run(seconds float64) {
	for range int(seconds / 0.05) {
		p.handleTick(0.05, p.s, &p.w, &p.h)
	}
}

func (p *player) shows(text string) bool {
	cells, w, _ := p.s.GetContents()
	var b strings.Builder
	for i, c := range cells {
		b.WriteString(string(c.Runes))
		if i%w == w-1 {
			b.WriteByte('\n')
		}
	}
	return strings.Contains(b.String(), text)
}

func (p *player) is(name, theme string) {
	p.t.Helper()
	if got := p.scenes[p.cur].Name(); got != name || p.theme.Name != theme {
		p.t.Fatalf("shows %s in %s, want %s in %s", got, p.theme.Name, name, theme)
	}
}

func TestShowHasEveryScene(t *testing.T) {
	seen := map[string]bool{}
	for _, s := range scenes.Show(config.Default().Scene) {
		seen[s.Name()] = true
		if _, ok := scene.Themes[scenes.ThemeFor(s.Name())]; !ok {
			t.Errorf("%s has no theme", s.Name())
		}
	}
	for _, name := range scenes.Names() {
		if !seen[name] {
			t.Errorf("%s is missing", name)
		}
	}
}

func TestShowRunsByItself(t *testing.T) {
	p := showcase(t, nil)
	p.run(1)
	if !p.shows(keysHint) {
		t.Fatal("the keys don't show at the start")
	}
	p.run(6)
	if p.shows("n next") {
		t.Fatal("the keys stay on the screen")
	}
	for _, s := range p.scenes {
		p.is(s.Name(), scenes.ThemeFor(s.Name()))
		p.run(30.75)
	}
	p.is(p.scenes[0].Name(), scenes.ThemeFor(p.scenes[0].Name()))
}

func TestShowKeys(t *testing.T) {
	p := showcase(t, nil)
	order := p.scenes
	at := func(i int) {
		t.Helper()
		p.run(1)
		if p.cur != i {
			t.Fatalf("shows %s, want %s", order[p.cur].Name(), order[i].Name())
		}
	}
	p.key(tcell.KeyRune, 'n')
	at(1)
	for range 3 { // faster than the fade
		p.key(tcell.KeyRune, ' ')
	}
	at(4)
	p.key(tcell.KeyRune, 'p')
	p.run(0.45) // in the middle of the fade-in
	p.key(tcell.KeyUp, 0)
	at(2)
	p.key(tcell.KeyRune, 'p')
	p.key(tcell.KeyRune, 'p')
	p.key(tcell.KeyRune, 'p')
	at(len(order) - 1)
	p.key(tcell.KeyRune, 't')
	p.is(order[p.cur].Name(), "ansi")
	p.key(tcell.KeyDown, 0)
	at(0)
	p.is(order[0].Name(), "ansi")
	p.key(tcell.KeyLeft, 0)
	p.is(order[0].Name(), scenes.ThemeFor(order[0].Name()))
	p.key(tcell.KeyRune, 'h')
	p.run(70)
	at(0)
	p.key(tcell.KeyRune, 'h')
	p.run(31)
	at(1)
	for _, quit := range []tcell.Key{tcell.KeyEscape, tcell.KeyCtrlC} {
		if !p.key(quit, 0) {
			t.Error("doesn't quit")
		}
	}
	if !p.key(tcell.KeyRune, 'q') {
		t.Error("q doesn't quit")
	}
}

func TestShowKeepsWhatThePlayerChose(t *testing.T) {
	p := showcase(t, func(c *config.Config) {
		c.Engine.Theme, c.Engine.ThemeSet = "nord", true
		c.Engine.Scenes = "rain, bonsai"
	})
	p.is("rain", "nord")
	p.run(31)
	p.is("bonsai", "nord")

	p = showcase(t, func(c *config.Config) { c.Engine.Scenes = "clock" })
	p.run(65)
	p.is("clock", scenes.ThemeFor("clock"))
	p.key(tcell.KeyRune, 'n')
	p.run(1)
	if p.scenes[p.cur].Name() == "clock" {
		t.Error("the keys don't lead on from a chosen scene")
	}
}

// Every scene survives any size, and a window that changes while it runs.
func TestAnySize(t *testing.T) {
	sizes := [][2]int{{1, 1}, {2, 40}, {200, 1}, {5, 3}, {9, 4}, {17, 9}, {80, 24}, {0, 0}, {140, 45}, {30, 5}}
	p := showcase(t, nil)
	for i := range p.scenes {
		p.cur, p.transition, p.held = i, transitionNone, true
		p.scenes[i].Init(p.w, p.h, p.theme)
		for _, size := range sizes {
			p.s.SetSize(size[0], size[1])
			p.handleEvent(tcell.NewEventResize(size[0], size[1]), p.s, &p.w, &p.h)
			p.run(1)
			p.scenes[i].Init(p.w, p.h, p.theme)
			p.run(1)
		}
	}
}
