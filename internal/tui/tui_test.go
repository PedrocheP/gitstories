package tui

// Run time: the heavy checks here (contrast, flashing, fitting) are split into
// parallel subtests per theme and size, so every core has work under -race;
// the checks themselves are unchanged. Screens and content; the all-sizes fit
// test now runs in parallel.

import (
	"bytes"
	"fmt"
	"math"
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

	"github.com/PedrocheP/gitstories/internal/card"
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

	// Everything the later stories read.
	busy := 0
	for d, n := range r.Calendar {
		if n > r.Calendar[busy] {
			busy = d
		}
	}
	r.BusiestDay = stats.Day{Date: time.Date(2026, 1, 1+busy, 0, 0, 0, 0, time.UTC).Format(time.DateOnly), Commits: r.Calendar[busy]}
	r.LongestStreak = stats.Streak{Days: 9, Start: "2026-11-02", End: "2026-11-10"}
	for wd := range 5 {
		for h := 9; h <= 18; h++ {
			r.Rhythm.Grid[wd][h] = 1 + (wd+h)%4
		}
		r.Rhythm.Grid[wd][22] = 3 + wd
		r.Rhythm.Grid[wd][23] = 2 + wd
	}
	r.Rhythm.Grid[5][14], r.Rhythm.Grid[6][16] = 2, 1
	r.Rhythm.PeakHour, r.Rhythm.PeakWeekday = 22, 4
	r.Rhythm.NightShare, r.Rhythm.MorningShare, r.Rhythm.WeekendShare = 0.42, 0.04, 0.03
	r.Persona = stats.Persona{ID: stats.PersonaNightOwl, Metric: stats.MetricNightShare, Value: 0.42}
	r.Totals.LinesAdded, r.Totals.LinesDeleted = 18420, 7310
	r.Languages = []stats.Share{
		{Name: "Go", Lines: 14200, Percent: 55.2}, {Name: "Markdown", Lines: 5100, Percent: 19.8},
		{Name: "TypeScript", Lines: 3300, Percent: 12.8}, {Name: "YAML", Lines: 1900, Percent: 7.4},
		{Name: "Other", Lines: 1230, Percent: 4.8},
	}
	r.Projects = []stats.Project{
		{Name: "gitstories", Commits: 160, Percent: 52.5, Clones: 3}, {Name: "dotfiles", Commits: 100, Percent: 32.8, Clones: 1},
		{Name: "site", Commits: 45, Percent: 14.8, Clones: 1}, {Name: "old"},
	}
	r.BiggestCommit = &stats.BigCommit{Project: "gitstories", Subject: "Add the stats engine", Date: "2026-12-01", Added: 4100, Deleted: 12, Files: 23}
	r.Words = stats.Words{
		Top:   []stats.WordCount{{Word: "update", Count: 23}, {Word: "tests", Count: 17}, {Word: "config", Count: 14}, {Word: "parser", Count: 9}, {Word: "render", Count: 6}},
		Kinds: map[string]int{"feat": 80, "fix": 50, "refactor": 16, "docs": 12, "test": 20, "chore": 28, "wip": 8, "other": 20},
	}
	change := 100 * float64(r.Totals.Commits-210) / 210
	r.PreviousYear = stats.YearDelta{Year: 2025, Commits: 210, ActiveDays: 80, CommitsChangePct: &change}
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
	t.Parallel()
	reports := map[string]stats.Report{
		"sample": sampleReport(),
		"one":    oneCommit(),
		"leap":   leapYear(),
		"wide":   wideReport(),
		"weird":  weirdReport(),
		"empty":  {Year: 2026},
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

func TestAutoplayHidesEmails(t *testing.T) {
	out := ansi.Strip(sized(newTest(sampleReport(), Options{Static: true, Autoplay: true}), 80, 24).Render())
	if strings.Contains(out, "@") {
		t.Fatalf("emails shown in a recording:\n%s", out)
	}
}

func TestTooSmall(t *testing.T) {
	out := ansi.Strip(sized(newTest(sampleReport(), Options{Static: true}), 70, 12).Render())
	if !strings.Contains(out, "at least 60×20") || !strings.Contains(out, "now 70×12") {
		t.Fatalf("got:\n%s", out)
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

// wideReport has names that are long, wide (CJK) and huge numbers.
func wideReport() stats.Report {
	r := sampleReport()
	long := strings.Repeat("a-very-long-project-name-", 5)
	r.Projects = []stats.Project{
		{Name: long, Commits: 999999, Percent: 60, Clones: 12345},
		{Name: "日本語のプロジェクト", Commits: 5, Percent: 40, Clones: 2},
	}
	r.Languages = []stats.Share{{Name: strings.Repeat("Language", 9), Lines: 123456789, Percent: 99.9}, {Name: "Other", Lines: 1, Percent: 0.1}}
	r.Totals.Commits, r.Totals.LinesAdded, r.Totals.LinesDeleted = 9999999, 987654321, 123456789
	r.BiggestCommit = &stats.BigCommit{Project: long, Subject: strings.Repeat("宽 subject ", 30), Date: "2026-01-02", Added: 1 << 30, Deleted: 1, Files: 1}
	r.Words.Top = []stats.WordCount{{Word: strings.Repeat("w", 60), Count: 123456}}
	r.Persona = stats.Persona{ID: stats.PersonaStreakMachine, Metric: stats.MetricStreakDays, Value: 366}
	r.LongestStreak = stats.Streak{Days: 366, Start: "2026-01-01", End: "2026-12-31"}
	up := 123456.7
	r.PreviousYear = stats.YearDelta{Year: 1999, Commits: 1, ActiveDays: 1, CommitsChangePct: &up}
	return r
}

// weirdReport is what a hand-edited or corrupt report could hold.
func weirdReport() stats.Report {
	r := oneCommit()
	nan, down := math.NaN(), -3.5
	r.Persona = stats.Persona{ID: "from_the_future", Metric: "who_knows", Value: nan}
	r.LongestStreak = stats.Streak{Days: 1, Start: "2026-02-10", End: "2026-02-10"}
	r.BusiestDay = stats.Day{Date: "not a date", Commits: 1}
	r.BiggestCommit = &stats.BigCommit{Subject: "", Date: "", Files: 0}
	r.Totals.LinesAdded = 0
	r.Totals.LinesDeleted = 40
	r.Languages = []stats.Share{{Name: "Go", Lines: 1, Percent: 0.04}}
	r.Words = stats.Words{Kinds: map[string]int{"feat": 1, "mystery": 4}}
	r.PreviousYear = stats.YearDelta{Year: 2025, Commits: 40, ActiveDays: 3, CommitsChangePct: &down}
	return r
}

func ids(m Model) []string {
	var out []string
	for _, st := range m.stories {
		out = append(out, st.id)
	}
	return out
}

func TestStoriesInScopeOrder(t *testing.T) {
	want := "intro commits streak rhythm persona languages projects lines words vs-last-year summary"
	if got := strings.Join(ids(newTest(sampleReport(), Options{})), " "); got != want {
		t.Fatalf("stories:\n got  %s\n want %s", got, want)
	}
}

func TestStoriesWithoutDataAreSkipped(t *testing.T) {
	// One commit, no streak/rhythm/languages/words/previous year.
	if got := strings.Join(ids(newTest(oneCommit(), Options{})), " "); got != "intro commits persona projects summary" {
		t.Fatalf("one commit: %s", got)
	}
	// Previous year without commits has no percentage: no story.
	r := sampleReport()
	r.PreviousYear = stats.YearDelta{Year: 2025}
	r.BiggestCommit = nil
	r.Words = stats.Words{}
	r.Languages = nil
	got := ids(newTest(r, Options{}))
	for _, id := range []string{"vs-last-year", "words", "languages"} {
		if strings.Contains(strings.Join(got, " "), id) {
			t.Errorf("%s should be skipped: %v", id, got)
		}
	}
	// Lines story stays while the busiest day or the lines exist, even
	// without a biggest commit.
	if !strings.Contains(strings.Join(got, " "), "lines") {
		t.Errorf("lines story lost without a biggest commit: %v", got)
	}
}

// storyText renders story id of r at the end of its animation.
func storyText(t *testing.T, r stats.Report, id string, w, h int) string {
	t.Helper()
	m := sized(newTest(r, Options{Static: true}), w, h)
	for i, st := range m.stories {
		if st.id == id {
			m.enter(i)
			return ansi.Strip(m.Render())
		}
	}
	t.Fatalf("no story %q in %v", id, ids(m))
	return ""
}

func wantAll(t *testing.T, id, out string, wants ...string) {
	t.Helper()
	for _, w := range wants {
		if !strings.Contains(out, w) {
			t.Errorf("%s lacks %q:\n%s", id, w, out)
		}
	}
}

func TestLaterStoriesContent(t *testing.T) {
	r := sampleReport()
	for id, wants := range map[string][]string{
		"streak": {"▀▀█", "days in a row with commits", "from Nov 2 to Nov 10", "2.5% of the year", "at least one commit"},
		"rhythm": {"When you commit", "Peak hour: 22:00–23:00", "Busiest weekday: Friday",
			"42% of commits between 22:00 and 05:00", "4% of commits between 05:00 and 09:00", "3% of commits on weekends",
			"commits in that hour", "none", "Sun", "21"},
		"persona":   {"NIGHT OWL", "Shipping after midnight", "What earned it", "42% of commits between 22:00 and 05:00", "habit that stands out"},
		"languages": {"Go", "55.2%", "14,200 lines", "TypeScript", "Other", "by file extension", "Lock files"},
		"projects":  {"gitstories", "52.5%", "160 commits", "3 clones merged", "dotfiles", "Clones and forks"},
		"lines": {"Busiest day: ", "commits that day", "18,420 lines added", "7,310 lines deleted",
			"You deleted 40 lines for every 100 you added", "Biggest commit", `"Add the stats engine"`,
			"4,100 added, 12 deleted, in 23 files", "gitstories, Dec 1"},
		"words": {"Your most used word: update (23 times)", "Words in your commit messages", "What kind of commits",
			"features", "fixes", "wip", "34%", "21%"},
		"vs-last-year": {"commits than in 2025", "2025", "2026", "Commits", "Active days", "210", "80"},
		"summary": {"Your 2026, in short", "Commits", "234", "Night Owl", "Go (55.2%)", "+18,420 / -7,310", "vs 2025",
			"Press S to save your card as gitstories-2026.svg", "never shows repo names or emails"},
	} {
		wantAll(t, id, storyText(t, r, id, 120, 40), wants...)
	}
	// The big number of "vs last year" is drawn with the block font.
	if out := storyText(t, r, "vs-last-year", 80, 24); !strings.Contains(out, "█ ▄▀") {
		t.Errorf("no big percentage:\n%s", out)
	}
}

func TestWordsStackedWhenNarrow(t *testing.T) {
	out := storyText(t, sampleReport(), "words", 70, 24)
	wantAll(t, "words", out, "Words in your commit messages", "What kind of commits", "features")
}

func TestPersonaWhyMatchesCard(t *testing.T) {
	cases := []stats.Persona{
		{ID: stats.PersonaNightOwl, Metric: stats.MetricNightShare, Value: 0.42},
		{ID: stats.PersonaEarlyBird, Metric: stats.MetricMorningShare, Value: 0.31},
		{ID: stats.PersonaWeekendWarrior, Metric: stats.MetricWeekendShare, Value: 0.5},
		{ID: stats.PersonaStreakMachine, Metric: stats.MetricStreakDays, Value: 21},
		{ID: stats.PersonaStreakMachine, Metric: stats.MetricStreakDays, Value: 1},
		{ID: stats.PersonaCodeSurgeon, Metric: stats.MetricDeleteRatio, Value: 0.93},
		{ID: stats.PersonaSteadyShipper, Metric: stats.MetricCommits, Value: 1234},
		{ID: stats.PersonaSteadyShipper, Metric: stats.MetricCommits, Value: 1},
	}
	for _, p := range cases {
		r := sampleReport()
		r.Persona = p
		m := sized(newTest(r, Options{Static: true}), 100, 30)
		c := canvas{r: &m.r, txt: &m.txt, lang: &m.lang}
		why := personaWhy(c)
		var svg bytes.Buffer
		if err := card.Render(&svg, r, card.Options{}); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(svg.String(), why) {
			t.Errorf("%s/%v: story says %q, the card does not:\n%s", p.ID, p.Value, why, svg.String())
		}
	}
}

// A year of only deletions has no "per 100 added" ratio: the persona must not
// invent one (Value is deleted / max(added, 1)), and the card must agree.
func TestPersonaWhyDeleteOnly(t *testing.T) {
	r := sampleReport()
	r.Totals.LinesAdded, r.Totals.LinesDeleted = 0, 150000
	r.Persona = stats.Persona{ID: stats.PersonaCodeSurgeon, Metric: stats.MetricDeleteRatio, Value: 150000}
	m := sized(newTest(r, Options{Static: true}), 100, 30)
	c := canvas{r: &m.r, txt: &m.txt, lang: &m.lang}
	why := personaWhy(c)
	if strings.Contains(why, "per 100") || !strings.Contains(why, "150,000") {
		t.Errorf("persona why = %q", why)
	}
	out := storyText(t, r, "persona", 80, 24)
	if strings.Contains(out, "per 100") || !strings.Contains(out, why) {
		t.Errorf("persona story:\n%s", out)
	}
	var svg bytes.Buffer
	if err := card.Render(&svg, r, card.Options{}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(svg.String(), why) {
		t.Errorf("story says %q, the card does not:\n%s", why, svg.String())
	}
}

func TestSaveCard(t *testing.T) {
	dir := t.TempDir()
	r := sampleReport()
	m := sized(newTest(r, Options{Static: true, SaveDir: dir}), 100, 30)
	press := func(m Model, k string) Model {
		nm, _ := m.Update(tea.KeyPressMsg{Code: rune(k[0]), Text: k})
		return nm.(Model)
	}

	// "s" does nothing outside the summary.
	m = press(m, "s")
	if ents, _ := os.ReadDir(dir); len(ents) != 0 {
		t.Fatalf("saved from story %q", m.stories[m.idx].id)
	}

	m.enter(m.Len() - 1)
	if out := ansi.Strip(m.Render()); strings.Contains(out, "Saved ") {
		t.Fatalf("claims to have saved before pressing S:\n%s", out)
	}
	m = press(m, "S")
	path := filepath.Join(dir, "gitstories-2026.svg")
	svg, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(svg), "<svg") {
		t.Fatalf("not an SVG: %.80s", svg)
	}
	// Same as the default `gitstories card`: no repo names, no emails.
	for _, secret := range []string{"dotfiles", "notes", "me@example.com", "Add the stats engine"} {
		if strings.Contains(string(svg), secret) {
			t.Errorf("the card leaks %q", secret)
		}
	}
	// The temp folders of macOS (/var/folders/…/T/…) and Windows
	// (C:\Users\…\Temp\…) are long enough for the path to wrap: compare
	// without the line breaks and padding.
	squash := func(s string) string { return strings.Join(strings.Fields(s), "") }
	if out := ansi.Strip(m.Render()); !strings.Contains(squash(out), squash("Saved "+path)) {
		t.Fatalf("no confirmation:\n%s", out)
	}
	// Leaving the story clears the message.
	m.enter(0)
	m.enter(m.Len() - 1)
	if out := ansi.Strip(m.Render()); strings.Contains(out, "Saved ") {
		t.Fatalf("stale confirmation:\n%s", out)
	}

	// A folder that does not exist says so instead of failing silently.
	bad := sized(newTest(r, Options{Static: true, SaveDir: filepath.Join(dir, "nope")}), 100, 30)
	bad.enter(bad.Len() - 1)
	bad = press(bad, "s")
	if out := ansi.Strip(bad.Render()); !strings.Contains(out, "Could not save the card") {
		t.Fatalf("no error shown:\n%s", out)
	}
}

func TestHostileTextIsHarmless(t *testing.T) {
	r := sampleReport()
	evil := "x\x1b[2Jy\x07z\u009bw"
	r.Projects[0].Name = evil
	r.Languages[0].Name = evil
	r.BiggestCommit.Subject = evil
	r.BiggestCommit.Project = evil
	r.Words.Top[0].Word = evil
	// The folder, the emails and the saved card's path come from outside too.
	r.Identity = []string{evil, "me@example.com"}
	for _, id := range []string{"intro", "languages", "projects", "lines", "words", "summary"} {
		m := sized(newTest(r, Options{Static: true, Root: "~/" + evil}), 120, 40)
		for i, st := range m.stories {
			if st.id == id {
				m.enter(i)
			}
		}
		m.saved = filepath.Join(evil, "gitstories-2026.svg") // after enter, which clears it
		if out := m.Render(); strings.ContainsAny(out, "\x07\u009b") || strings.Contains(out, "\x1b[2J") {
			t.Errorf("%s passes control characters through: %q", id, out)
		}
	}
}

// The intro keeps "projects found" (Scan.Projects, clones grouped) apart
// from "projects with commits this year".
func TestIntroCounts(t *testing.T) {
	for _, tc := range []struct {
		scan stats.Scan
		want []string
		not  []string
	}{
		// 20 repos, 15 projects after grouping clones, 3 active this year.
		{stats.Scan{Repos: 20, ReposWithCommits: 4, Projects: 15}, []string{"20 git repositories", "merged 5 clones", "3 of 15 projects"}, nil},
		// No clones: nothing merged.
		{stats.Scan{Repos: 15, ReposWithCommits: 3, Projects: 15}, []string{"3 of 15 projects"}, []string{"merged"}},
		// A report that says fewer projects than are active can't be right:
		// never "3 of 0".
		{stats.Scan{Repos: 4, ReposWithCommits: 3, Projects: 0}, []string{"merged 1 clones", "3 of 3 projects"}, nil},
	} {
		r := sampleReport()
		r.Scan = tc.scan
		out := ansi.Strip(sized(newTest(r, Options{Static: true}), 120, 40).Render())
		for _, w := range tc.want {
			if !strings.Contains(out, w) {
				t.Errorf("%+v: intro lacks %q:\n%s", tc.scan, w, out)
			}
		}
		for _, w := range tc.not {
			if strings.Contains(out, w) {
				t.Errorf("%+v: intro has %q:\n%s", tc.scan, w, out)
			}
		}
	}
}

func TestSignedPct(t *testing.T) {
	for in, want := range map[float64]string{
		0: "0%", 0.01: "0%", 3.54: "+3.5%", -3.5: "-3.5%", 9.99: "+10%", 42.4: "+42%", -42.6: "-43%", 123456.7: "+123457%",
		math.NaN(): "0%",
	} {
		if got := signedPct(in); got != want {
			t.Errorf("signedPct(%v) = %q, want %q", in, got, want)
		}
	}
}
