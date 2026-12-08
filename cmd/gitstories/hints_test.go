package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/PedrocheP/gitstories/internal/testrepo"
)

var hintsNow = time.Date(2027, 1, 5, 0, 0, 0, 0, time.UTC)

// fakeHome points userHomeDir at a throw-away home with the given folders.
func fakeHome(t *testing.T, folders ...string) string {
	t.Helper()
	t.Setenv("GIT_CONFIG_GLOBAL", "/dev/null")
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	home := t.TempDir()
	for _, f := range folders {
		if err := os.MkdirAll(filepath.Join(home, f), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	old := userHomeDir
	userHomeDir = func() (string, error) { return home, nil }
	t.Cleanup(func() { userHomeDir = old })
	return home
}

func runArgs(t *testing.T, args ...string) (int, string, string) {
	t.Helper()
	var out, errb bytes.Buffer
	code := run(context.Background(), args, &out, &errb, hintsNow)
	return code, out.String(), errb.String()
}

func TestNoReposFoundNoCodeFolders(t *testing.T) {
	home := fakeHome(t)
	empty := filepath.Join(home, "empty")
	if err := os.Mkdir(empty, 0o755); err != nil {
		t.Fatal(err)
	}
	code, out, errs := runArgs(t, empty, "--email", "me@x.io", "--year=2026")
	if code != 0 || errs != "" {
		t.Fatalf("exit %d, stderr %q", code, errs)
	}
	want := "No git repositories found under " + filepath.FromSlash("~/empty") + ". Point gitstories at the folder where you keep your code, for example: gitstories ~/Projects\n"
	if out != want {
		t.Fatalf("stdout = %q, want %q", out, want)
	}
}

func TestNoReposFoundListsExistingCodeFolders(t *testing.T) {
	home := fakeHome(t, "Projects", "dev", "Music")
	empty := filepath.Join(home, "empty")
	if err := os.Mkdir(empty, 0o755); err != nil {
		t.Fatal(err)
	}
	code, out, _ := runArgs(t, empty, "--email", "me@x.io", "--year=2026")
	if code != 0 {
		t.Fatalf("exit %d", code)
	}
	want := "No git repositories found under " + filepath.FromSlash("~/empty") + ". Point gitstories at the folder where you keep your code, for example:\n" +
		"  gitstories ~/Projects\n  gitstories ~/dev\n"
	if out != want {
		t.Fatalf("stdout = %q, want %q", out, want)
	}
	if strings.Contains(out, "Music") || strings.Contains(out, home) {
		t.Fatalf("stdout leaks other folders: %q", out)
	}
}

func TestNoReposFoundSkipsTheScannedFolder(t *testing.T) {
	home := fakeHome(t, "Projects", "code")
	_, out, _ := runArgs(t, filepath.Join(home, "Projects"), "--email", "me@x.io")
	if strings.Contains(out, "gitstories ~/Projects") || !strings.Contains(out, "gitstories ~/code") {
		t.Fatalf("stdout = %q", out)
	}
}

func TestReposFoundButNoCommits(t *testing.T) {
	home := fakeHome(t)
	root := filepath.Join(home, "code")
	for _, n := range []string{"a", "b"} {
		r := testrepo.Init(t, filepath.Join(root, n))
		r.Commit("me@x.io", "2020-04-01T10:00:00Z", "old", map[string]string{"a.go": "a\n"})
	}
	code, out, errs := runArgs(t, root, "--email", "me@x.io", "--year=1999")
	if code != 0 || errs != "" {
		t.Fatalf("exit %d, stderr %q", code, errs)
	}
	want := "Found 2 repositories under " + filepath.FromSlash("~/code") + ", but none have commits by me@x.io in 1999.\n" +
		"  - Your git email is shown by `git config user.email`.\n" +
		"  - Add other addresses with --email you@other.com.\n" +
		"  - Try another year with --year 1998.\n"
	if out != want {
		t.Fatalf("stdout = %q, want %q", out, want)
	}
	if strings.Contains(out, "No git repositories") {
		t.Fatalf("wrong message: %q", out)
	}
}

func TestOneRepoFoundButNoCommits(t *testing.T) {
	home := fakeHome(t)
	root := filepath.Join(home, "one")
	r := testrepo.Init(t, filepath.Join(root, "a"))
	r.Commit("me@x.io", "2020-04-01T10:00:00Z", "old", map[string]string{"a.go": "a\n"})
	_, out, _ := runArgs(t, root, "--email", "me@x.io", "--year=2026")
	if !strings.HasPrefix(out, "Found 1 repository under "+filepath.FromSlash("~/one")+", but it has no commits by me@x.io in 2026.\n") {
		t.Fatalf("stdout = %q", out)
	}
}

func TestMissingFolder(t *testing.T) {
	fakeHome(t)
	missing := filepath.Join(t.TempDir(), "no")
	for _, args := range [][]string{{missing, "--email", "a@b.c"}, {"card", missing, "--email", "a@b.c"}} {
		code, out, errs := runArgs(t, args...)
		if code != 1 || out != "" || errs != "No such folder: "+missing+"\n" {
			t.Errorf("%v: exit %d stdout %q stderr %q", args, code, out, errs)
		}
	}
}

func TestPathIsAFile(t *testing.T) {
	fakeHome(t)
	file := filepath.Join(t.TempDir(), "notes.txt")
	if err := os.WriteFile(file, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{file, "--email", "a@b.c"}, {"card", file, "--email", "a@b.c"}} {
		code, _, errs := runArgs(t, args...)
		if code != 1 || errs != file+" is a file, not a folder\n" {
			t.Errorf("%v: exit %d stderr %q", args, code, errs)
		}
	}
}

func TestFolderMessagesAreHarmless(t *testing.T) {
	fakeHome(t)
	evilPath := filepath.Join(t.TempDir(), evilName())
	var out, errb bytes.Buffer
	if code := run(context.Background(), []string{evilPath}, &out, &errb, hintsNow); code != 1 {
		t.Fatalf("exit %d", code)
	}
	assertHarmless(t, "no such folder", &out, &errb)
	if !strings.HasPrefix(errb.String(), "No such folder: ") {
		t.Fatalf("stderr = %q", errb.String())
	}
}

func TestHelpHasExamplesAndAutoplay(t *testing.T) {
	for _, tc := range []struct {
		args []string
		want []string
	}{
		{[]string{"--help"}, []string{
			"Examples:", "gitstories ~/Projects\n", "gitstories ~/Projects --year 2025",
			"gitstories ~/Projects --email me@work.com", "gitstories card ~/Projects -o card.svg",
			"--autoplay", "Without a path, only the current folder is scanned.",
			"--year N", "--email ADDR", "--json", "--version", // existing content stays
		}},
		{[]string{"card", "--help"}, []string{
			"Examples:", "gitstories card ~/Projects -o card.svg",
			"Without a path, only the current folder is scanned.",
			"--show-repos", "--input FILE", // existing content stays
		}},
	} {
		code, _, errs := runArgs(t, tc.args...)
		if code != 0 {
			t.Fatalf("%v: exit %d", tc.args, code)
		}
		for _, w := range tc.want {
			if !strings.Contains(errs, w) {
				t.Errorf("%v: help lacks %q:\n%s", tc.args, w, errs)
			}
		}
	}
}
