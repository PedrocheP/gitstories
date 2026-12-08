package main

import (
	"bytes"
	"context"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/PedrocheP/gitstories/internal/stats"
	"github.com/PedrocheP/gitstories/internal/testrepo"
)

func TestJSONWithFlagsAfterPath(t *testing.T) {
	t.Setenv("GIT_CONFIG_GLOBAL", "/dev/null")
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	root := t.TempDir()
	r := testrepo.Init(t, filepath.Join(root, "a"))
	r.Commit("me@x.io", "2026-04-01T10:00:00Z", "feat: hello", map[string]string{"a.go": "a\n"})
	r.Commit("me@x.io", "2025-04-01T10:00:00Z", "old", nil)

	var out, errb bytes.Buffer
	code := run(context.Background(), []string{root, "--json", "--email", "me@x.io", "--year=2026"},
		&out, &errb, time.Date(2027, 1, 5, 0, 0, 0, 0, time.UTC))
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errb.String())
	}
	var rep stats.Report
	if err := json.Unmarshal(out.Bytes(), &rep); err != nil {
		t.Fatal(err)
	}
	if rep.SchemaVersion != stats.SchemaVersion || rep.Year != 2026 || rep.Totals.Commits != 1 || rep.PreviousYear.Commits != 1 {
		t.Fatalf("report = %+v", rep)
	}
}

func TestNoIdentityMessage(t *testing.T) {
	t.Setenv("GIT_CONFIG_GLOBAL", "/dev/null")
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	var out, errb bytes.Buffer
	if code := run(context.Background(), []string{t.TempDir()}, &out, &errb, time.Now()); code != 1 {
		t.Fatalf("exit %d", code)
	}
	if !strings.Contains(errb.String(), "--email") {
		t.Fatalf("stderr = %q", errb.String())
	}
}

func TestBadArgs(t *testing.T) {
	var out, errb bytes.Buffer
	for _, args := range [][]string{{"a", "b"}, {"--year", "26"}, {"--nope"}, {"--", "dir", "--json"}} {
		if code := run(context.Background(), args, &out, &errb, time.Now()); code != 2 {
			t.Errorf("%v: exit %d", args, code)
		}
	}
}

func TestDisplayPath(t *testing.T) {
	home := filepath.FromSlash("/home/me")
	// abs is what an absolute Unix path becomes here: on Windows it gains the
	// current drive (`C:\srv\code`).
	abs := func(p string) string {
		a, err := filepath.Abs(filepath.FromSlash(p))
		if err != nil {
			t.Fatal(err)
		}
		return a
	}
	for in, want := range map[string]string{
		"/home/me":            "~",
		"/home/me/":           "~",
		"/home/me/Projects":   filepath.FromSlash("~/Projects"),
		"/home/me/..dotdot/x": filepath.FromSlash("~/..dotdot/x"),
		"/home/me/a/../b":     filepath.FromSlash("~/b"),
		"/home/meh/x":         abs("/home/meh/x"),
		"/home/other":         abs("/home/other"), // Rel gives "../other": not "~/../other"
		"/home":               abs("/home"),       // Rel gives "..": not "~/.."
		"/srv/code":           abs("/srv/code"),
	} {
		if got := displayPath(filepath.FromSlash(in), home); got != want {
			t.Errorf("displayPath(%q) = %q, want %q", in, got, want)
		}
	}
	if got := displayPath(filepath.FromSlash("/srv/code"), ""); got != abs("/srv/code") {
		t.Errorf("no home: %q", got)
	}
}

// isOutside must work with the separator filepath.Rel uses on each system;
// a hard-coded "../" let `..\other` through on Windows as `~\..\other`.
func TestIsOutside(t *testing.T) {
	for _, tc := range []struct {
		rel  string
		sep  byte
		want bool
	}{
		{"..", '/', true},
		{"../other", '/', true},
		{"../../x", '/', true},
		{"Projects", '/', false},
		{"..config", '/', false},
		{".", '/', false},
		{"..", '\\', true},
		{`..\other`, '\\', true},
		{`..\..\x`, '\\', true},
		{`Projects\x`, '\\', false},
		{`..config\x`, '\\', false},
		{"../other", '\\', false}, // Rel on Windows never answers with "/"
	} {
		if got := isOutside(tc.rel, tc.sep); got != tc.want {
			t.Errorf("isOutside(%q, %q) = %v, want %v", tc.rel, tc.sep, got, tc.want)
		}
	}
}

// Piped output (not a terminal) gets the plain summary, never the stories.
func TestPipedOutputIsPlainText(t *testing.T) {
	t.Setenv("GIT_CONFIG_GLOBAL", "/dev/null")
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	root := t.TempDir()
	r := testrepo.Init(t, filepath.Join(root, "a"))
	r.Commit("me@x.io", "2026-04-01T10:00:00Z", "feat: hello", map[string]string{"a.go": "a\n"})

	var out, errb bytes.Buffer
	code := run(context.Background(), []string{root, "--email", "me@x.io", "--year=2026", "--autoplay"},
		&out, &errb, time.Date(2027, 1, 5, 0, 0, 0, 0, time.UTC))
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errb.String())
	}
	if s := out.String(); !strings.HasPrefix(s, "Your 2026 in git\n") || strings.Contains(s, "\x1b") {
		t.Fatalf("stdout = %q", s)
	}
}
