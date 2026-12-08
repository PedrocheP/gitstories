package main

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/PedrocheP/gitstories/internal/stats"
	"github.com/PedrocheP/gitstories/internal/testrepo"
)

// evil is text a folder name, a user.email or git's stderr could carry: it
// clears the screen, rings the bell and opens an 8-bit CSI.
const evil = "e\x1b[2Jv\x07il\u009bx"

// evilName is evil as a file or folder name. Windows refuses control
// characters below 0x20 in names, so there only the 8-bit CSI (U+009B) is
// left; the other systems take evil as it is.
func evilName() string {
	if runtime.GOOS != "windows" {
		return evil
	}
	return strings.Map(func(r rune) rune {
		if r < 0x20 {
			return -1
		}
		return r
	}, evil)
}

func assertHarmless(t *testing.T, what string, outs ...*bytes.Buffer) {
	t.Helper()
	for _, b := range outs {
		if s := b.String(); strings.ContainsAny(s, "\x1b\x07\u009b") {
			t.Errorf("%s passes control characters to the terminal: %q", what, s)
		}
	}
}

func TestSafe(t *testing.T) {
	for in, want := range map[string]string{
		"plain ~/Projects/é": "plain ~/Projects/é",
		evil:                 "e [2Jv il x",
		"a\nb\tc\r":          "a b c ",
		"bad \xff byte":      "bad � byte",
	} {
		if got := safe(in); got != want {
			t.Errorf("safe(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestHostileTextIsHarmlessCLI(t *testing.T) {
	t.Setenv("GIT_CONFIG_GLOBAL", "/dev/null")
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	now := time.Date(2027, 1, 5, 0, 0, 0, 0, time.UTC)
	ctx := context.Background()
	root := filepath.Join(t.TempDir(), evilName())

	// A repo with only an old commit (so the "no commits" message prints the
	// folder and the emails) and a broken one (so a warning prints its path
	// and git's stderr, which echoes the bad gitdir).
	old := testrepo.Init(t, filepath.Join(root, "old"))
	old.Commit("me@x.io", "2020-04-01T10:00:00Z", "old", map[string]string{"a.go": "a\n"})
	bad := filepath.Join(root, "bad"+evilName())
	if err := os.MkdirAll(bad, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(bad, ".git"), []byte("gitdir: /nonexistent/"+evil+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	var out, errb bytes.Buffer
	if code := run(ctx, []string{root, "--email", "me@x.io", "--email", evil, "--year=2026"}, &out, &errb, now); code != 0 {
		t.Fatalf("exit %d: %q", code, errb.String())
	}
	if !strings.Contains(errb.String(), "warning: skipped") || !strings.Contains(out.String(), "no commits by") {
		t.Fatalf("setup did not reach the warning and the no-commits message: %q %q", out.String(), errb.String())
	}
	assertHarmless(t, "no commits + warning", &out, &errb)

	// An error that names the folder.
	out.Reset()
	errb.Reset()
	if code := run(ctx, []string{filepath.Join(root, "missing"), "--email", "me@x.io"}, &out, &errb, now); code != 1 {
		t.Fatalf("exit %d: %q", code, errb.String())
	}
	assertHarmless(t, "scan error", &out, &errb)

	// card: the same scan, a missing --input, a bad -o and a good -o.
	out.Reset()
	errb.Reset()
	if code := run(ctx, []string{"card", root, "--email", "me@x.io", "--year=2026", "-o", "-"}, &out, &errb, now); code != 0 {
		t.Fatalf("exit %d: %q", code, errb.String())
	}
	assertHarmless(t, "card warning", &errb) // stdout is the SVG, escaped by the card package

	out.Reset()
	errb.Reset()
	if code := run(ctx, []string{"card", "--input", filepath.Join(root, "missing.json")}, &out, &errb, now); code != 1 {
		t.Fatalf("exit %d: %q", code, errb.String())
	}
	assertHarmless(t, "card --input error", &out, &errb)

	raw, err := json.Marshal(stats.Report{SchemaVersion: stats.SchemaVersion, Year: 2026, Calendar: make([]int, 365)})
	if err != nil {
		t.Fatal(err)
	}
	input := filepath.Join(t.TempDir(), "r.json")
	if err := os.WriteFile(input, raw, 0o644); err != nil {
		t.Fatal(err)
	}
	for _, target := range []string{filepath.Join(root, "no-such-dir", "c.svg"), filepath.Join(root, "card"+evil+".svg")} {
		out.Reset()
		errb.Reset()
		run(ctx, []string{"card", "--input", input, "-o", target}, &out, &errb, now)
		if out.Len()+errb.Len() == 0 {
			t.Fatalf("-o %q printed nothing", target)
		}
		assertHarmless(t, "card -o", &out, &errb)
	}
}

// The plain summary says how many projects had commits this year, apart
// from the repos scanned (which include inactive ones).
func TestPipedSummaryCountsActiveProjects(t *testing.T) {
	t.Setenv("GIT_CONFIG_GLOBAL", "/dev/null")
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	root := t.TempDir()
	a := testrepo.Init(t, filepath.Join(root, "a"))
	a.Commit("me@x.io", "2026-04-01T10:00:00Z", "feat: hello", map[string]string{"a.go": "a\n"})
	b := testrepo.Init(t, filepath.Join(root, "b"))
	b.Commit("me@x.io", "2021-04-01T10:00:00Z", "old", map[string]string{"b.go": "b\n"})

	var out, errb bytes.Buffer
	if code := run(context.Background(), []string{root, "--email", "me@x.io", "--year=2026"}, &out, &errb, time.Now()); code != 0 {
		t.Fatalf("exit %d: %s", code, errb.String())
	}
	if !strings.Contains(out.String(), "across 1 projects (2 repos scanned)") {
		t.Fatalf("stdout = %q", out.String())
	}
}
