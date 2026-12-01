package gitlog

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/PedrocheP/gitstories/internal/testrepo"
)

var ctx = context.Background()

func mustInspect(t *testing.T, dir string) Info {
	t.Helper()
	info, err := Inspect(ctx, dir)
	if err != nil {
		t.Fatal(err)
	}
	return info
}

func mustLog(t *testing.T, info Info, emails ...string) []Commit {
	t.Helper()
	cs, err := Log(ctx, info, emails, 2025, 2026)
	if err != nil {
		t.Fatal(err)
	}
	return cs
}

func TestLogFiltersAuthorYearAndMerges(t *testing.T) {
	r := testrepo.Init(t, t.TempDir())
	r.Commit("me@x.io", "2024-06-01T10:00:00Z", "too old", map[string]string{"a.go": "1\n"})
	r.Commit("me@x.io", "2026-03-01T23:15:00+01:00", "mine", map[string]string{"a.go": "1\n2\n3\n"})
	r.Commit("other@x.io", "2026-03-02T10:00:00Z", "theirs", map[string]string{"b.go": "1\n"})
	r.Commit("ME@X.IO", "2026-03-03T10:00:00Z", "upper case email", map[string]string{"c.go": "1\n"})
	r.Commit("notme@x.io.evil", "2026-03-03T11:00:00Z", "substring email", nil)
	r.Git("checkout", "-q", "-b", "side", "HEAD~1")
	r.Commit("me@x.io", "2026-03-04T10:00:00Z", "on a branch", map[string]string{"d.go": "1\n"})
	r.Git("checkout", "-q", "main")
	testrepo.Run(t, r.Dir, []string{"GIT_AUTHOR_EMAIL=me@x.io", "GIT_AUTHOR_DATE=2026-03-05T10:00:00Z"},
		"merge", "-q", "--no-ff", "-m", "merge side", "side")

	cs := mustLog(t, mustInspect(t, r.Dir), "me@x.io")
	got := map[string]Commit{}
	for _, c := range cs {
		got[c.Subject] = c
	}
	if len(cs) != 3 {
		t.Fatalf("got %d commits: %v", len(cs), got)
	}
	for _, s := range []string{"mine", "upper case email", "on a branch"} {
		if _, ok := got[s]; !ok {
			t.Errorf("missing %q", s)
		}
	}
	m := got["mine"]
	if _, off := m.When.Zone(); off != 3600 || m.When.Hour() != 23 {
		t.Errorf("time zone lost: %v", m.When)
	}
	if len(m.Files) != 1 || m.Files[0] != (File{Path: "a.go", Added: 2}) {
		t.Errorf("files = %+v", m.Files)
	}
}

func TestLogLocalYearBoundary(t *testing.T) {
	r := testrepo.Init(t, t.TempDir())
	// 31 Dec 2024 23:30 in Los Angeles = 1 Jan 2025 in UTC: it is a 2024 commit.
	r.Commit("me@x.io", "2024-12-31T23:30:00-08:00", "la nye", nil)
	// 1 Jan 2025 00:30 in Madrid = 31 Dec 2024 in UTC: it is a 2025 commit.
	r.Commit("me@x.io", "2025-01-01T00:30:00+01:00", "madrid ny", nil)
	cs := mustLog(t, mustInspect(t, r.Dir), "me@x.io")
	if len(cs) != 1 || cs[0].Subject != "madrid ny" {
		t.Fatalf("got %+v", cs)
	}
}

func TestMailmap(t *testing.T) {
	r := testrepo.Init(t, t.TempDir())
	r.Commit("old@work.com", "2026-01-01T10:00:00Z", "old address", map[string]string{"a": "1\n"})
	r.Commit("me@x.io", "2026-01-02T10:00:00Z", "add mailmap",
		map[string]string{".mailmap": "Me <me@x.io> <old@work.com>\n"})
	cs := mustLog(t, mustInspect(t, r.Dir), "me@x.io")
	if len(cs) != 2 {
		t.Fatalf("mailmap not applied: %+v", cs)
	}
	for _, c := range cs {
		if c.Email != "me@x.io" {
			t.Errorf("email = %s", c.Email)
		}
	}
}

func TestRenamesBinaryAndStash(t *testing.T) {
	r := testrepo.Init(t, t.TempDir())
	r.Commit("me@x.io", "2026-01-01T10:00:00Z", "add", map[string]string{
		"src/old/big.go": testrepo.Lines(50, "x"),
		"img.bin":        "\x00\x01\x02",
	})
	r.Git("mv", "src/old", "src/new")
	r.Commit("me@x.io", "2026-01-02T10:00:00Z", "move", nil)
	if err := os.WriteFile(filepath.Join(r.Dir, "img.bin"), []byte("\x00\x09"), 0o644); err != nil {
		t.Fatal(err)
	}
	testrepo.Run(t, r.Dir, []string{"GIT_AUTHOR_EMAIL=me@x.io"}, "stash", "-q")

	cs := mustLog(t, mustInspect(t, r.Dir), "me@x.io")
	if len(cs) != 2 {
		t.Fatalf("stash must not count: %d commits", len(cs))
	}
	move := cs[0]
	if len(move.Files) != 1 || move.Files[0] != (File{Path: "src/new/big.go"}) {
		t.Errorf("rename = %+v", move.Files)
	}
	var bin bool
	for _, f := range cs[1].Files {
		bin = bin || (f.Path == "img.bin" && f.Binary)
	}
	if !bin {
		t.Errorf("binary not detected: %+v", cs[1].Files)
	}
}

func TestShallowBoundaryHasNoFiles(t *testing.T) {
	src := testrepo.Init(t, t.TempDir())
	src.Commit("me@x.io", "2026-01-01T10:00:00Z", "one", map[string]string{"a.go": testrepo.Lines(100, "a")})
	src.Commit("me@x.io", "2026-01-02T10:00:00Z", "two", map[string]string{"b.go": "b\n"})
	src.Commit("me@x.io", "2026-01-03T10:00:00Z", "three", map[string]string{"c.go": "c\n"})
	dst := filepath.Join(t.TempDir(), "shallow")
	testrepo.Run(t, ".", nil, "clone", "-q", "--depth=2", "file://"+src.Dir, dst)

	info := mustInspect(t, dst)
	if !info.Shallow || len(info.Boundary) != 1 || Roots(ctx, info) != nil {
		t.Fatalf("info = %+v", info)
	}
	cs := mustLog(t, info, "me@x.io")
	if len(cs) != 2 {
		t.Fatalf("got %d commits", len(cs))
	}
	for _, c := range cs {
		if c.Subject == "two" && c.Files != nil {
			t.Errorf("boundary commit should have unknown files, got %+v", c.Files)
		}
		if c.Subject == "three" && len(c.Files) != 1 {
			t.Errorf("normal commit lost its files: %+v", c.Files)
		}
	}
}

func TestInspectWorktreeAndRemote(t *testing.T) {
	r := testrepo.Init(t, t.TempDir())
	root := r.Commit("me@x.io", "2026-01-01T10:00:00Z", "init", nil)
	r.Git("remote", "add", "origin", "git@github.com:me/thing.git")
	r.Git("config", "user.email", "Me@Work.com")
	wt := filepath.Join(t.TempDir(), "wt")
	r.Git("worktree", "add", "-q", wt)

	a, b := mustInspect(t, r.Dir), mustInspect(t, wt)
	if a.CommonDir != b.CommonDir {
		t.Errorf("worktree common dir %s != %s", b.CommonDir, a.CommonDir)
	}
	if a.Remote != "git@github.com:me/thing.git" || a.Email != "me@work.com" {
		t.Errorf("info = %+v", a)
	}
	if roots := Roots(ctx, a); len(roots) != 1 || roots[0] != root {
		t.Errorf("roots = %v, want %s", roots, root)
	}
	if !a.Main || b.Main {
		t.Errorf("main worktree flags: %v %v", a.Main, b.Main)
	}
}

func TestEmptyRepo(t *testing.T) {
	r := testrepo.Init(t, t.TempDir())
	info := mustInspect(t, r.Dir)
	if cs := mustLog(t, info, "me@x.io"); len(cs) != 0 {
		t.Fatalf("got %+v", cs)
	}
}

func TestOddPathsAndRenames(t *testing.T) {
	r := testrepo.Init(t, t.TempDir())
	r.Commit("me@x.io", "2026-01-01T10:00:00Z", "add", map[string]string{
		"we\"ird\tname.go":   testrepo.Lines(30, "w"),
		"vendor/a => b.js":   "x\n",
		"src/{tpl}/f.go":     testrepo.Lines(30, "t"),
		"subject\x1fsafe.go": "y\n",
	})
	r.Git("mv", "we\"ird\tname.go", "b => c.go")
	r.Git("mv", "src/{tpl}", "src/{new}")
	r.Commit("me@x.io", "2026-01-02T10:00:00Z", "weird \x1f subject \x1e here", nil)

	cs := mustLog(t, mustInspect(t, r.Dir), "me@x.io")
	if len(cs) != 2 {
		t.Fatalf("got %d commits", len(cs))
	}
	if cs[0].Subject != "weird \x1f subject \x1e here" {
		t.Errorf("subject = %q", cs[0].Subject)
	}
	paths := map[string]bool{}
	for _, f := range cs[0].Files {
		paths[f.Path] = true
	}
	if !paths["b => c.go"] || !paths["src/{new}/f.go"] || len(paths) != 2 {
		t.Errorf("renamed paths = %v", paths)
	}
	paths = map[string]bool{}
	for _, f := range cs[1].Files {
		paths[f.Path] = true
	}
	for _, p := range []string{"we\"ird\tname.go", "vendor/a => b.js", "src/{tpl}/f.go", "subject\x1fsafe.go"} {
		if !paths[p] {
			t.Errorf("missing %q in %v", p, paths)
		}
	}
}

// A .mailmap that maps the address you gave us to another one must not hide
// your commits.
func TestMailmapToOtherAddress(t *testing.T) {
	r := testrepo.Init(t, t.TempDir())
	r.Commit("me@personal.com", "2026-01-01T10:00:00Z", "one", map[string]string{
		".mailmap": "Me <me@canonical.org> <me@personal.com>\n",
	})
	cs := mustLog(t, mustInspect(t, r.Dir), "me@personal.com")
	if len(cs) != 1 || cs[0].Email != "me@canonical.org" {
		t.Fatalf("got %+v", cs)
	}
}

func TestRootCommitIgnoresShowRootConfig(t *testing.T) {
	r := testrepo.Init(t, t.TempDir())
	r.Git("config", "log.showRoot", "false")
	r.Commit("me@x.io", "2026-01-01T10:00:00Z", "root", map[string]string{"a.go": "a\nb\n"})
	cs := mustLog(t, mustInspect(t, r.Dir), "me@x.io")
	if len(cs) != 1 || len(cs[0].Files) != 1 || cs[0].Files[0].Added != 2 {
		t.Fatalf("root commit lost its diff: %+v", cs)
	}
}

// A partial clone must never fetch: line counts are skipped instead.
func TestPartialCloneStaysOffline(t *testing.T) {
	src := testrepo.Init(t, t.TempDir())
	src.Git("config", "uploadpack.allowFilter", "true")
	src.Commit("me@x.io", "2026-01-01T10:00:00Z", "one", map[string]string{"a.go": "a\n"})
	src.Commit("me@x.io", "2026-01-02T10:00:00Z", "two", map[string]string{"a.go": "b\n"})
	dst := filepath.Join(t.TempDir(), "partial")
	testrepo.Run(t, ".", nil, "clone", "-q", "--filter=blob:none", "--no-checkout", "file://"+src.Dir, dst)
	if err := os.RemoveAll(src.Dir); err != nil { // any fetch would now fail loudly
		t.Fatal(err)
	}
	info := mustInspect(t, dst)
	if !info.Partial {
		t.Fatal("partial clone not detected")
	}
	cs := mustLog(t, info, "me@x.io")
	if len(cs) != 2 || cs[0].Files != nil {
		t.Fatalf("got %+v", cs)
	}
}
