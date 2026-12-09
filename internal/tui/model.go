// Package tui shows a stats.Report as full-screen animated stories, like the
// ones on Instagram: ←/→ or space to move, a progress bar on top, q to quit.
// It only reads the Report; it never touches git.
package tui

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image/color"
	"os"
	"path/filepath"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/harmonica"

	"github.com/PedrocheP/gitstories/internal/card"
	"github.com/PedrocheP/gitstories/internal/fx"
	"github.com/PedrocheP/gitstories/internal/i18n"
	"github.com/PedrocheP/gitstories/internal/stats"
)

// Smallest terminal the stories are laid out for; below it a message asks
// for a bigger window instead of drawing a broken screen.
const (
	MinWidth  = 60
	MinHeight = 20
)

// Living backgrounds, shimmer and transitions need at least this much room
// (and 256 colours); below it the stories keep their plain look.
const (
	FXMinWidth  = 80
	FXMinHeight = 24
)

const (
	fps             = 60  // while a story or a transition animates
	ambientFPS      = 30  // while only the background moves
	maxContentWidth = 110 // wider lines are hard to read, even on huge screens
	// DefaultAutoplayEvery is how long each story stays up with --autoplay.
	DefaultAutoplayEvery = 5 * time.Second
)

// Motion is how much moves on screen.
type Motion int

const (
	// MotionFull: stories animate, backgrounds live, stories slide in.
	MotionFull Motion = iota
	// MotionReduced: stories still settle with their counters, but no
	// background moves and there are no transitions.
	MotionReduced
	// MotionOff: nothing moves; every story shows its final frame at once
	// (--no-motion, GITSTORIES_NO_MOTION, NO_MOTION).
	MotionOff
)

// Options change how the stories are shown. The zero value is valid.
type Options struct {
	Root          string        // the scanned folder, as the user should read it ("~/Projects")
	Autoplay      bool          // advance by itself and quit after the last story
	AutoplayEvery time.Duration // 0 = DefaultAutoplayEvery
	Motion        Motion        // zero = MotionFull
	Static        bool          // same as Motion: MotionOff (kept for older callers)
	Theme         *Theme        // nil = ANSI theme
	SaveDir       string        // where "S" writes the SVG card; "" = the current folder

	// LightTheme, if set, is used instead of Theme while the terminal's
	// background is light (it is asked at start; see PickTheme). The first
	// frame waits up to themeWait for the answer, so a light terminal
	// never flashes the dark theme. nil = always Theme.
	LightTheme *Theme
}

// themeWait is how long the first frame waits for the terminal to say its
// background colour when the theme depends on it. Terminals answer in a
// few milliseconds; one that never answers keeps the dark theme.
const themeWait = 150 * time.Millisecond

// Model is the Bubble Tea model of the stories.
type Model struct {
	r       stats.Report
	opt     Options
	lang    i18n.Text
	txt     i18n.Stories
	th      Theme
	stories []story

	idx  int
	w, h int

	spring   harmonica.Spring
	pos, vel float64 // animation progress of the current story and its speed
	gen      int     // bumps on every story change, so stale ticks are ignored
	ticking  bool
	started  time.Time // first frame of the current story (autoplay timer)
	elapsed  time.Duration
	quitting bool

	saved   string // the card file written by "S" on the summary, "" if none
	saveErr error

	// The ambient clock: seconds of animation since start. Unlike pos it
	// keeps running after a story settles, so backgrounds keep moving.
	clock  float64
	lastAt time.Time // when the last frame came; zero = the next frame adds nothing

	prof   fx.Profile  // the terminal's colours (tea.ColorProfileMsg)
	termBg color.Color // the terminal's background (tea.BackgroundColorMsg), nil until it says
	trans  transition
	hold   holdCache // the settled screen of an animating story with a scene

	// themeSet says the theme is decided: there is no LightTheme, the
	// terminal said its background, or themeWait ran out (counted from
	// waitFrom, the first frame). Until then nothing is drawn or animated.
	themeSet bool
	waitFrom time.Time
}

// transition is the move from one story to the next, while it plays.
type transition struct {
	active  bool
	from    string     // the screen that was up when the user moved, frozen
	frozen  *fx.Frozen // its story area, cut into cells once (read only)
	dir     fx.Direction
	elapsed float64 // seconds
	link    fx.Link // its shape and length (see linkFor)
}

// frameMsg drives animations and the autoplay timer.
type frameMsg struct {
	gen int
	at  time.Time
}

// New builds the stories for r.
func New(r stats.Report, opt Options) Model {
	if opt.AutoplayEvery <= 0 {
		opt.AutoplayEvery = DefaultAutoplayEvery
	}
	if opt.Static {
		opt.Motion = MotionOff
	}
	th := ANSITheme()
	if opt.Theme != nil {
		th = *opt.Theme
	}
	m := Model{
		r:      r,
		opt:    opt,
		lang:   i18n.EN,
		txt:    i18n.EN.Stories,
		th:     th,
		spring: harmonica.NewSpring(harmonica.FPS(fps), 6.0, 1.0), // critically damped: counters never overshoot

		themeSet: opt.LightTheme == nil,
	}
	m.stories = buildStories(&m.r)
	m.enter(0)
	return m
}

// Run shows the stories until the user quits or ctx is cancelled.
func Run(ctx context.Context, r stats.Report, opt Options) error {
	_, err := tea.NewProgram(New(r, opt), tea.WithContext(ctx)).Run()
	if errors.Is(err, tea.ErrInterrupted) || (errors.Is(err, tea.ErrProgramKilled) && ctx.Err() != nil) {
		return nil // Ctrl-C / SIGINT is a normal way out
	}
	return err
}

// Index is the current story (0-based); Len is how many there are.
func (m Model) Index() int { return m.idx }
func (m Model) Len() int   { return len(m.stories) }

func (m *Model) enter(i int) {
	m.idx = i
	m.gen++
	m.vel = 0
	m.pos = 0
	if m.opt.Motion == MotionOff {
		m.pos = 1
	}
	m.started = time.Time{}
	m.elapsed = 0
	m.ticking = false
	m.lastAt = time.Time{}
	m.trans = transition{}
	m.saved, m.saveErr = "", nil
}

// saveCard writes the SVG card, like `gitstories card` does by default: no
// repo names, no emails. The result is shown on the summary.
func (m *Model) saveCard() {
	m.saved, m.saveErr = "", nil
	var buf bytes.Buffer
	if err := card.Render(&buf, m.r, card.Options{}); err != nil {
		m.saveErr = err
		return
	}
	path := filepath.Join(m.opt.SaveDir, cardFile(m.r.Year))
	if err := os.WriteFile(path, buf.Bytes(), 0o644); err != nil {
		m.saveErr = err
		return
	}
	m.saved = path
}

// fxOn says whether living backgrounds, shimmer and transitions may run:
// full motion, and a terminal of at least FXMinWidth×FXMinHeight with 256
// colours or more. Otherwise the stories keep their plain look.
func (m Model) fxOn() bool {
	return m.opt.Motion == MotionFull && m.w >= FXMinWidth && m.h >= FXMinHeight && m.prof.Rich()
}

// base is the colour backgrounds fade into: the theme's, else the
// terminal's; nil when neither is known (then no background is drawn).
func (m Model) base() color.Color {
	if m.th.Background != nil {
		return m.th.Background
	}
	return m.termBg
}

// frameEvery is how often a frame is needed: fast while a story or a
// transition animates, slower while only its background moves (or the
// autoplay bar fills), never when nothing moves.
func (m Model) frameEvery() time.Duration {
	switch {
	case !m.themeSet || m.pos < 1 || m.trans.active:
		return time.Second / fps
	case m.opt.Autoplay || (m.fxOn() && m.stories[m.idx].live) || m.sceneFor(m.idx) != nil:
		return time.Second / ambientFPS
	}
	return 0
}

// tick asks for the next frame, unless one is already on its way or
// nothing moves.
func (m *Model) tick() tea.Cmd {
	every := m.frameEvery()
	if m.ticking || every == 0 {
		return nil
	}
	m.ticking = true
	gen := m.gen
	return tea.Tick(every, func(t time.Time) tea.Msg { return frameMsg{gen: gen, at: t} })
}

// Init asks the terminal for its background colour when the theme does not
// say (backgrounds need it) or depends on it (LightTheme). Frames start
// with the first WindowSizeMsg, which Bubble Tea always sends: Init cannot
// record that a frame is on its way, and two frame loops would run the
// clock twice as fast.
func (m Model) Init() tea.Cmd {
	if m.opt.LightTheme != nil || (m.opt.Motion == MotionFull && m.th.Background == nil) {
		return tea.RequestBackgroundColor
	}
	return nil
}

// followBackground picks Theme or LightTheme for the terminal's background
// bg. A change of theme is seamless: the story, its progress and the clock
// go on; only the settled screen kept for the scene's card is redrawn.
func (m *Model) followBackground(bg color.Color) {
	if m.opt.LightTheme == nil {
		return
	}
	m.themeSet = true
	th := ANSITheme()
	if m.opt.Theme != nil {
		th = *m.opt.Theme
	}
	if isLight(bg) {
		th = *m.opt.LightTheme
	}
	if th.Name != m.th.Name {
		m.th = th
		m.hold = holdCache{}
		m.trans = transition{} // its frozen screen has the old colours
	}
}

// waiting says whether the first frame still waits for the terminal's
// background colour (see Options.LightTheme); at says when it is now.
func (m *Model) waiting(at time.Time) bool {
	if m.themeSet {
		return false
	}
	if m.waitFrom.IsZero() {
		m.waitFrom = at
	}
	if at.Sub(m.waitFrom) >= themeWait {
		m.themeSet = true // no answer: keep the theme we have
		return false
	}
	return true
}

// Update handles keys, resizes and animation frames.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	nm, cmd := m.update(msg)
	if mm, ok := nm.(Model); ok {
		return mm.withHold(), cmd
	}
	return nm, cmd
}

// holdCache is the settled screen of the current story, kept while it
// animates (its text's card is drawn from it; see Model.stage).
type holdCache struct {
	gen, w, h int
	s         string
}

// withHold fills the hold cache when the current story has a scene and is
// still animating, once per story entry and size; else empties it.
func (m Model) withHold() Model {
	if m.pos >= 1 || m.sceneFor(m.idx) == nil {
		m.hold = holdCache{}
		return m
	}
	if m.hold.gen != m.gen || m.hold.w != m.w || m.hold.h != m.h || m.hold.s == "" {
		s, _ := m.layout(m.stories[m.idx], m.canvasFor(m.idx, 1))
		m.hold = holdCache{gen: m.gen, w: m.w, h: m.h, s: s}
	}
	return m
}

func (m Model) update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.w, m.h = msg.Width, msg.Height
		return m, m.tick()

	case tea.ColorProfileMsg:
		m.prof = fx.FromColorProfile(msg.Profile)
		return m, m.tick()

	case tea.BackgroundColorMsg:
		m.termBg = msg.Color
		m.followBackground(msg.Color)
		return m, m.tick()

	case tea.KeyPressMsg:
		// Any key during a transition jumps to its end first.
		m.trans = transition{}
		switch msg.String() {
		case "q", "esc", "ctrl+c":
			m.quitting = true
			return m, tea.Quit
		case "right", "l", "space", "enter", "n":
			return m.goTo(m.idx + 1)
		case "left", "h", "p", "backspace":
			return m.goTo(m.idx - 1)
		case "s", "S":
			if m.stories[m.idx].id == "summary" {
				m.saveCard()
			}
			return m, nil
		}
		return m, nil

	case frameMsg:
		if msg.gen != m.gen {
			return m, nil // a tick from a story we already left
		}
		m.ticking = false
		if m.waiting(msg.at) {
			return m, m.tick() // nothing moves until the theme is known
		}
		if !m.lastAt.IsZero() {
			// A late or bunched frame never jumps the animation by much.
			dt := min(max(msg.at.Sub(m.lastAt).Seconds(), 0), 0.1)
			m.clock += dt
			if m.trans.active {
				m.trans.elapsed += dt
				if m.trans.elapsed >= m.trans.link.Duration() {
					m.trans = transition{}
				}
			}
		}
		m.lastAt = msg.at
		if m.started.IsZero() {
			m.started = msg.at
		}
		m.elapsed = msg.at.Sub(m.started)
		if m.pos < 1 {
			m.pos, m.vel = m.spring.Update(m.pos, m.vel, 1)
			if 1-m.pos < 0.002 && m.vel < 0.01 {
				m.pos, m.vel = 1, 0
			}
		}
		if m.opt.Autoplay && m.elapsed >= m.opt.AutoplayEvery {
			if m.idx == len(m.stories)-1 {
				m.quitting = true
				return m, tea.Quit
			}
			return m.goTo(m.idx + 1)
		}
		return m, m.tick()
	}
	return m, nil
}

func (m Model) goTo(i int) (tea.Model, tea.Cmd) {
	if i < 0 || i >= len(m.stories) || i == m.idx {
		return m, nil
	}
	if !m.fxOn() {
		m.enter(i)
		return m, m.tick()
	}
	dir := fx.Forward
	if i < m.idx {
		dir = fx.Back
	}
	m.trans = transition{}
	from := m.Render()
	cf := m.canvasFor(m.idx, m.pos)
	link := m.linkFor(m.idx, i, cf, m.canvasFor(i, 1))
	// The story area of the outgoing screen, cut into cells once.
	var frozen *fx.Frozen
	if lines := strings.Split(from, "\n"); len(lines) == m.h && m.h > 2 {
		frozen = fx.Freeze(strings.Join(lines[1:m.h-1], "\n"), m.w, m.h-2)
	}
	m.enter(i)
	m.trans = transition{active: true, from: from, frozen: frozen, dir: dir, link: link}
	return m, m.tick()
}

// View draws the whole screen.
func (m Model) View() tea.View {
	v := tea.NewView("")
	v.AltScreen = true
	v.WindowTitle = "gitstories"
	if !m.quitting {
		v.SetContent(m.shown())
	}
	return v
}

// shown is what View shows: the screen, with the theme's colours on every
// cell when the theme owns the screen (Theme.Fill); nothing while the
// theme waits for the terminal's background colour.
func (m Model) shown() string {
	if !m.themeSet {
		return ""
	}
	s := m.Render()
	if m.th.Fill && m.w > 0 && m.h > 0 {
		s = fx.Fill(s, m.w, m.h, m.th.Text, m.th.Background)
	}
	return s
}

// Render is the current screen as text with ANSI styles, exactly w×h.
func (m Model) Render() string {
	w, h := m.w, m.h
	if w <= 0 || h <= 0 {
		return ""
	}
	if w < MinWidth || h < MinHeight {
		msg := fmt.Sprintf(m.txt.TooSmall, MinWidth, MinHeight, w, h)
		return fit(lipgloss.Place(w, h, lipgloss.Center, lipgloss.Center, center(w, msg)), w, h)
	}

	screen := m.screen()
	if m.trans.active && m.fxOn() {
		screen = m.transitionFrame(screen)
	}
	return screen
}

// transitionFrame plays the transition on the story area only: the
// progress bar and the footer already show where you are going.
func (m Model) transitionFrame(to string) string {
	w, h := m.w, m.h
	p := m.trans.elapsed / m.trans.link.Duration()
	dst := strings.Split(to, "\n")
	if m.trans.frozen == nil || len(dst) != h {
		return to // resized mid-way: just show where we are going
	}
	mid := m.trans.link.PlayFrozen(m.trans.frozen, strings.Join(dst[1:h-1], "\n"), w, h-2, p, m.trans.dir)
	return dst[0] + "\n" + mid + "\n" + dst[h-1]
}

// canvasFor is what story i needs to draw itself at progress t, now.
func (m Model) canvasFor(i int, t float64) canvas {
	c := canvas{
		r:    &m.r,
		opt:  &m.opt,
		txt:  &m.txt,
		lang: &m.lang,
		th:   m.th,
		t:    t,
		w:    min(m.w-4, maxContentWidth),
		h:    m.h - 3,

		saved:   m.saved,
		saveErr: m.saveErr,

		effects: m.fxOn(),
		prof:    m.prof,
		clock:   m.clock,
		seed:    storySeed(m.stories[i].id),
	}
	if m.scenesOn() {
		c.pal = m.th.Palette
	}
	return c
}

// screen is the current story with its progress bar, footer and (when
// effects are on) its scene or living background.
func (m Model) screen() string {
	st := m.stories[m.idx]
	c := m.canvasFor(m.idx, m.pos)
	out, body := m.layout(st, c)
	w, h := m.w, m.h
	if sc := m.sceneFor(m.idx); sc != nil {
		hold := ""
		if m.pos < 1 {
			hold = m.withHold().hold.s // cached by Update; computed here otherwise
		}
		return m.stage(sc, c, out, hold)
	}
	if base := m.base(); c.effects && st.background != nil && base != nil {
		l := fx.NewLayer(w, h)
		st.background(c, l)
		// What must stay readable: the progress bar, the story, the footer
		// (both chrome rows whole: a digit beside "q quit" would read as a key).
		focus := []fx.Rect{{X: 0, Y: 0, W: w, H: 1}, fx.Bounds(body).Offset(0, 2), {X: 0, Y: h - 1, W: w, H: 1}}
		out = fx.Compose(out, l, fx.Attention{Base: base, Focus: focus})
	}
	return out
}

// layout is the plain screen of story st drawn with c: progress bar,
// blank line, the story centred, footer; exactly w×h. body is the story
// area alone.
func (m Model) layout(st story, c canvas) (out, body string) {
	w, h := m.w, m.h
	bodyH := h - 3
	body = st.render(c)
	body = lipgloss.Place(w, bodyH, lipgloss.Center, lipgloss.Center, clip(body, c.w, bodyH))

	help := m.txt.KeysHelp
	switch {
	case m.opt.Autoplay:
		help = m.txt.AutoplayHelp
	case m.idx == len(m.stories)-1:
		help = m.txt.KeysHelpLast
	}
	footer := fmt.Sprintf("%d/%d   %s", m.idx+1, len(m.stories), help)
	footer = lipgloss.PlaceHorizontal(w, lipgloss.Center, fg(m.th.Muted).Render(footer))

	return fit(strings.Join([]string{m.progressBar(w), "", body, footer}, "\n"), w, h), body
}

// storySeed gives each story its own, fixed background pattern.
func storySeed(id string) uint64 {
	h := uint64(14695981039346656037) // FNV-1a
	for i := range len(id) {
		h = (h ^ uint64(id[i])) * 1099511628211
	}
	return h
}

// progressBar is one segment per story: seen ones full, the current one full
// (or filling up with --autoplay), the rest dim.
func (m Model) progressBar(w int) string {
	n := len(m.stories)
	inner := w - 2
	segW := (inner - (n - 1)) / n
	if segW < 1 {
		return " " + fmt.Sprintf("%d/%d", m.idx+1, n)
	}
	on, off := fg(m.th.Accent), fg(m.th.Muted)
	var b strings.Builder
	b.WriteByte(' ')
	for i := range n {
		if i > 0 {
			b.WriteByte(' ')
		}
		filled := m.filled(i, segW)
		b.WriteString(on.Render(strings.Repeat("━", filled)))
		b.WriteString(off.Render(strings.Repeat("━", segW-filled)))
	}
	return b.String()
}

// filled is how many of segment i's segW cells are lit.
func (m Model) filled(i, segW int) int {
	switch {
	case i < m.idx:
		return segW
	case i > m.idx:
		return 0
	case m.opt.Autoplay:
		return min(segW, int(float64(segW)*float64(m.elapsed)/float64(m.opt.AutoplayEvery)))
	default:
		return segW
	}
}
