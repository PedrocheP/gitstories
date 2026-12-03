package tui

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/charmbracelet/x/exp/golden"
	"github.com/charmbracelet/x/exp/teatest/v2"

	"github.com/PedrocheP/gitstories/internal/stats"
)

// sampleReport is a believable year: busy spring, quiet summer, a crunch in
// November. Deterministic, no git needed.
func sampleReport() stats.Report {
	r := stats.Report{
		SchemaVersion: stats.SchemaVersion,
		Year:          2026,
		Identity:      []string{"me@example.com", "me@work.example"},
		Scan:          stats.Scan{Repos: 12, ReposWithCommits: 6, Projects: 8},
		Calendar:      make([]int, 365),
		Projects: []stats.Project{
			{Name: "gitstories", Commits: 120}, {Name: "dotfiles", Commits: 40},
			{Name: "site", Commits: 12}, {Name: "old", Commits: 0},
		},
	}
	for d := range r.Calendar {
		switch {
		case (d+3)%7 >= 5: // weekends off (1 Jan 2026 is a Thursday)
		case d < 60 && d%3 == 0:
			r.Calendar[d] = 1 + d%4
		case d >= 300 && d < 330:
			r.Calendar[d] = 3 + d%9
		case d%11 == 0:
			r.Calendar[d] = 2
		}
	}
	for d, n := range r.Calendar {
		if n > 0 {
			r.Totals.Commits += n
			r.Totals.ActiveDays++
			r.Months[time.Date(2026, 1, 1+d, 0, 0, 0, 0, time.UTC).Month()-1] += n
		}
	}
	return r
}

var testTheme = ANSITheme()

func newTest(r stats.Report, opt Options) Model {
	if opt.Root == "" {
		opt.Root = "~/Projects"
	}
	opt.Theme = &testTheme
	return New(r, opt)
}

func sized(m Model, w, h int) Model {
	nm, _ := m.Update(tea.WindowSizeMsg{Width: w, Height: h})
	return nm.(Model)
}

// TestScreens keeps every story, as plain text, in testdata/TestScreens/.
// Open those files to see the screens; `go test ./internal/tui -update`
// rewrites them.
func TestScreens(t *testing.T) {
	sizes := [][2]int{{80, 24}, {120, 40}, {200, 60}}
	m := newTest(sampleReport(), Options{Static: true})
	for i := range m.Len() {
		for _, sz := range sizes {
			mi := sized(m, sz[0], sz[1])
			mi.enter(i)
			t.Run(fmt.Sprintf("%d_%s_%dx%d", i+1, mi.stories[i].id, sz[0], sz[1]), func(t *testing.T) {
				golden.RequireEqual(t, trimRight(ansi.Strip(mi.Render())))
			})
		}
	}
}

func trimRight(s string) string {
	lines := strings.Split(s, "\n")
	for i, l := range lines {
		lines[i] = strings.TrimRight(l, " ")
	}
	return strings.Join(lines, "\n") + "\n"
}

// TestFitsEverySize checks that no story, at any point of its animation,
// draws outside the terminal, from the minimum size to a huge one.
func TestFitsEverySize(t *testing.T) {
	reports := map[string]stats.Report{
		"sample": sampleReport(),
		"one":    oneCommit(),
		"leap":   leapYear(),
	}
	sizes := [][2]int{{60, 20}, {61, 21}, {80, 24}, {100, 30}, {132, 43}, {300, 100}, {59, 24}, {80, 19}, {20, 5}, {1, 1}}
	for name, r := range reports {
		m := newTest(r, Options{})
		for _, sz := range sizes {
			for i := range m.Len() {
				for _, p := range []float64{0, 0.2, 0.5, 0.8, 1} {
					mi := sized(m, sz[0], sz[1])
					mi.enter(i)
					mi.pos = p
					out := mi.Render()
					lines := strings.Split(out, "\n")
					if len(lines) != sz[1] {
						t.Fatalf("%s %v story %d t=%v: %d lines", name, sz, i, p, len(lines))
					}
					for n, l := range lines {
						if w := lipgloss.Width(l); w > sz[0] {
							t.Fatalf("%s %v story %d t=%v line %d is %d wide: %q", name, sz, i, p, n, w, ansi.Strip(l))
						}
					}
				}
			}
		}
	}
}

func oneCommit() stats.Report {
	r := stats.Report{SchemaVersion: 1, Year: 2026, Identity: []string{"a@b.c"}, Calendar: make([]int, 365)}
	r.Calendar[40] = 1
	r.Totals = stats.Totals{Commits: 1, ActiveDays: 1}
	r.Months[1] = 1
	r.Scan = stats.Scan{Repos: 1, ReposWithCommits: 1, Projects: 1}
	r.Projects = []stats.Project{{Name: "x", Commits: 1}}
	return r
}

func leapYear() stats.Report {
	r := sampleReport()
	r.Year = 2024
	r.Calendar = append(r.Calendar, 25)
	r.Totals.Commits += 25
	r.Totals.ActiveDays++
	r.Months[11] += 25
	return r
}

func TestStoryContent(t *testing.T) {
	r := sampleReport()
	m := sized(newTest(r, Options{Static: true}), 80, 24)
	intro := ansi.Strip(m.Render())
	for _, want := range []string{"your year in git", "12 git repositories under ~/Projects", "merged 4 clones", "3 of 8 projects", "me@example.com"} {
		if !strings.Contains(intro, want) {
			t.Errorf("intro lacks %q:\n%s", want, intro)
		}
	}
	m.enter(1)
	commits := ansi.Strip(m.Render())
	perDay := fmtFloat1(float64(r.Totals.Commits) / float64(r.Totals.ActiveDays))
	for _, want := range []string{
		fmt.Sprintf("commits in 2026"),
		fmt.Sprintf("on %d active days", r.Totals.ActiveDays),
		perDay + " commits on a typical active day",
		"Busiest month: November",
		"none", "commits a day", "Jan", "Dec", "Mon",
	} {
		if !strings.Contains(commits, want) {
			t.Errorf("commits story lacks %q:\n%s", want, commits)
		}
	}
	// The big number is drawn, not printed: no plain "305" digits needed,
	// but the block font must be there.
	if !strings.Contains(commits, "▀") {
		t.Error("no big number")
	}
}

func TestTooSmall(t *testing.T) {
	out := ansi.Strip(sized(newTest(sampleReport(), Options{Static: true}), 70, 12).Render())
	if !strings.Contains(out, "at least 60×20") || !strings.Contains(out, "now 70×12") {
		t.Fatalf("got:\n%s", out)
	}
}

func TestHeatRanges(t *testing.T) {
	cases := []struct {
		cal  []int
		want [][2]int
	}{
		{nil, nil},
		{[]int{0, 0}, nil},
		{[]int{1, 1, 1}, [][2]int{{1, 1}}},
		{[]int{0, 1, 2, 3, 4, 5, 6, 7, 8}, [][2]int{{1, 2}, {3, 4}, {5, 6}, {7, 8}}},
		{[]int{1, 1, 1, 1, 1, 1, 9}, [][2]int{{1, 1}, {2, 9}}},
	}
	for _, c := range cases {
		got := heatRanges(c.cal)
		if fmt.Sprint(got) != fmt.Sprint(c.want) {
			t.Errorf("heatRanges(%v) = %v, want %v", c.cal, got, c.want)
		}
	}
	rg := [][2]int{{1, 1}, {2, 9}}
	for n, want := range map[int]int{0: 0, 1: 3, 2: 4, 9: 4, 50: 4} {
		if got := heatLevel(n, rg); got != want {
			t.Errorf("heatLevel(%d) = %d, want %d", n, got, want)
		}
	}
}

func TestFormatting(t *testing.T) {
	for n, want := range map[int]string{0: "0", 999: "999", 1000: "1,000", 1234567: "1,234,567", -4200: "-4,200"} {
		if got := fmtInt(n, ","); got != want {
			t.Errorf("fmtInt(%d) = %q", n, got)
		}
	}
	if got := fmtFloat1(3.0); got != "3" {
		t.Errorf("fmtFloat1(3) = %q", got)
	}
	if got := strings.Split(bigNumber("1,0"), "\n")[0]; got != "▀█    █▀█" {
		t.Errorf("bigNumber row 0 = %q", got)
	}
}

func TestAnimationSettles(t *testing.T) {
	m := sized(newTest(sampleReport(), Options{}), 80, 24)
	if m.pos != 0 {
		t.Fatalf("animation should start at 0, got %v", m.pos)
	}
	at := time.Unix(0, 0)
	for i := range 3 * fps {
		nm, cmd := m.Update(frameMsg{gen: m.gen, at: at.Add(time.Duration(i) * time.Second / fps)})
		m = nm.(Model)
		if m.pos == 1 {
			if cmd != nil {
				t.Fatal("still ticking after the animation settled")
			}
			if i > 2*fps {
				t.Fatalf("took %d frames", i)
			}
			return
		}
	}
	t.Fatalf("animation never settled: pos=%v", m.pos)
}

func TestStaleFramesIgnored(t *testing.T) {
	m := sized(newTest(sampleReport(), Options{}), 80, 24)
	old := m.gen
	nm, _ := m.Update(tea.KeyPressMsg{Code: tea.KeyRight})
	m = nm.(Model)
	nm, cmd := m.Update(frameMsg{gen: old, at: time.Now()})
	if nm.(Model).pos != 0 || cmd != nil {
		t.Fatal("a frame of the previous story moved this one")
	}
}

func TestKeysNavigate(t *testing.T) {
	tm := teatest.NewTestModel(t, newTest(sampleReport(), Options{Static: true}), teatest.WithInitialTermSize(80, 24))
	tm.Send(tea.KeyPressMsg{Code: tea.KeyRight})
	tm.Send(tea.KeyPressMsg{Code: tea.KeyRight}) // already on the last story: stays
	tm.Send(tea.KeyPressMsg{Code: tea.KeyLeft})
	tm.Send(tea.KeyPressMsg{Code: tea.KeyLeft}) // already on the first: stays
	tm.Send(tea.KeyPressMsg{Code: tea.KeySpace, Text: " "})
	tm.Type("q")
	fm := tm.FinalModel(t, teatest.WithFinalTimeout(5*time.Second)).(Model)
	if fm.Index() != 1 || !fm.quitting {
		t.Fatalf("index %d, quitting %v", fm.Index(), fm.quitting)
	}
}

func TestAutoplayEndsByItself(t *testing.T) {
	m := newTest(sampleReport(), Options{Autoplay: true, AutoplayEvery: 40 * time.Millisecond})
	tm := teatest.NewTestModel(t, m, teatest.WithInitialTermSize(80, 24))
	fm := tm.FinalModel(t, teatest.WithFinalTimeout(5*time.Second)).(Model)
	if fm.Index() != fm.Len()-1 {
		t.Fatalf("stopped on story %d of %d", fm.Index()+1, fm.Len())
	}
}

func TestAutoplayProgressFills(t *testing.T) {
	m := sized(newTest(sampleReport(), Options{Autoplay: true, AutoplayEvery: time.Second, Static: true}), 80, 24)
	m.enter(1)
	for _, c := range []struct {
		elapsed time.Duration
		want    [2]int
	}{{0, [2]int{10, 0}}, {500 * time.Millisecond, [2]int{10, 5}}, {2 * time.Second, [2]int{10, 10}}} {
		m.elapsed = c.elapsed
		if got := [2]int{m.filled(0, 10), m.filled(1, 10)}; got != c.want {
			t.Errorf("after %v: filled %v, want %v", c.elapsed, got, c.want)
		}
	}
	if !strings.Contains(ansi.Strip(m.Render()), "autoplay") {
		t.Fatal("footer must say autoplay")
	}
}

func TestLoadTheme(t *testing.T) {
	env := func(home string) func(string) string {
		return func(k string) string {
			if k == "HOME" {
				return home
			}
			return ""
		}
	}

	// No Omarchy: ANSI.
	if th := LoadTheme(env(t.TempDir())); th.Name != "ansi" {
		t.Fatalf("got %s", th.Name)
	}

	// Current Omarchy: ~/.local/state/omarchy/current/theme/colors.toml.
	home := t.TempDir()
	dir := filepath.Join(home, ".local/state/omarchy/current/theme")
	write(t, filepath.Join(dir, "colors.toml"), `mode = "dark"
accent = "#798186" # a grey: must not become the accent
foreground = "#cacccc"
background = "#101315"
green = "#a6e3a1"
blue = "#89b4fa"
magenta = "#f5c2e7"
`)
	th := LoadTheme(env(home))
	if th.Name != "omarchy" || hex(th.Accent) != "#89b4fa" || hex(th.Good) != "#a6e3a1" || hex(th.Number) != "#f5c2e7" {
		t.Fatalf("got %+v", th)
	}
	if hex(th.Heat[4]) != "#a6e3a1" {
		t.Fatalf("top heat level should be the theme's green, got %s", hex(th.Heat[4]))
	}

	// Older Omarchy: ~/.config/omarchy/current/theme/alacritty.toml.
	home = t.TempDir()
	write(t, filepath.Join(home, ".config/omarchy/current/theme/alacritty.toml"), `[colors.primary]
background = "0x1a1b26"
foreground = "0xa9b1d6"
[colors.normal]
green = '#9ece6a'
blue = "#7aa2f7"
`)
	th = LoadTheme(env(home))
	if th.Name != "omarchy" || hex(th.Accent) != "#7aa2f7" || hex(th.Text) != "#a9b1d6" {
		t.Fatalf("got %+v", th)
	}

	// Broken file: ANSI, no panic.
	home = t.TempDir()
	write(t, filepath.Join(home, ".local/state/omarchy/current/theme/colors.toml"), "green = nope\n")
	if th := LoadTheme(env(home)); th.Name != "ansi" {
		t.Fatalf("got %s", th.Name)
	}
}

func write(t *testing.T, path, s string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(s), 0o644); err != nil {
		t.Fatal(err)
	}
}

func hex(c interface{ RGBA() (r, g, b, a uint32) }) string {
	r, g, b, _ := c.RGBA()
	return fmt.Sprintf("#%02x%02x%02x", r>>8, g>>8, b>>8)
}
