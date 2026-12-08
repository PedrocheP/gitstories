package stats

import "testing"

// A year where every commit only touches binary files / mode changes / empty
// files has no changed lines, so there is no "biggest commit" to show.
func TestBiggestCommitIgnoresZeroLineCommits(t *testing.T) {
	r := Compute([]Commit{
		c("a", "2026-03-01 10:00", 0, "add logo", File{Path: "logo.png", Binary: true}),
		c("b", "2026-03-02 10:00", 0, "chmod", File{Path: "run.sh"}),
		c("c", "2026-03-03 10:00", 0, "empty file", File{Path: "empty.txt"}),
	}, 2026)
	if r.BiggestCommit != nil {
		t.Fatalf("BiggestCommit = %+v, want nil when no commit changed lines", *r.BiggestCommit)
	}
}

func TestBiggestCommitZeroLineCommitNeverWinsTie(t *testing.T) {
	r := Compute([]Commit{
		// Hash "a" sorts first, so it would win any tie.
		c("a", "2026-03-01 10:00", 0, "logo", File{Path: "logo.png", Binary: true}),
		c("b", "2026-03-02 10:00", 0, "real", File{Path: "main.go", Added: 3, Deleted: 1}),
	}, 2026)
	if r.BiggestCommit == nil || r.BiggestCommit.Hash != "b" || r.BiggestCommit.Added != 3 || r.BiggestCommit.Deleted != 1 {
		t.Fatalf("BiggestCommit = %+v, want commit b (+3/-1)", r.BiggestCommit)
	}
}
