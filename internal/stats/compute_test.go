package stats

import (
	"encoding/json"
	"math"
	"strings"
	"testing"
	"time"
)

// at builds a time in a fixed zone given as hours east of UTC.
func at(s string, offsetHours int) time.Time {
	loc := time.FixedZone("", offsetHours*3600)
	t, err := time.ParseInLocation("2006-01-02 15:04", s, loc)
	if err != nil {
		panic(err)
	}
	return t
}

func c(hash, when string, off int, subject string, files ...File) Commit {
	if files == nil {
		files = []File{}
	}
	return Commit{Hash: hash, Project: "p", When: at(when, off), Subject: subject, Files: files}
}

func TestEmpty(t *testing.T) {
	r := Compute(nil, 2026)
	if r.Totals.Commits != 0 || r.LongestStreak.Days != 0 || r.BiggestCommit != nil {
		t.Fatalf("empty report not empty: %+v", r)
	}
	if len(r.Calendar) != 365 {
		t.Fatalf("calendar len = %d", len(r.Calendar))
	}
	if r.Persona.ID != PersonaSteadyShipper {
		t.Fatalf("persona = %s", r.Persona.ID)
	}
	if r.PreviousYear.CommitsChangePct != nil {
		t.Fatal("change pct must be nil without a previous year")
	}
	// Must serialise with empty arrays, not null, so renderers can loop safely.
	b, _ := json.Marshal(r)
	for _, bad := range []string{`"languages":null`, `"projects":null`, `"top":null`, `"identity":null`} {
		if strings.Contains(string(b), bad) {
			t.Errorf("JSON has %s", bad)
		}
	}
}

func TestLeapYearCalendar(t *testing.T) {
	r := Compute([]Commit{c("a", "2028-12-31 12:00", 0, "x")}, 2028)
	if len(r.Calendar) != 366 || r.Calendar[365] != 1 {
		t.Fatalf("leap calendar wrong: len=%d last=%d", len(r.Calendar), r.Calendar[len(r.Calendar)-1])
	}
}

func TestStreakCrossesMonths(t *testing.T) {
	var cs []Commit
	// Jan 30 → Feb 2 (4 days), gap, then Mar 1 → Mar 2 (2 days).
	for _, d := range []string{"2026-01-30", "2026-01-31", "2026-02-01", "2026-02-02", "2026-03-01", "2026-03-02"} {
		cs = append(cs, c(d, d+" 10:00", 0, "x"))
	}
	r := Compute(cs, 2026)
	want := Streak{Days: 4, Start: "2026-01-30", End: "2026-02-02"}
	if r.LongestStreak != want {
		t.Fatalf("streak = %+v, want %+v", r.LongestStreak, want)
	}
	if r.Totals.ActiveDays != 6 {
		t.Fatalf("active days = %d", r.Totals.ActiveDays)
	}
}

func TestStreakStopsAtYearBoundary(t *testing.T) {
	cs := []Commit{
		c("a", "2025-12-30 10:00", 0, "x"), c("b", "2025-12-31 10:00", 0, "x"),
		c("c", "2026-01-01 10:00", 0, "x"), c("d", "2026-01-02 10:00", 0, "x"),
		c("e", "2026-12-31 10:00", 0, "x"),
	}
	r := Compute(cs, 2026)
	if r.LongestStreak.Days != 2 || r.LongestStreak.Start != "2026-01-01" {
		t.Fatalf("streak = %+v", r.LongestStreak)
	}
	if r.PreviousYear.Commits != 2 || r.PreviousYear.ActiveDays != 2 {
		t.Fatalf("prev = %+v", r.PreviousYear)
	}
	if got := *r.PreviousYear.CommitsChangePct; got != 50 {
		t.Fatalf("change = %v, want 50", got)
	}
}

// A commit's day, hour and year are the ones on the author's clock, not UTC.
func TestLocalTimeZones(t *testing.T) {
	cs := []Commit{
		// 2027-01-01 00:30 in Madrid is still 2026 in UTC: it belongs to 2027.
		c("a", "2027-01-01 00:30", 1, "x"),
		// 23:30 on 31 Dec in Los Angeles is 2027 in UTC: it belongs to 2026.
		c("b", "2026-12-31 23:30", -8, "x"),
		// Sunday 23:00 in Tokyo (Sunday 14:00 UTC): hour 23, Sunday.
		c("c", "2026-03-01 23:00", 9, "x"),
	}
	r := Compute(cs, 2026)
	if r.Totals.Commits != 2 {
		t.Fatalf("commits = %d, want 2", r.Totals.Commits)
	}
	if r.Calendar[364] != 1 {
		t.Fatal("LA commit should be on 31 Dec")
	}
	if r.Rhythm.Grid[6][23] != 1 || r.Rhythm.Grid[3][23] != 1 { // Sun 23h, Thu 23h
		t.Fatalf("grid wrong: sun23=%d thu23=%d", r.Rhythm.Grid[6][23], r.Rhythm.Grid[3][23])
	}
	if r.Rhythm.NightShare != 1 || r.Rhythm.WeekendShare != 0.5 {
		t.Fatalf("shares night=%v weekend=%v", r.Rhythm.NightShare, r.Rhythm.WeekendShare)
	}
}

func TestLinesLanguagesAndBiggest(t *testing.T) {
	cs := []Commit{
		c("a", "2026-05-01 10:00", 0, "feat: parser",
			File{Path: "main.go", Added: 100, Deleted: 10},
			File{Path: "go.sum", Added: 5000},               // lock file: ignored
			File{Path: "web/node_modules/x.js", Added: 900}, // vendored: ignored
			File{Path: "logo.png", Binary: true},
		),
		c("b", "2026-05-02 10:00", 0, "fix: ui",
			File{Path: "web/App.tsx", Added: 30, Deleted: 30},
			File{Path: "data/points.csv", Added: 99999}, // data: ignored
		),
		{Hash: "s", Project: "p", When: at("2026-05-03 10:00", 0), Subject: "shallow boundary", Files: nil},
	}
	r := Compute(cs, 2026)
	if r.Totals.LinesAdded != 130 || r.Totals.LinesDeleted != 40 {
		t.Fatalf("lines = +%d -%d", r.Totals.LinesAdded, r.Totals.LinesDeleted)
	}
	if r.Totals.FilesTouched != 3 { // main.go, logo.png, App.tsx
		t.Fatalf("files touched = %d", r.Totals.FilesTouched)
	}
	if r.BiggestCommit == nil || r.BiggestCommit.Hash != "a" || r.BiggestCommit.Files != 2 {
		t.Fatalf("biggest = %+v", r.BiggestCommit)
	}
	if len(r.Languages) != 2 || r.Languages[0].Name != "Go" || r.Languages[0].Percent != 64.7 {
		t.Fatalf("languages = %+v", r.Languages)
	}
	if r.Totals.Commits != 3 {
		t.Fatal("commit without line counts must still count")
	}
}

func TestLanguagesOther(t *testing.T) {
	var files []File
	for i, ext := range []string{"go", "py", "rs", "ts", "c", "java", "rb", "lua"} {
		files = append(files, File{Path: "f." + ext, Added: 100 - i})
	}
	r := Compute([]Commit{c("a", "2026-01-01 10:00", 0, "x", files...)}, 2026)
	if len(r.Languages) != 7 || r.Languages[6].Name != "Other" || r.Languages[6].Lines != 94+93 {
		t.Fatalf("languages = %+v", r.Languages)
	}
}

func TestProjectsAndBusiestDay(t *testing.T) {
	cs := []Commit{
		c("a", "2026-02-01 10:00", 0, "x"), c("b", "2026-02-01 11:00", 0, "x"),
		c("c", "2026-02-02 10:00", 0, "x"),
	}
	cs[2].Project = "q"
	r := Compute(cs, 2026)
	if r.BusiestDay != (Day{"2026-02-01", 2}) {
		t.Fatalf("busiest = %+v", r.BusiestDay)
	}
	if len(r.Projects) != 2 || r.Projects[0].Name != "p" || r.Projects[0].Percent != 66.7 {
		t.Fatalf("projects = %+v", r.Projects)
	}
	if r.Months[1] != 3 {
		t.Fatalf("months = %v", r.Months)
	}
}

func TestPersonas(t *testing.T) {
	night := make([]Commit, 0)
	for i := 0; i < 10; i++ {
		night = append(night, c(string(rune('a'+i)), "2026-06-03 23:00", 2, "x"))
	}
	if p := Compute(night, 2026).Persona; p.ID != PersonaNightOwl || p.Value != 1 {
		t.Fatalf("persona = %+v", p)
	}

	var streak []Commit
	start := at("2026-03-02 14:00", 0) // a Monday, office hours
	for i := 0; i < 20; i++ {
		if d := start.AddDate(0, 0, i); d.Weekday() != time.Saturday && d.Weekday() != time.Sunday || i < 14 {
			streak = append(streak, Commit{Hash: d.String(), Project: "p", When: d, Subject: "x", Files: []File{}})
		}
	}
	if p := Compute(streak, 2026).Persona; p.ID != PersonaStreakMachine {
		t.Fatalf("persona = %+v", p)
	}

	few := night[:3]
	if p := Compute(few, 2026).Persona; p.ID != PersonaSteadyShipper {
		t.Fatalf("too few commits should give the default, got %+v", p)
	}
}

func TestWordsAndKinds(t *testing.T) {
	cs := []Commit{
		c("a", "2026-01-01 10:00", 0, "feat(tui): add moon view"),
		c("b", "2026-01-01 11:00", 0, "Fix moon phase for the moon"),
		c("c", "2026-01-01 12:00", 0, "wip"),
		c("d", "2026-01-01 13:00", 0, "Arregla la vista de mareas 3d1f2a9c"),
		c("e", "2026-01-01 14:00", 0, "Update README"),
	}
	r := Compute(cs, 2026)
	want := map[string]int{"feat": 1, "fix": 2, "wip": 1, "chore": 1}
	for k, n := range want {
		if r.Words.Kinds[k] != n {
			t.Errorf("kind %s = %d, want %d (all %v)", k, r.Words.Kinds[k], n, r.Words.Kinds)
		}
	}
	if len(r.Words.Top) == 0 || r.Words.Top[0] != (WordCount{"moon", 2}) {
		t.Fatalf("top words = %+v", r.Words.Top)
	}
	for _, w := range r.Words.Top {
		if w.Word == "3d1f2a9c" || w.Word == "the" || w.Word == "add" || w.Word == "fix" {
			t.Errorf("unexpected word %q", w.Word)
		}
	}
}

func TestNoNegativeZero(t *testing.T) {
	if v := round1(100 * -1.0 / 2001); math.Signbit(v) {
		t.Fatalf("round1 returned -0")
	}
}

func TestSurgeonPureDeletion(t *testing.T) {
	var cs []Commit
	for i := 0; i < 10; i++ {
		cs = append(cs, c(string(rune('a'+i)), "2026-06-03 14:00", 0, "x", File{Path: "old.go", Deleted: 500}))
	}
	r := Compute(cs, 2026)
	if p := r.Persona; p.ID != PersonaCodeSurgeon {
		t.Fatalf("persona = %+v", p)
	}
	// No line added: Value is deleted / 1 (finite for JSON), and renderers
	// tell this case apart by LinesAdded == 0 instead of printing a ratio.
	if r.Persona.Value != 5000 || r.Totals.LinesAdded != 0 || r.Totals.LinesDeleted != 5000 {
		t.Fatalf("persona = %+v, totals = %+v", r.Persona, r.Totals)
	}
}

func TestWordsKeepSubsystemPrefix(t *testing.T) {
	got := words("  parser: handle renames")
	if len(got) == 0 || got[0] != "parser" {
		t.Fatalf("words = %v", got)
	}
	if got := words(" feat(auth): login flow"); len(got) != 2 || got[0] != "login" {
		t.Fatalf("words = %v", got)
	}
}
