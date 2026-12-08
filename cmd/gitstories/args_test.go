package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"runtime/debug"
	"strings"
	"testing"

	"github.com/PedrocheP/gitstories/internal/stats"
	"github.com/PedrocheP/gitstories/internal/testrepo"
)

func TestParseArgs(t *testing.T) {
	for _, tc := range []struct {
		args       []string
		positional []string
		emails     []string
		out        string
		asJSON     bool
	}{
		{args: []string{"dir", "--json"}, positional: []string{"dir"}, asJSON: true},
		{args: []string{"--json", "dir"}, positional: []string{"dir"}, asJSON: true},
		{args: []string{"a", "--json", "b"}, positional: []string{"a", "b"}, asJSON: true},
		// "--" in a flag position ends the flags.
		{args: []string{"--", "dir", "--json"}, positional: []string{"dir", "--json"}},
		{args: []string{"dir", "--", "--json"}, positional: []string{"dir", "--json"}},
		{args: []string{"--json", "--", "-x"}, positional: []string{"-x"}, asJSON: true},
		{args: []string{"--year=2026", "--", "dir"}, positional: []string{"dir"}},
		// "--" right after a flag that takes a value is that value.
		{args: []string{"--email", "--", "dir", "--json"}, positional: []string{"dir"}, emails: []string{"--"}, asJSON: true},
		{args: []string{"dir", "-email", "--", "--json"}, positional: []string{"dir"}, emails: []string{"--"}, asJSON: true},
		{args: []string{"-o", "--", "dir", "--json"}, positional: []string{"dir"}, out: "--", asJSON: true},
		{args: []string{"--email", "--", "--", "--json"}, positional: []string{"--json"}, emails: []string{"--"}},
		{args: []string{"--email=--", "--", "--json"}, positional: []string{"--json"}, emails: []string{"--"}},
	} {
		fs := flag.NewFlagSet("t", flag.ContinueOnError)
		fs.SetOutput(io.Discard)
		fs.Int("year", 0, "")
		asJSON := fs.Bool("json", false, "")
		out := fs.String("o", "", "")
		var emails emailList
		fs.Var(&emails, "email", "")
		got, err := parseArgs(fs, tc.args)
		if err != nil {
			t.Errorf("%q: %v", tc.args, err)
			continue
		}
		if !reflect.DeepEqual(got, tc.positional) || !reflect.DeepEqual([]string(emails), tc.emails) ||
			*out != tc.out || *asJSON != tc.asJSON {
			t.Errorf("%q: positional %q emails %q -o %q json %v; want %q %q %q %v",
				tc.args, got, emails, *out, *asJSON, tc.positional, tc.emails, tc.out, tc.asJSON)
		}
	}
}

// `--email -- dir --json` used to treat "--" as the end of the flags, so
// "--json" became a second path and the command failed with the usage text.
func TestEmailValueIsNotTheTerminator(t *testing.T) {
	t.Setenv("GIT_CONFIG_GLOBAL", "/dev/null")
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	root := t.TempDir()
	r := testrepo.Init(t, filepath.Join(root, "a"))
	r.Commit("me@x.io", "2026-04-01T10:00:00Z", "feat: hello", nil)

	code, out, errs := runArgs(t, "--email", "--", root, "--json", "--email", "me@x.io", "--year=2026")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errs)
	}
	var rep stats.Report
	if err := json.Unmarshal([]byte(out), &rep); err != nil {
		t.Fatalf("not JSON (%v): %q", err, out)
	}
	if rep.Totals.Commits != 1 {
		t.Fatalf("commits = %d", rep.Totals.Commits)
	}
}

func TestExpandHome(t *testing.T) {
	home := filepath.FromSlash("/home/me")
	for _, tc := range []struct {
		in      string
		windows bool
		want    string
	}{
		{"~", false, home},
		{"~/", false, home},
		{"~/Projects", false, filepath.Join(home, "Projects")},
		{"~/Projects/x/", false, filepath.Join(home, "Projects", "x")},
		{"~\\Projects", false, "~\\Projects"}, // a backslash is a file name character on Unix
		{"~\\Projects", true, filepath.Join(home, "Projects")},
		{"~\\", true, home},
		{"~/Projects", true, filepath.Join(home, "Projects")},
		{"~user/Projects", false, "~user/Projects"},
		{"~user\\Projects", true, "~user\\Projects"},
		{"~x", true, "~x"},
		{"~~", false, "~~"},
		{"a/~/b", false, "a/~/b"},
		{"./~", false, "./~"},
		{"", false, ""},
		{"-", false, "-"},
		{filepath.FromSlash("/abs/path"), true, filepath.FromSlash("/abs/path")},
	} {
		if got := expandHome(tc.in, home, tc.windows); got != tc.want {
			t.Errorf("expandHome(%q, windows=%v) = %q, want %q", tc.in, tc.windows, got, tc.want)
		}
	}
	if got := expandHome("~/x", "", false); got != "~/x" {
		t.Errorf("unknown home: %q", got)
	}
}

// PowerShell and cmd.exe hand "~/Projects" to gitstories as typed; so does
// any shell when it is quoted. The path, --input and -o all expand it.
func TestTildeArguments(t *testing.T) {
	home := fakeHome(t, "empty")
	sep := "/"
	if runtime.GOOS == "windows" {
		sep = `\`
	}
	for _, arg := range []string{"~/empty", "~" + sep + "empty"} {
		code, out, errs := runArgs(t, arg, "--email", "me@x.io", "--year=2026")
		if code != 0 || errs != "" {
			t.Fatalf("%s: exit %d, stderr %q", arg, code, errs)
		}
		if want := "No git repositories found under " + filepath.FromSlash("~/empty") + "."; !strings.HasPrefix(out, want) {
			t.Fatalf("%s: stdout = %q, want prefix %q", arg, out, want)
		}
	}

	raw, err := json.Marshal(stats.Report{SchemaVersion: stats.SchemaVersion, Year: 2026, Calendar: make([]int, 365)})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(home, "r.json"), raw, 0o644); err != nil {
		t.Fatal(err)
	}
	code, out, errs := runArgs(t, "card", "--input", "~/r.json", "-o", "~"+sep+"empty/c.svg")
	if code != 0 {
		t.Fatalf("card: exit %d: %s", code, errs)
	}
	svg, err := os.ReadFile(filepath.Join(home, "empty", "c.svg"))
	if err != nil || !bytes.HasPrefix(svg, []byte("<svg")) {
		t.Fatalf("card not written under home (%v); stdout %q", err, out)
	}
}

func TestPickVersion(t *testing.T) {
	withVersion := func(v string) *debug.BuildInfo {
		return &debug.BuildInfo{Main: debug.Module{Path: "github.com/PedrocheP/gitstories", Version: v}}
	}
	for _, tc := range []struct {
		v    string
		info *debug.BuildInfo
		ok   bool
		want string
	}{
		{"v1.2.3", withVersion("v9.9.9"), true, "v1.2.3"}, // ldflags win
		{"dev", withVersion("v1.0.0"), true, "v1.0.0"},    // go install …@v1.0.0
		{"dev", withVersion("v0.0.0-20261201120000-abcdef123456"), true, "v0.0.0-20261201120000-abcdef123456"},
		{"dev", withVersion("(devel)"), true, "dev"}, // go build in a checkout
		{"dev", withVersion(""), true, "dev"},
		{"dev", nil, false, "dev"},
		{"dev", withVersion("v1.0.0"), false, "dev"},
	} {
		if got := pickVersion(tc.v, tc.info, tc.ok); got != tc.want {
			t.Errorf("pickVersion(%q, %+v, %v) = %q, want %q", tc.v, tc.info, tc.ok, got, tc.want)
		}
	}
	// The real binary under test prints something non-empty.
	if code, out, _ := runArgs(t, "--version"); code != 0 || !strings.HasPrefix(out, "gitstories ") || len(strings.TrimSpace(out)) <= len("gitstories") {
		t.Fatalf("--version: %d %q", code, out)
	}
}
