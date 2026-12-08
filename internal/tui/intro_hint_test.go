package tui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/PedrocheP/gitstories/internal/stats"
)

// With one or two repos found, the intro says how to point at a bigger
// folder; with more, it stays quiet (and the sample goldens do not change).
func TestIntroFewReposHint(t *testing.T) {
	for _, tc := range []struct {
		repos int
		want  string // "" = no hint
	}{
		{0, ""},
		{1, "Only 1 repo found in ~/Projects. Have more? Run: gitstories ~/Projects"},
		{2, "Only 2 repos found in ~/Projects. Have more? Run: gitstories ~/Projects"},
		{3, ""},
		{12, ""},
	} {
		r := sampleReport()
		r.Scan = stats.Scan{Repos: tc.repos, ReposWithCommits: min(tc.repos, 1), Projects: tc.repos}
		for _, sz := range [][2]int{{80, 24}, {120, 40}, {200, 60}} {
			out := ansi.Strip(sized(newTest(r, Options{Static: true}), sz[0], sz[1]).Render())
			if tc.want == "" {
				if strings.Contains(out, "Have more?") {
					t.Errorf("repos=%d %v: unexpected hint:\n%s", tc.repos, sz, out)
				}
				continue
			}
			if !strings.Contains(out, tc.want) {
				t.Errorf("repos=%d %v: intro lacks %q:\n%s", tc.repos, sz, tc.want, out)
			}
		}
	}
}

func TestIntroFewReposHintIsHarmless(t *testing.T) {
	r := sampleReport()
	r.Scan = stats.Scan{Repos: 1, ReposWithCommits: 1, Projects: 1}
	out := sized(newTest(r, Options{Static: true, Root: "~/\x1b[2Jx"}), 120, 40).Render()
	if strings.Contains(out, "\x1b[2J") {
		t.Fatalf("root reaches the terminal raw: %q", out)
	}
}
