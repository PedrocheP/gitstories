package main

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/PedrocheP/gitstories/internal/stats"
	"github.com/PedrocheP/gitstories/internal/testrepo"
)

func TestCardScanToFileAndDefaultName(t *testing.T) {
	t.Setenv("GIT_CONFIG_GLOBAL", "/dev/null")
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")

	root := t.TempDir()
	r := testrepo.Init(t, filepath.Join(root, "alpha-project"))
	r.Commit("me@x.io", "2026-04-01T10:00:00Z", "feat: hello", map[string]string{"a.go": "package a\n"})

	work := t.TempDir()
	t.Chdir(work)

	var out, errb bytes.Buffer
	now := time.Date(2027, 1, 5, 0, 0, 0, 0, time.UTC)
	code := run(context.Background(), []string{"card", root, "--email", "me@x.io", "--year=2026"}, &out, &errb, now)
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errb.String())
	}

	defaultFile := filepath.Join(work, "gitstories-2026.svg")
	data, err := os.ReadFile(defaultFile)
	if err != nil {
		t.Fatalf("expected default file %s: %v", defaultFile, err)
	}
	svg := string(data)
	if !strings.Contains(svg, "2026 in git") {
		t.Fatalf("missing title in SVG")
	}
	if strings.Contains(svg, "alpha-project") {
		t.Fatalf("project name leaked without --show-repos")
	}

	// Explicit -o and --show-repos with flags before path.
	out.Reset()
	errb.Reset()
	explicit := filepath.Join(work, "custom.svg")
	code = run(context.Background(), []string{"card", "--show-repos", "-o", explicit, "--year", "2026", "--email", "me@x.io", root}, &out, &errb, now)
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errb.String())
	}
	data, err = os.ReadFile(explicit)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "alpha-project") {
		t.Fatalf("expected project name with --show-repos")
	}
}

func TestCardStdout(t *testing.T) {
	t.Setenv("GIT_CONFIG_GLOBAL", "/dev/null")
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")

	root := t.TempDir()
	r := testrepo.Init(t, filepath.Join(root, "repo"))
	r.Commit("me@x.io", "2026-06-15T23:30:00Z", "feat: night", map[string]string{"main.go": "package main\n"})

	var out, errb bytes.Buffer
	code := run(context.Background(), []string{"card", root, "--email", "me@x.io", "--year", "2026", "-o", "-"},
		&out, &errb, time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC))
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errb.String())
	}
	if !strings.HasPrefix(out.String(), "<svg ") || !strings.Contains(out.String(), "</svg>") {
		t.Fatalf("expected pure SVG on stdout, got %q", out.String())
	}
}

func TestCardInputFileAndStdin(t *testing.T) {
	rep := stats.Report{
		SchemaVersion: stats.SchemaVersion,
		Year:          2026,
		Scan:          stats.Scan{Repos: 2, Projects: 2},
		Totals:        stats.Totals{Commits: 42, ActiveDays: 10, LinesAdded: 300, LinesDeleted: 50, FilesTouched: 8},
		Calendar:      make([]int, 365),
		Persona:       stats.Persona{ID: stats.PersonaSteadyShipper, Metric: stats.MetricCommits, Value: 42},
		Projects:      []stats.Project{{Name: "from-json-proj", Commits: 42, Percent: 100}},
	}
	raw, err := json.Marshal(rep)
	if err != nil {
		t.Fatal(err)
	}

	jsonPath := filepath.Join(t.TempDir(), "report.json")
	if err := os.WriteFile(jsonPath, raw, 0o644); err != nil {
		t.Fatal(err)
	}

	// --input FILE -o -
	var out, errb bytes.Buffer
	code := runCardIO(context.Background(), []string{"--input", jsonPath, "--show-repos", "-o", "-"},
		strings.NewReader(""), &out, &errb, time.Now())
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errb.String())
	}
	if !strings.Contains(out.String(), "from-json-proj") || !strings.Contains(out.String(), "42 commits shipped") {
		t.Fatalf("unexpected SVG output from --input FILE")
	}

	// --input - (stdin)
	out.Reset()
	errb.Reset()
	code = runCardIO(context.Background(), []string{"--input", "-", "-o", "-"},
		bytes.NewReader(raw), &out, &errb, time.Now())
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errb.String())
	}
	if !strings.Contains(out.String(), "2026 in git") || strings.Contains(out.String(), "from-json-proj") {
		t.Fatalf("unexpected SVG output from --input -")
	}
}

func TestCardRejectsBadSchemaAndArgs(t *testing.T) {
	t.Setenv("GIT_CONFIG_GLOBAL", "/dev/null")
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")

	badSchema, _ := json.Marshal(stats.Report{SchemaVersion: stats.SchemaVersion + 1, Year: 2026})
	badPath := filepath.Join(t.TempDir(), "bad.json")
	if err := os.WriteFile(badPath, badSchema, 0o644); err != nil {
		t.Fatal(err)
	}

	var out, errb bytes.Buffer
	if code := runCardIO(context.Background(), []string{"--input", badPath, "-o", "-"},
		strings.NewReader(""), &out, &errb, time.Now()); code != 1 {
		t.Fatalf("bad schema exit = %d, want 1", code)
	}
	if !strings.Contains(errb.String(), "schema_version") {
		t.Fatalf("expected schema_version error, got %q", errb.String())
	}

	// Malformed JSON.
	errb.Reset()
	if code := runCardIO(context.Background(), []string{"--input", "-", "-o", "-"},
		strings.NewReader("{not json"), &out, &errb, time.Now()); code != 1 {
		t.Fatalf("malformed json exit = %d, want 1", code)
	}

	// --help exits 0.
	out.Reset()
	errb.Reset()
	if code := run(context.Background(), []string{"card", "--help"}, &out, &errb, time.Now()); code != 0 {
		t.Fatalf("--help exit = %d, want 0", code)
	}

	// Bad args exit 2.
	for _, args := range [][]string{
		{"card", "a", "b"},
		{"card", "--year", "26"},
		{"card", "--nope"},
		{"card", "--input", badPath, "extra-dir"},
	} {
		errb.Reset()
		if code := run(context.Background(), args, &out, &errb, time.Now()); code != 2 {
			t.Errorf("%v: exit %d, want 2", args, code)
		}
	}

	// Missing identity exits 1.
	errb.Reset()
	if code := run(context.Background(), []string{"card", t.TempDir()}, &out, &errb, time.Now()); code != 1 {
		t.Fatalf("missing identity exit = %d, want 1", code)
	}
	if !strings.Contains(errb.String(), "--email") {
		t.Fatalf("expected --email hint, got %q", errb.String())
	}
}

func TestCardInputRejectsScanFlags(t *testing.T) {
	for _, args := range [][]string{{"--input", "x.json", "--year", "2025"}, {"--email", "a@b.c", "--input", "x.json"}} {
		var out, errb bytes.Buffer
		if code := runCardIO(context.Background(), args, strings.NewReader(""), &out, &errb, time.Now()); code != 2 {
			t.Errorf("%v: exit %d, want 2", args, code)
		}
		if !strings.Contains(errb.String(), "--input") {
			t.Errorf("%v: stderr = %q", args, errb.String())
		}
	}
}
