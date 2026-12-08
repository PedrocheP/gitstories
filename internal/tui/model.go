// Package tui shows a stats.Report as full-screen animated stories, like the
// ones on Instagram: ←/→ or space to move, a progress bar on top, q to quit.
// It only reads the Report; it never touches git.
package tui

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/harmonica"

	"github.com/PedrocheP/gitstories/internal/card"
	"github.com/PedrocheP/gitstories/internal/i18n"
	"github.com/PedrocheP/gitstories/internal/stats"
)

// Smallest terminal the stories are laid out for; below it a message asks
// for a bigger window instead of drawing a broken screen.
const (
	MinWidth  = 60
	MinHeight = 20
)

const (
	fps             = 60
	maxContentWidth = 110 // wider lines are hard to read, even on huge screens
	// DefaultAutoplayEvery is how long each story stays up with --autoplay.
	DefaultAutoplayEvery = 5 * time.Second
)

// Options change how the stories are shown. The zero value is valid.
type Options struct {
	Root          string        // the scanned folder, as the user should read it ("~/Projects")
	Autoplay      bool          // advance by itself and quit after the last story
	AutoplayEvery time.Duration // 0 = DefaultAutoplayEvery
	Static        bool          // no animation: every story shows its final frame
	Theme         *Theme        // nil = ANSI theme
	SaveDir       string        // where "S" writes the SVG card; "" = the current folder
}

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
	if m.opt.Static {
		m.pos = 1
	}
	m.started = time.Time{}
	m.elapsed = 0
	m.ticking = false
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

// needsFrames says whether anything on screen still moves.
func (m Model) needsFrames() bool {
	return m.opt.Autoplay || m.pos < 1
}

func (m *Model) tick() tea.Cmd {
	if m.ticking || !m.needsFrames() {
		return nil
	}
	m.ticking = true
	gen := m.gen
	return tea.Tick(time.Second/fps, func(t time.Time) tea.Msg { return frameMsg{gen: gen, at: t} })
}

// Init starts the first story.
func (m Model) Init() tea.Cmd {
	return m.tick()
}

// Update handles keys, resizes and animation frames.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.w, m.h = msg.Width, msg.Height
		return m, nil

	case tea.KeyPressMsg:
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
	m.enter(i)
	return m, m.tick()
}

// View draws the whole screen.
func (m Model) View() tea.View {
	v := tea.NewView("")
	v.AltScreen = true
	v.WindowTitle = "gitstories"
	if !m.quitting {
		v.SetContent(m.Render())
	}
	return v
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

	// Layout: progress bar, blank line, story, footer.
	bodyH := h - 3
	c := canvas{
		r:    &m.r,
		opt:  &m.opt,
		txt:  &m.txt,
		lang: &m.lang,
		th:   m.th,
		t:    m.pos,
		w:    min(w-4, maxContentWidth),
		h:    bodyH,

		saved:   m.saved,
		saveErr: m.saveErr,
	}
	body := m.stories[m.idx].render(c)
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

	return fit(strings.Join([]string{m.progressBar(w), "", body, footer}, "\n"), w, h)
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
