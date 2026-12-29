// Package engine drives the drift render loop.
package engine

import (
	"fmt"
	"math/rand"
	"os"
	"os/exec"
	"os/signal"
	"slices"
	"sort"
	"strings"
	"syscall"
	"time"

	"github.com/gdamore/tcell/v2"
	"github.com/phlx0/drift/internal/config"
	"github.com/phlx0/drift/internal/scene"
	"github.com/phlx0/drift/internal/scenes"
)

// shiftScreen wraps tcell.Screen and translates every SetContent call by
// (ox, oy), discarding writes that land outside the physical screen bounds.
// All other Screen methods delegate to the underlying screen unchanged.
type shiftScreen struct {
	tcell.Screen
	ox, oy int
}

func (s *shiftScreen) SetContent(x, y int, main rune, comb []rune, style tcell.Style) {
	w, h := s.Size()
	nx, ny := x+s.ox, y+s.oy
	if nx >= 0 && nx < w && ny >= 0 && ny < h {
		s.Screen.SetContent(nx, ny, main, comb, style)
	}
}

// fadeScreen wraps tcell.Screen and darkens every RGB foreground color by
// alpha (0.0 = no change, 1.0 = fully black). Non-RGB colors pass through
// unchanged.
type fadeScreen struct {
	tcell.Screen
	alpha float64
}

func (f *fadeScreen) SetContent(x, y int, main rune, comb []rune, style tcell.Style) {
	if f.alpha >= 1.0 {
		return
	}
	if f.alpha > 0 {
		fg, _, _ := style.Decompose()
		if hex := fg.Hex(); hex >= 0 {
			t := 1.0 - f.alpha
			style = style.Foreground(tcell.NewRGBColor(
				int32(float64((hex>>16)&0xFF)*t),
				int32(float64((hex>>8)&0xFF)*t),
				int32(float64(hex&0xFF)*t),
			))
		}
	}
	f.Screen.SetContent(x, y, main, comb, style)
}

type ansiScreen struct {
	tcell.Screen
}

func (a *ansiScreen) SetContent(x, y int, main rune, comb []rune, style tcell.Style) {
	fg, _, _ := style.Decompose()
	if hex := fg.Hex(); hex >= 0 {
		idx := scene.ANSIIndex(scene.RGBColor{
			R: uint8(hex >> 16),
			G: uint8(hex >> 8),
			B: uint8(hex),
		})
		// Color 0 is usually visible, not the background, so near-black
		// cells (fade tails) are dropped instead of drawn in it.
		if idx == 0 {
			return
		}
		style = style.Foreground(tcell.PaletteColor(idx))
	}
	a.Screen.SetContent(x, y, main, comb, style)
}

// frameScreen collects a frame's cells and passes tcell only the ones that
// changed since the last frame. tcell compares a new cell with the cell's
// current content, not with what the terminal shows, so after a Fill every
// visible cell drawn again reads as changed and is sent again, every frame.
type frameScreen struct {
	tcell.Screen
	w, h  int
	next  []frameCell // the frame being drawn
	shown []frameCell // the frame last passed to tcell
	blank []frameCell // an empty frame, copied into next to start one
}

type frameCell struct {
	main  rune
	comb  []rune
	style tcell.Style
}

// begin starts a frame: every cell blank, as screen.Fill(' ') left it.
func (f *frameScreen) begin() {
	w, h := f.Size()
	if w != f.w || h != f.h {
		f.w, f.h = w, h
		f.next = make([]frameCell, w*h)
		f.shown = make([]frameCell, w*h)
		f.blank = make([]frameCell, w*h)
		for i := range f.shown {
			f.shown[i].main = -1 // matches no cell, so the first frame is sent whole
			f.blank[i] = frameCell{main: ' ', style: tcell.StyleDefault}
		}
	}
	copy(f.next, f.blank)
}

func (f *frameScreen) SetContent(x, y int, main rune, comb []rune, style tcell.Style) {
	if x >= 0 && x < f.w && y >= 0 && y < f.h {
		f.next[y*f.w+x] = frameCell{main, comb, style}
	}
}

// flush passes the cells that changed to tcell.
func (f *frameScreen) flush() {
	for i, c := range f.next {
		s := &f.shown[i]
		if c.main == s.main && c.style == s.style && slices.Equal(c.comb, s.comb) {
			continue
		}
		f.Screen.SetContent(i%f.w, i/f.w, c.main, c.comb, c.style)
		*s = c
	}
}

type transitionPhase int

const (
	transitionNone    transitionPhase = iota
	transitionFadeOut                 // current scene dims to black
	transitionFadeIn                  // new scene brightens from black
)

const (
	// autoTheme is the first of the showcase's themes: each scene in its own.
	autoTheme = "auto"

	hudStart = 6.0 // seconds that the keys show at the start
	hudKey   = 3.0 // and after a key
	keysHint = "n next   p previous   t theme   h hold   q quit"
)

type Engine struct {
	cfg config.Config

	screen     tcell.Screen
	frame      frameScreen
	scenes     []scene.Scene
	cur        int // index into scenes
	theme      scene.Theme
	sceneAge   float64 // seconds the current scene has been displayed
	shiftTimer float64 // seconds since last pixel shift
	shiftOX    int     // current x offset for OLED pixel shift
	shiftOY    int     // current y offset for OLED pixel shift

	themeNames []string // sorted theme names, after autoTheme
	themeIdx   int      // index into themeNames
	held       bool     // showcase: stay on this scene
	logTimer   float64  // seconds since the last state in the session log
	hudTimer   float64  // seconds remaining to show the HUD overlay

	allThemes map[string]scene.Theme // built-in + custom, resolved once at startup

	transition     transitionPhase
	transitionT    float64 // elapsed time in current phase
	transitionNext int     // scene index to switch to at fade-out completion
}

func New(cfg config.Config) *Engine {
	return &Engine{cfg: cfg}
}

// Run initialises the terminal and blocks until exit.
// In normal mode any keypress or click exits.
// In showcase mode the scenes follow one another too, and keys steer the show.
// The terminal is fully restored on return regardless of how Run exits.
func (e *Engine) Run() error {
	if e.cfg.Engine.HideTmuxStatus && os.Getenv("TMUX") != "" {
		if err := exec.Command("tmux", "set", "status", "off").Run(); err == nil {
			defer func() { _ = exec.Command("tmux", "set", "status", "on").Run() }()
		}
	}

	screen, err := tcell.NewScreen()
	if err != nil {
		return fmt.Errorf("create screen: %w", err)
	}
	if err := screen.Init(); err != nil {
		return fmt.Errorf("init screen: %w", err)
	}
	defer screen.Fini()

	// A window that closes, or a kill, gives the terminal back like q does.
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
	defer signal.Stop(signals)

	screen.SetStyle(tcell.StyleDefault)
	screen.Clear()
	screen.HideCursor()
	// Mouse reporting is only enabled when clicks should quit drift. Left off,
	// the terminal never forwards clicks, so click-to-focus and text selection
	// keep working while drift runs.
	if e.cfg.Engine.ExitOnMouse {
		screen.EnableMouse(tcell.MouseButtonEvents)
	}

	e.screen = screen
	e.allThemes = e.cfg.AllThemes()

	t, ok := e.allThemes[e.cfg.Engine.Theme]
	if !ok {
		t = scene.Themes["cosmic"]
	}
	e.theme = t

	if e.cfg.Engine.Showcase {
		e.setupShowcase()
	} else {
		e.scenes = e.buildScenes()
		if e.cfg.Engine.Shuffle {
			rand.Shuffle(len(e.scenes), func(i, j int) {
				e.scenes[i], e.scenes[j] = e.scenes[j], e.scenes[i]
			})
		}
	}

	if len(e.scenes) == 0 {
		return fmt.Errorf("no scenes available")
	}

	w, h := size(screen)
	e.scenes[e.cur].Init(w, h, e.theme)
	session.Info("start", "cols", w, "rows", h, "colors", screen.Colors(), "term", os.Getenv("TERM"),
		"showcase", e.cfg.Engine.Showcase, "scenes", len(e.scenes), "scene", e.scenes[e.cur].Name(), "theme", e.theme.Name)

	// PollEvent blocks, so it runs in its own goroutine and sends into a channel.
	events := make(chan tcell.Event, 16)
	stopPump := make(chan struct{})
	go func() {
		for {
			ev := screen.PollEvent()
			if ev == nil {
				return
			}
			select {
			case events <- ev:
			case <-stopPump:
				return
			}
		}
	}()
	defer close(stopPump)

	fps := e.cfg.Engine.FPS
	if fps <= 0 {
		fps = 30
	}
	ticker := time.NewTicker(time.Duration(int64(time.Second) / int64(fps)))
	defer ticker.Stop()

	lastTick := time.Now()

	for {
		select {
		case sig := <-signals:
			session.Info("quit", "signal", sig.String())
			return nil
		case ev := <-events:
			if done := e.handleEvent(ev, screen, &w, &h); done {
				session.Info("quit")
				return nil
			}
		case now := <-ticker.C:
			dt := now.Sub(lastTick).Seconds()
			lastTick = now
			e.handleTick(dt, screen, &w, &h)
		}
	}
}

// size is the size of the screen, never less than one cell: scenes pick random
// places in it.
func size(screen tcell.Screen) (w, h int) {
	w, h = screen.Size()
	return max(w, 1), max(h, 1)
}

// setupShowcase prepares the show: all scenes in the show's order, or the ones
// named in the configuration. A single scene is where the show starts and stays;
// the keys still lead to the others.
func (e *Engine) setupShowcase() {
	e.scenes = e.buildScenes()
	if spec := e.cfg.Engine.Scenes; len(e.scenes) == 1 && spec != "all" {
		first := e.scenes[0].Name()
		e.scenes = scenes.Show(e.cfg.Scene)
		e.cur = slices.IndexFunc(e.scenes, func(s scene.Scene) bool { return s.Name() == first })
		e.held = true
	}
	e.themeNames = make([]string, 0, len(e.allThemes)+1)
	for k := range e.allThemes {
		e.themeNames = append(e.themeNames, k)
	}
	sort.Strings(e.themeNames)
	e.themeNames = append([]string{autoTheme}, e.themeNames...)
	if e.cfg.Engine.ThemeSet {
		e.themeIdx = max(slices.Index(e.themeNames, e.cfg.Engine.Theme), 0)
	}
	e.theme = e.showTheme()
	e.hudTimer = hudStart
}

// showTheme is the theme of the current scene in the showcase.
func (e *Engine) showTheme() scene.Theme {
	name := e.themeNames[e.themeIdx]
	if e.themeIdx == 0 {
		name = scenes.ThemeFor(e.scenes[e.cur].Name())
	}
	return e.allThemes[name]
}

// handleEvent returns true if drift should exit.
func (e *Engine) handleEvent(ev tcell.Event, screen tcell.Screen, w, h *int) bool {
	if e.cfg.Engine.Showcase {
		return e.handleShowcaseEvent(ev, screen, w, h)
	}
	switch ev.(type) {
	case *tcell.EventKey, *tcell.EventMouse:
		return true
	case *tcell.EventResize:
		*w, *h = size(screen)
		session.Info("resize", "cols", *w, "rows", *h)
		e.scenes[e.cur].Resize(*w, *h)
		screen.Sync()
	}
	return false
}

func (e *Engine) handleShowcaseEvent(ev tcell.Event, screen tcell.Screen, w, h *int) bool {
	switch ev := ev.(type) {
	case *tcell.EventKey:
		session.Debug("key", "name", ev.Name())
		switch ev.Key() {
		case tcell.KeyEscape, tcell.KeyCtrlC:
			return true
		case tcell.KeyUp:
			e.prevScene(*w, *h)
			e.hudTimer = hudKey
		case tcell.KeyDown, tcell.KeyEnter:
			e.nextScene(*w, *h)
			e.hudTimer = hudKey
		case tcell.KeyLeft:
			e.prevTheme(*w, *h)
			e.hudTimer = hudKey
		case tcell.KeyRight:
			e.nextTheme(*w, *h)
			e.hudTimer = hudKey
		default:
			switch ev.Rune() {
			case 'q', 'Q':
				return true
			case 'w', 'W', 'p', 'P':
				e.prevScene(*w, *h)
				e.hudTimer = hudKey
			case 's', 'S', 'n', 'N', ' ':
				e.nextScene(*w, *h)
				e.hudTimer = hudKey
			case 'a', 'A':
				e.prevTheme(*w, *h)
				e.hudTimer = hudKey
			case 'd', 'D', 't', 'T':
				e.nextTheme(*w, *h)
				e.hudTimer = hudKey
			case 'h', 'H':
				e.held = !e.held
				e.sceneAge = 0
				e.hudTimer = hudKey
			}
		}
	case *tcell.EventResize:
		*w, *h = size(screen)
		session.Info("resize", "cols", *w, "rows", *h)
		e.scenes[e.cur].Resize(*w, *h)
		screen.Sync()
	}
	return false
}

func (e *Engine) nextScene(w, h int) {
	e.beginTransition((e.target()+1)%len(e.scenes), w, h)
}

func (e *Engine) prevScene(w, h int) {
	e.beginTransition((e.target()-1+len(e.scenes))%len(e.scenes), w, h)
}

// target is the scene on its way in, or the current one.
func (e *Engine) target() int {
	if e.transition == transitionFadeOut {
		return e.transitionNext
	}
	return e.cur
}

// beginTransition starts a fade-out toward next, or switches instantly when
// fade_seconds = 0. While a fade-out runs it only changes where that leads.
func (e *Engine) beginTransition(next, w, h int) {
	e.sceneAge = 0
	if e.cfg.Engine.FadeSeconds <= 0 {
		e.enter(next, w, h)
		return
	}
	e.transitionNext = next
	switch e.transition {
	case transitionNone:
		e.transitionT = 0
	case transitionFadeIn: // turn round at the same brightness
		e.transitionT = e.cfg.Engine.FadeSeconds - e.transitionT
	}
	e.transition = transitionFadeOut
}

// enter makes a scene the current one.
func (e *Engine) enter(next, w, h int) {
	e.cur = next
	e.sceneAge = 0
	if e.cfg.Engine.Showcase {
		e.theme = e.showTheme()
	}
	e.scenes[e.cur].Init(w, h, e.theme)
	session.Info("scene", "name", e.scenes[e.cur].Name(), "theme", e.theme.Name)
}

func (e *Engine) nextTheme(w, h int) {
	e.themeIdx = (e.themeIdx + 1) % len(e.themeNames)
	e.changeTheme(w, h)
}

func (e *Engine) prevTheme(w, h int) {
	e.themeIdx = (e.themeIdx - 1 + len(e.themeNames)) % len(e.themeNames)
	e.changeTheme(w, h)
}

func (e *Engine) changeTheme(w, h int) {
	e.theme = e.showTheme()
	e.scenes[e.cur].Init(w, h, e.theme)
	session.Info("theme", "name", e.theme.Name, "auto", e.themeIdx == 0)
}

func (e *Engine) drawHUD(screen tcell.Screen, w, h int) {
	if h < 2 {
		return
	}

	theme := e.themeNames[e.themeIdx]
	if e.themeIdx == 0 {
		theme = fmt.Sprintf("%s (%s)", autoTheme, scenes.ThemeFor(e.scenes[e.target()].Name()))
	}
	hint := []rune("  " + keysHint)
	status := []rune(fmt.Sprintf("  %-14s theme: %s", e.scenes[e.target()].Name(), theme))
	if e.held {
		status = append(status, []rune("   held")...)
	}

	bgDark := tcell.NewRGBColor(15, 15, 20)
	statusStyle := tcell.StyleDefault.
		Foreground(e.theme.Bright.Tcell()).
		Background(bgDark)
	hintStyle := tcell.StyleDefault.
		Foreground(tcell.NewRGBColor(150, 150, 170)).
		Background(bgDark)

	for x := range w {
		screen.SetContent(x, h-2, ' ', nil, hintStyle)
		screen.SetContent(x, h-1, ' ', nil, statusStyle)
	}
	for i, ch := range hint {
		if i >= w {
			break
		}
		screen.SetContent(i, h-2, ch, nil, hintStyle)
	}
	for i, ch := range status {
		if i >= w {
			break
		}
		screen.SetContent(i, h-1, ch, nil, statusStyle)
	}
}

func (e *Engine) handleTick(dt float64, screen tcell.Screen, w, h *int) {
	// Cap dt to prevent large jumps after sleep/wake.
	if dt > 0.1 {
		dt = 0.1
	}

	if e.cfg.Engine.OLEDShift {
		e.shiftTimer += dt
		if e.shiftTimer >= 10.0 {
			e.shiftTimer -= 10.0
			e.shiftOX = (e.shiftOX + 1) % 3
			if e.shiftOX == 0 {
				e.shiftOY = (e.shiftOY + 1) % 3
			}
		}
	} else {
		e.shiftOX, e.shiftOY = 0, 0
	}

	if e.transition != transitionNone {
		e.transitionT += dt
		dur := e.cfg.Engine.FadeSeconds
		switch e.transition {
		case transitionFadeOut:
			if e.transitionT >= dur {
				*w, *h = size(screen)
				e.enter(e.transitionNext, *w, *h)
				e.transitionT = 0
				e.transition = transitionFadeIn
			}
		case transitionFadeIn:
			if e.transitionT >= dur {
				e.transitionT = 0
				e.transition = transitionNone
			}
		}
	}

	cur := e.scenes[e.cur]
	cur.Update(dt)

	e.frame.Screen = screen
	e.frame.begin()
	shifted := &shiftScreen{Screen: &e.frame, ox: e.shiftOX, oy: e.shiftOY}
	var drawTarget tcell.Screen = shifted
	// Snap inside the fade so fading interpolates in RGB before quantising.
	if e.theme.ANSI {
		drawTarget = &ansiScreen{Screen: drawTarget}
	}
	if alpha := e.fadeAlpha(); alpha > 0 {
		drawTarget = &fadeScreen{Screen: drawTarget, alpha: alpha}
	}
	cur.Draw(drawTarget)

	if e.cfg.Engine.Showcase {
		if e.hudTimer > 0 {
			e.hudTimer -= dt
			e.drawHUD(&e.frame, *w, *h)
		}
	}

	e.frame.flush()
	screen.Show()

	e.logTimer += dt
	if e.logTimer >= 1 {
		e.logTimer = 0
		session.Debug("state", "scene", cur.Name(), "theme", e.theme.Name, "age", int(e.sceneAge), "held", e.held)
	}

	if !e.held && e.cfg.Engine.CycleSeconds > 0 && len(e.scenes) > 1 {
		e.sceneAge += dt
		if e.sceneAge >= e.cfg.Engine.CycleSeconds && e.transition == transitionNone {
			e.nextScene(*w, *h)
		}
	}
}

// fadeAlpha returns the fade overlay opacity, 0 = visible, 1 = black.
func (e *Engine) fadeAlpha() float64 {
	dur := e.cfg.Engine.FadeSeconds
	if dur <= 0 {
		return 0
	}
	switch e.transition {
	case transitionFadeOut:
		return e.transitionT / dur
	case transitionFadeIn:
		return 1.0 - e.transitionT/dur
	}
	return 0
}

func (e *Engine) buildScenes() []scene.Scene {
	spec := strings.TrimSpace(e.cfg.Engine.Scenes)
	if spec == "" || spec == "all" {
		if e.cfg.Engine.Showcase {
			return scenes.Show(e.cfg.Scene)
		}
		return scenes.All(e.cfg.Scene)
	}

	var result []scene.Scene
	for _, name := range strings.Split(spec, ",") {
		name = strings.ToLower(strings.TrimSpace(name))
		if s := scenes.ByName(name, e.cfg.Scene); s != nil {
			result = append(result, s)
		} else {
			fmt.Fprintf(os.Stderr, "drift: unknown scene %q (ignored), run 'drift list scenes' to see available scenes\n", name)
		}
	}
	if len(result) == 0 {
		return scenes.All(e.cfg.Scene)
	}
	return result
}
