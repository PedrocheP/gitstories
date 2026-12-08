package card

import (
	"bytes"
	"encoding/xml"
	"flag"
	"io"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/PedrocheP/gitstories/internal/i18n"
	"github.com/PedrocheP/gitstories/internal/stats"
)

var update = flag.Bool("update", false, "update golden SVG files in testdata/")

func floatPtr(v float64) *float64 { return &v }

func fullReport() stats.Report {
	cal := make([]int, 365)
	// Deterministic spread of commit counts across the year to exercise all 4 quantile levels.
	for i := range cal {
		switch {
		case i >= 62 && i <= 84: // 23-day streak starting Mar 4 (day index 62 in 2026)
			cal[i] = 1 + (i % 7)
		case i == 286: // Oct 14 busiest day
			cal[i] = 29
		case i%5 == 0:
			cal[i] = 2 + (i % 5)
		case i%3 == 0:
			cal[i] = 1
		}
	}
	return stats.Report{
		SchemaVersion: stats.SchemaVersion,
		Year:          2026,
		Identity:      []string{"secret.dev@example.com", "alias@corp.internal"},
		Scan: stats.Scan{
			Repos:            14,
			ReposWithCommits: 9,
			Projects:         6,
		},
		Totals: stats.Totals{
			Commits:      842,
			ActiveDays:   198,
			LinesAdded:   48210,
			LinesDeleted: 19400,
			FilesTouched: 342,
		},
		Calendar: cal,
		Months:   [12]int{45, 52, 88, 70, 65, 54, 48, 60, 74, 184, 62, 40},
		LongestStreak: stats.Streak{
			Days:  23,
			Start: "2026-03-04",
			End:   "2026-03-26",
		},
		Rhythm: stats.Rhythm{
			PeakHour:     23,
			PeakWeekday:  2,
			NightShare:   0.42,
			MorningShare: 0.05,
			WeekendShare: 0.21,
		},
		Persona: stats.Persona{
			ID:     stats.PersonaNightOwl,
			Metric: stats.MetricNightShare,
			Value:  0.42,
		},
		Languages: []stats.Share{
			{Name: "Go", Lines: 36600, Percent: 54.2},
			{Name: "TypeScript", Lines: 18500, Percent: 27.4},
			{Name: "Shell", Lines: 6200, Percent: 9.2},
			{Name: "Markdown", Lines: 3800, Percent: 5.6},
			{Name: "Other", Lines: 2510, Percent: 3.6},
		},
		Projects: []stats.Project{
			{Name: "gitstories", Commits: 354, Percent: 42.0, LinesAdded: 21000, LinesDeleted: 8000, Clones: 2},
			{Name: "pulse-ui", Commits: 236, Percent: 28.0, LinesAdded: 14000, LinesDeleted: 6200, Clones: 1},
			{Name: "dot-config", Commits: 151, Percent: 17.9, LinesAdded: 5200, LinesDeleted: 2100, Clones: 3},
			{Name: "hidden-fourth-repo", Commits: 101, Percent: 12.1, LinesAdded: 8010, LinesDeleted: 3100, Clones: 1},
		},
		BusiestDay: stats.Day{
			Date:    "2026-10-14",
			Commits: 29,
		},
		BiggestCommit: &stats.BigCommit{
			Hash:    "deadbeefcafebabe1234567890abcdef12345678",
			Project: "gitstories",
			Subject: "refactor: SecretSubjectToken never appears",
			Date:    "2026-10-14",
			Added:   4200,
			Deleted: 1900,
			Files:   28,
		},
		Words: stats.Words{
			Top: []stats.WordCount{{Word: "UniqueCommitWordXYZ", Count: 42}},
			Kinds: map[string]int{
				"feat": 310,
				"fix":  210,
			},
		},
		PreviousYear: stats.YearDelta{
			Year:             2025,
			Commits:          676,
			ActiveDays:       160,
			CommitsChangePct: floatPtr(24.6),
		},
	}
}

func emptyReport() stats.Report {
	return stats.Report{
		SchemaVersion: stats.SchemaVersion,
		Year:          2026,
		Identity:      []string{"nobody@example.com"},
		Scan:          stats.Scan{Repos: 3, ReposWithCommits: 0, Projects: 0},
		Calendar:      make([]int, 365),
		Persona: stats.Persona{
			ID:     stats.PersonaSteadyShipper,
			Metric: stats.MetricCommits,
			Value:  0,
		},
		Languages: []stats.Share{},
		Projects:  []stats.Project{},
		PreviousYear: stats.YearDelta{
			Year:             2025,
			Commits:          0,
			ActiveDays:       0,
			CommitsChangePct: nil,
		},
	}
}

func tinyReport() stats.Report {
	cal := make([]int, 365)
	cal[0] = 1
	return stats.Report{
		SchemaVersion: stats.SchemaVersion,
		Year:          2026,
		Identity:      []string{"solo@example.com"},
		Scan:          stats.Scan{Repos: 1, ReposWithCommits: 1, Projects: 1},
		Totals: stats.Totals{
			Commits:      1,
			ActiveDays:   1,
			LinesAdded:   12,
			LinesDeleted: 3,
			FilesTouched: 1,
		},
		Calendar: cal,
		Months:   [12]int{1},
		LongestStreak: stats.Streak{
			Days:  1,
			Start: "2026-01-01",
			End:   "2026-01-01",
		},
		Persona: stats.Persona{
			ID:     stats.PersonaSteadyShipper,
			Metric: stats.MetricCommits,
			Value:  1,
		},
		Languages: []stats.Share{},
		Projects: []stats.Project{
			{Name: "tiny-app", Commits: 1, Percent: 100.0},
		},
		BusiestDay:    stats.Day{Date: "2026-01-01", Commits: 1},
		BiggestCommit: nil,
		PreviousYear:  stats.YearDelta{Year: 2025, CommitsChangePct: nil},
	}
}

func hostileReport() stats.Report {
	cal := make([]int, 366) // 2024 leap year
	cal[0] = 5
	cal[365] = 12
	return stats.Report{
		SchemaVersion: stats.SchemaVersion,
		Year:          2024,
		Identity:      []string{`evil"<>@example.com`},
		Scan:          stats.Scan{Repos: 5, ReposWithCommits: 4, Projects: 4},
		Totals: stats.Totals{
			Commits:      120,
			ActiveDays:   45,
			LinesAdded:   9500,
			LinesDeleted: 14250,
			FilesTouched: 88,
		},
		Calendar: cal,
		Months:   [12]int{15, 0, 10, 5, 12, 8, 9, 11, 7, 14, 9, 20},
		LongestStreak: stats.Streak{
			Days:  14,
			Start: "2024-12-01",
			End:   "2024-12-14",
		},
		Persona: stats.Persona{
			ID:     stats.PersonaCodeSurgeon,
			Metric: stats.MetricDeleteRatio,
			Value:  1.5,
		},
		Languages: []stats.Share{
			{Name: `C++ & <"Templates"> 🚀 very-long-language-name`, Lines: 5000, Percent: 55.5},
			{Name: "Go", Lines: 4000, Percent: 44.5},
		},
		Projects: []stats.Project{
			{Name: `<script>alert("xss")</script> & 🔥 super-duper-long-project-name`, Commits: 60, Percent: 50.0},
			{Name: `"Quoted" & 'Single' Repo 🚀`, Commits: 40, Percent: 33.3},
			{Name: "third_project_with_very_long_name_exceeding_limits", Commits: 20, Percent: 16.7},
			{Name: "fourth_must_not_appear", Commits: 1, Percent: 0.8},
		},
		BusiestDay: stats.Day{Date: "2024-12-31", Commits: 12},
		BiggestCommit: &stats.BigCommit{
			Hash:    "abcdef0123456789",
			Project: `<script>alert("xss")</script>`,
			Subject: `feat: <boom> & "quote" 🚀`,
			Date:    "2024-12-31",
			Added:   500,
			Deleted: 900,
			Files:   10,
		},
		Words: stats.Words{
			Top: []stats.WordCount{{Word: "boom", Count: 9}},
		},
		PreviousYear: stats.YearDelta{
			Year:             2023,
			Commits:          160,
			CommitsChangePct: floatPtr(-25.0),
		},
	}
}

func TestGoldenCards(t *testing.T) {
	cases := []struct {
		name   string
		report stats.Report
		opt    Options
	}{
		{"full", fullReport(), Options{ShowRepos: false}},
		{"full_repos", fullReport(), Options{ShowRepos: true}},
		{"empty", emptyReport(), Options{ShowRepos: false}},
		{"tiny", tinyReport(), Options{ShowRepos: false}},
		{"hostile_repos", hostileReport(), Options{ShowRepos: true}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var buf bytes.Buffer
			if err := Render(&buf, tc.report, tc.opt); err != nil {
				t.Fatalf("Render failed: %v", err)
			}
			got := buf.String()
			goldenPath := filepath.Join("testdata", tc.name+".svg")
			if *update {
				if err := os.MkdirAll("testdata", 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(goldenPath, []byte(got), 0o644); err != nil {
					t.Fatal(err)
				}
				return
			}
			wantBytes, err := os.ReadFile(goldenPath)
			if err != nil {
				t.Fatalf("reading golden %s (run with -update to create): %v", goldenPath, err)
			}
			// Git for Windows may check the golden files out with CRLF line
			// endings; they hold no \r of their own.
			want := strings.ReplaceAll(string(wantBytes), "\r\n", "\n")
			if got != want {
				t.Fatalf("SVG mismatch for %s (run `go test ./internal/card -update` if intentional)", tc.name)
			}
		})
	}
}

func assertValidSVG(t *testing.T, svg string) {
	t.Helper()
	if strings.Contains(svg, "NaN") || strings.Contains(svg, "Inf") {
		t.Fatalf("SVG contains NaN or Inf:\n%s", svg)
	}
	lower := strings.ToLower(svg)
	for _, forbidden := range []string{"<script", "<foreignobject", "http://", "https://"} {
		// Note: xmlns="http://www.w3.org/2000/svg" is required on <svg>, so allow exact SVG namespace only.
		if forbidden == "http://" {
			stripped := strings.ReplaceAll(lower, `xmlns="http://www.w3.org/2000/svg"`, "")
			if strings.Contains(stripped, "http://") {
				t.Fatalf("SVG contains external http:// reference")
			}
			continue
		}
		if strings.Contains(lower, forbidden) {
			t.Fatalf("SVG contains forbidden %q", forbidden)
		}
	}

	dec := xml.NewDecoder(strings.NewReader(svg))
	var root string
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatalf("XML parse error: %v", err)
		}
		if se, ok := tok.(xml.StartElement); ok {
			if root == "" {
				root = se.Name.Local
			}
		}
	}
	if root != "svg" {
		t.Fatalf("root element = %q, want svg", root)
	}
}

func TestWellFormedXML(t *testing.T) {
	reports := []stats.Report{fullReport(), emptyReport(), tinyReport(), hostileReport()}
	personas := []stats.Persona{
		{ID: stats.PersonaNightOwl, Metric: stats.MetricNightShare, Value: 0.42},
		{ID: stats.PersonaEarlyBird, Metric: stats.MetricMorningShare, Value: 0.31},
		{ID: stats.PersonaWeekendWarrior, Metric: stats.MetricWeekendShare, Value: 0.48},
		{ID: stats.PersonaStreakMachine, Metric: stats.MetricStreakDays, Value: 21},
		{ID: stats.PersonaCodeSurgeon, Metric: stats.MetricDeleteRatio, Value: 1.25},
		{ID: stats.PersonaSteadyShipper, Metric: stats.MetricCommits, Value: 120},
	}

	for i, r := range reports {
		for _, show := range []bool{false, true} {
			var buf bytes.Buffer
			if err := Render(&buf, r, Options{ShowRepos: show}); err != nil {
				t.Fatalf("report %d show=%v: %v", i, show, err)
			}
			assertValidSVG(t, buf.String())
		}
	}

	base := fullReport()
	for _, p := range personas {
		base.Persona = p
		var buf bytes.Buffer
		if err := Render(&buf, base, Options{ShowRepos: true}); err != nil {
			t.Fatalf("persona %s: %v", p.ID, err)
		}
		assertValidSVG(t, buf.String())
	}
}

// A year of only deletions has no "per 100 added" ratio to show: the
// persona's Value is deleted / max(added, 1), which would read as
// "150000 lines deleted per 100 added".
func TestPersonaWhyDeleteOnly(t *testing.T) {
	r := fullReport()
	r.Totals.LinesAdded, r.Totals.LinesDeleted = 0, 1500
	r.Persona = stats.Persona{ID: stats.PersonaCodeSurgeon, Metric: stats.MetricDeleteRatio, Value: 1500}
	why := formatPersonaWhy(r, i18n.CardEN)
	if strings.Contains(why, "per 100") || !strings.Contains(why, "1,500") {
		t.Errorf("why = %q", why)
	}
	var buf bytes.Buffer
	if err := Render(&buf, r, Options{}); err != nil {
		t.Fatal(err)
	}
	if s := buf.String(); strings.Contains(s, "per 100") || !strings.Contains(s, esc(why)) {
		t.Errorf("card persona line is wrong:\n%s", s)
	}
	assertValidSVG(t, buf.String())

	// With lines added, the ratio is real and stays.
	r.Totals.LinesAdded = 1000
	r.Persona.Value = 1.5
	if why := formatPersonaWhy(r, i18n.CardEN); why != "150 lines deleted per 100 added" {
		t.Errorf("why = %q", why)
	}
}

func TestPrivacy(t *testing.T) {
	r := fullReport()

	var hiddenBuf bytes.Buffer
	if err := Render(&hiddenBuf, r, Options{ShowRepos: false}); err != nil {
		t.Fatal(err)
	}
	hiddenSVG := hiddenBuf.String()

	// Note: "gitstories" appears in the footer brand, so test distinctive repo names that differ from the brand.
	r.Projects[0].Name = "secret-alpha-repo"
	r.Projects[1].Name = "secret-beta-repo"
	r.Projects[2].Name = "secret-gamma-repo"
	r.Projects[3].Name = "secret-delta-repo"
	r.BiggestCommit.Project = "secret-alpha-repo"

	hiddenBuf.Reset()
	if err := Render(&hiddenBuf, r, Options{ShowRepos: false}); err != nil {
		t.Fatal(err)
	}
	hiddenSVG = hiddenBuf.String()

	for _, p := range r.Projects {
		if strings.Contains(hiddenSVG, p.Name) {
			t.Errorf("ShowRepos=false leaked project name %q", p.Name)
		}
	}
	for _, email := range r.Identity {
		if strings.Contains(hiddenSVG, email) {
			t.Errorf("ShowRepos=false leaked email %q", email)
		}
	}
	if strings.Contains(hiddenSVG, r.BiggestCommit.Subject) {
		t.Errorf("ShowRepos=false leaked commit subject")
	}
	if strings.Contains(hiddenSVG, r.BiggestCommit.Hash) {
		t.Errorf("ShowRepos=false leaked commit hash")
	}
	for _, w := range r.Words.Top {
		if strings.Contains(hiddenSVG, w.Word) {
			t.Errorf("ShowRepos=false leaked commit word %q", w.Word)
		}
	}

	// With ShowRepos=true, top 3 projects appear, 4th does not, and secrets still never appear.
	var shownBuf bytes.Buffer
	if err := Render(&shownBuf, r, Options{ShowRepos: true}); err != nil {
		t.Fatal(err)
	}
	shownSVG := shownBuf.String()
	for i := 0; i < 3; i++ {
		if !strings.Contains(shownSVG, truncateRunes(r.Projects[i].Name, 16)) {
			t.Errorf("ShowRepos=true missing top project %d (%q)", i, r.Projects[i].Name)
		}
	}
	if strings.Contains(shownSVG, r.Projects[3].Name) {
		t.Errorf("ShowRepos=true leaked 4th project %q", r.Projects[3].Name)
	}
	for _, email := range r.Identity {
		if strings.Contains(shownSVG, email) {
			t.Errorf("ShowRepos=true leaked email %q", email)
		}
	}
	if strings.Contains(shownSVG, r.BiggestCommit.Subject) || strings.Contains(shownSVG, r.BiggestCommit.Hash) {
		t.Errorf("ShowRepos=true leaked commit subject or hash")
	}
	for _, w := range r.Words.Top {
		if strings.Contains(shownSVG, w.Word) {
			t.Errorf("ShowRepos=true leaked commit word %q", w.Word)
		}
	}
}

func TestDeterministic(t *testing.T) {
	r := fullReport()
	var a, b bytes.Buffer
	if err := Render(&a, r, Options{ShowRepos: true}); err != nil {
		t.Fatal(err)
	}
	if err := Render(&b, r, Options{ShowRepos: true}); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(a.Bytes(), b.Bytes()) {
		t.Fatalf("Render output is not deterministic")
	}
}

func TestEdgeCases(t *testing.T) {
	nan := math.NaN()
	inf := math.Inf(1)
	r := stats.Report{
		SchemaVersion: stats.SchemaVersion,
		Year:          2026,
		Calendar:      nil, // nil calendar should still render 365 empty cells
		Totals:        stats.Totals{Commits: 5, ActiveDays: 2},
		Persona:       stats.Persona{ID: "unknown_id", Metric: "", Value: nan},
		Languages: []stats.Share{
			{Name: "Weird", Lines: 10, Percent: inf},
		},
		PreviousYear: stats.YearDelta{
			Year:             2025,
			CommitsChangePct: &nan,
		},
	}

	var buf bytes.Buffer
	if err := Render(&buf, r, Options{ShowRepos: true}); err != nil {
		t.Fatalf("Render edge case failed: %v", err)
	}
	assertValidSVG(t, buf.String())

	// Also verify 1-day streak why phrasing.
	r.Persona = stats.Persona{ID: stats.PersonaStreakMachine, Metric: stats.MetricStreakDays, Value: 1}
	buf.Reset()
	if err := Render(&buf, r, Options{}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), "1 consecutive day of commits") {
		t.Fatalf("expected singular streak phrase in SVG")
	}
}
