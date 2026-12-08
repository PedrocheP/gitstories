package collect

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/PedrocheP/gitstories/internal/testrepo"
)

// A realistic ~/Projects: one project cloned four ways (normal clone, shallow
// clone, worktree, fork with extra work), a rebased branch left behind, a second
// email, another author, and an unrelated project.
func TestRunDedupAndGrouping(t *testing.T) {
	root := t.TempDir()
	luna := testrepo.Init(t, filepath.Join(root, "luna"))
	luna.Git("remote", "add", "origin", "https://github.com/team/LunaWindow.git")
	luna.Commit("me@home.io", "2026-01-01T10:00:00+01:00", "init", map[string]string{"main.go": testrepo.Lines(10, "a")})
	luna.Commit("me@work.com", "2026-01-02T10:00:00+01:00", "feat: work email", map[string]string{"web.ts": testrepo.Lines(5, "b")})
	luna.Commit("teammate@x.io", "2026-01-03T10:00:00+01:00", "theirs", map[string]string{"x.go": "x\n"})
	luna.Commit("me@home.io", "2026-01-04T10:00:00+01:00", "fix: tides", map[string]string{"main.go": testrepo.Lines(12, "a")})
	// A branch that is later rebased: the old copy stays on the "old" branch.
	luna.Git("checkout", "-q", "-b", "old")
	luna.Commit("me@home.io", "2026-01-05T10:00:00+01:00", "feat: rebased", map[string]string{"r.go": "r\n"})
	luna.Git("checkout", "-q", "main")
	luna.Commit("teammate@x.io", "2026-01-05T09:00:00+01:00", "theirs 2", map[string]string{"y.go": "y\n"})
	luna.Git("checkout", "-q", "-b", "new")
	testrepo.Run(t, luna.Dir, nil, "cherry-pick", "old")
	luna.Git("checkout", "-q", "main")
	luna.Git("worktree", "add", "-q", filepath.Join(root, "luna-wt"), "new")

	testrepo.Run(t, root, nil, "clone", "-q", "--no-local", luna.Dir, filepath.Join(root, "luna-copy"))
	testrepo.Run(t, root, nil, "clone", "-q", "--depth=1", testrepo.FileURL(luna.Dir), filepath.Join(root, "luna-shallow"))
	fork := filepath.Join(root, "forks", "LunaFork")
	testrepo.Run(t, root, nil, "clone", "-q", "--no-local", luna.Dir, fork)
	// Clones point at the real remote, the fork at its own URL (other spelling).
	for _, d := range []string{"luna-copy", "luna-shallow"} {
		testrepo.Run(t, filepath.Join(root, d), nil, "remote", "set-url", "origin", "git@github.com:team/LunaWindow")
	}
	testrepo.Run(t, fork, nil, "remote", "set-url", "origin", "git@github.com:me/LunaFork.git")
	testrepo.Run(t, fork, []string{"GIT_AUTHOR_EMAIL=me@home.io", "GIT_AUTHOR_DATE=2026-02-01T10:00:00Z",
		"GIT_COMMITTER_DATE=2026-02-01T10:00:00Z"}, "commit", "-q", "--allow-empty", "-m", "fork only")

	other := testrepo.Init(t, filepath.Join(root, "dotfiles"))
	other.Commit("me@home.io", "2026-03-01T23:30:00+01:00", "nvim config", map[string]string{"init.lua": "x\n"})
	other.Commit("me@home.io", "2025-03-01T10:00:00Z", "last year", nil)

	res, err := Run(context.Background(), Options{
		Root: root, Year: 2026, Emails: []string{"ME@home.io", "me@work.com"}, NoConfigEmails: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Warnings) > 0 {
		t.Fatalf("warnings: %v", res.Warnings)
	}
	r := res.Report

	// init, work email, fix, rebased (once), fork only, nvim = 6.
	if r.Totals.Commits != 6 {
		t.Fatalf("commits = %d, want 6", r.Totals.Commits)
	}
	if r.Scan.Repos != 5 { // luna (+worktree), copy, shallow, fork, dotfiles
		t.Errorf("repos = %d, want 5", r.Scan.Repos)
	}
	if r.Scan.Projects != 2 || len(r.Projects) != 2 {
		t.Fatalf("projects = %+v", r.Projects)
	}
	p := r.Projects[0]
	if p.Name != "LunaWindow" || p.Commits != 5 || p.Clones != 4 {
		t.Errorf("main project = %+v", p)
	}
	if r.Projects[1].Name != "dotfiles" || r.Projects[1].Clones != 1 {
		t.Errorf("second project = %+v", r.Projects[1])
	}
	// Line counts must come from the full clone, never from the shallow
	// boundary (which would add the whole tree again).
	if r.Totals.LinesAdded != 10+5+2+1+1 {
		t.Errorf("lines added = %d", r.Totals.LinesAdded)
	}
	if r.PreviousYear.Commits != 1 {
		t.Errorf("previous year = %+v", r.PreviousYear)
	}
	if len(r.Identity) != 2 || r.Identity[0] != "me@home.io" {
		t.Errorf("identity = %v", r.Identity)
	}
}

func TestNoIdentity(t *testing.T) {
	root := t.TempDir()
	testrepo.Init(t, root)
	_, err := Run(context.Background(), Options{Root: root, Year: 2026, NoConfigEmails: true})
	if !errors.Is(err, ErrNoIdentity) {
		t.Fatalf("err = %v", err)
	}
}

func TestRootInsideRepo(t *testing.T) {
	r := testrepo.Init(t, t.TempDir())
	r.Commit("me@x.io", "2026-05-01T10:00:00Z", "x", map[string]string{"sub/a.go": "a\n"})
	res, err := Run(context.Background(), Options{
		Root: filepath.Join(r.Dir, "sub"), Year: 2026, Emails: []string{"me@x.io"}, NoConfigEmails: true,
	})
	if err != nil || res.Report.Totals.Commits != 1 {
		t.Fatalf("commits = %d, err = %v", res.Report.Totals.Commits, err)
	}
}

func TestNormalizeRemote(t *testing.T) {
	want := "github.com/me/thing"
	for _, in := range []string{
		"git@github.com:Me/Thing.git", "https://github.com/me/thing", "https://user@github.com/me/thing.git/",
		"ssh://git@github.com/me/thing.git", "github.com:me/thing",
	} {
		if got := normalizeRemote(in); got != want {
			t.Errorf("normalizeRemote(%q) = %q", in, got)
		}
	}
	if got := normalizeRemote("/srv/git/thing.git"); got != "/srv/git/thing" {
		t.Errorf("local path = %q", got)
	}
	// A clone of a local folder on Windows records it in either spelling.
	if a, b := normalizeRemote(`C:\src\Thing`), normalizeRemote("c:/src/thing/"); a != b {
		t.Errorf("Windows local paths differ: %q vs %q", a, b)
	}
}

func TestRepoName(t *testing.T) {
	for in, want := range map[string]string{
		"git@github.com:me/thing.git":        "thing",
		"https://github.com/me/thing.git/":   "thing",
		"https://gitlab.com/g/sub/thing":     "thing",
		"/home/me/src/thing":                 "thing",
		"":                                   "",
		"ssh://git@host:2222/team/thing.git": "thing",
		`C:\Users\me\src\thing`:              "thing",
		`C:\Users\me\src\thing.git\`:         "thing",
		"C:/Users/me/src/thing":              "thing",
		`\\server\share\thing`:               "thing",
	} {
		if got := repoName(in); got != want {
			t.Errorf("repoName(%q) = %q, want %q", in, got, want)
		}
	}
}

// Two unrelated projects that got the same scripted commit in the same second
// must stay two projects with one commit each.
func TestSameSubjectSameSecondInUnrelatedProjects(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{"a", "b"} {
		r := testrepo.Init(t, filepath.Join(root, name))
		r.Commit("me@x.io", "2026-02-01T10:00:00Z", "init "+name, map[string]string{"f": name})
		r.Commit("me@x.io", "2026-03-01T10:00:00Z", "chore: update CI", map[string]string{"ci.yml": name})
	}
	testrepo.Run(t, root, nil, "clone", "-q", "--no-local", filepath.Join(root, "b"), filepath.Join(root, "b-copy"))
	res, err := Run(context.Background(), Options{Root: root, Year: 2026, Emails: []string{"me@x.io"}, NoConfigEmails: true})
	if err != nil {
		t.Fatal(err)
	}
	r := res.Report
	if r.Totals.Commits != 4 || len(r.Projects) != 2 {
		t.Fatalf("commits = %d, projects = %+v", r.Totals.Commits, r.Projects)
	}
	for _, p := range r.Projects {
		if p.Commits != 2 {
			t.Errorf("project %+v", p)
		}
	}
}

func TestProjectNamesNeverCollide(t *testing.T) {
	root := t.TempDir()
	for i, dir := range []string{"a/app (2)", "b/app", "c/app"} {
		r := testrepo.Init(t, filepath.Join(root, dir))
		r.Commit("me@x.io", "2026-02-01T10:00:00Z", "x", map[string]string{"f": dir + string(rune('0'+i))})
	}
	res, err := Run(context.Background(), Options{Root: root, Year: 2026, Emails: []string{"me@x.io"}, NoConfigEmails: true})
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, p := range res.Report.Projects {
		if seen[p.Name] {
			t.Fatalf("duplicate project name %q in %+v", p.Name, res.Report.Projects)
		}
		seen[p.Name] = true
	}
	if len(seen) != 3 {
		t.Fatalf("projects = %+v", res.Report.Projects)
	}
}

// Repos without your commits this year still count as projects found: the
// intro says "N repos, M clones merged, active in A of P projects", so P must
// be every project on disk (clones grouped), not only the active ones.
func TestScanCountsInactiveProjects(t *testing.T) {
	root := t.TempDir()
	app := testrepo.Init(t, filepath.Join(root, "app"))
	app.Git("remote", "add", "origin", "https://github.com/me/app.git")
	app.Commit("me@x.io", "2026-02-01T10:00:00Z", "app", map[string]string{"a.go": "a\n"})
	testrepo.Run(t, root, nil, "clone", "-q", "--no-local", app.Dir, filepath.Join(root, "app-copy"))
	testrepo.Run(t, filepath.Join(root, "app-copy"), nil, "remote", "set-url", "origin", "git@github.com:me/app")

	// Someone else's project, cloned twice: inactive for you.
	lib := testrepo.Init(t, filepath.Join(root, "lib"))
	lib.Git("remote", "add", "origin", "https://github.com/them/lib.git")
	lib.Commit("them@y.io", "2026-03-01T10:00:00Z", "lib", map[string]string{"l.go": "l\n"})
	testrepo.Run(t, root, nil, "clone", "-q", "--no-local", lib.Dir, filepath.Join(root, "lib-copy"))
	testrepo.Run(t, filepath.Join(root, "lib-copy"), nil, "remote", "set-url", "origin", "https://github.com/them/lib")

	// Your own old project, untouched this year and last.
	old := testrepo.Init(t, filepath.Join(root, "old"))
	old.Commit("me@x.io", "2023-05-01T10:00:00Z", "old", map[string]string{"o.go": "o\n"})

	res, err := Run(context.Background(), Options{Root: root, Year: 2026, Emails: []string{"me@x.io"}, NoConfigEmails: true})
	if err != nil {
		t.Fatal(err)
	}
	s := res.Report.Scan
	if s.Repos != 5 || s.ReposWithCommits != 2 {
		t.Errorf("scan = %+v, want 5 repos, 2 with commits", s)
	}
	// app (2 clones), lib (2 clones), old: 3 projects found, 1 active.
	if s.Projects != 3 {
		t.Errorf("projects found = %d, want 3 (scan %+v)", s.Projects, s)
	}
	if len(res.Report.Projects) != 1 || res.Report.Projects[0].Clones != 2 {
		t.Errorf("active projects = %+v", res.Report.Projects)
	}
}

// Worktrees of one repo are read once even when their common dirs are spelt
// differently: slashes (git on Windows prints C:/x/.git), a trailing
// separator, or another name for the same folder (a symlink, which is what
// /tmp and /var are on macOS; other case on macOS and Windows).
func TestDirIndex(t *testing.T) {
	root := t.TempDir()
	a := filepath.Join(root, "a", ".git")
	b := filepath.Join(root, "b", ".git")
	for _, d := range []string{a, b} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	idx := newDirIndex()
	idx.add(a, 0)
	idx.add(b, 1)
	for _, p := range []string{a, a + string(filepath.Separator), filepath.Join(root, "b", "..", "a", ".git")} {
		if i, ok := idx.lookup(p); !ok || i != 0 {
			t.Errorf("lookup(%q) = %d, %v; want 0", p, i, ok)
		}
	}
	if runtime.GOOS == "windows" {
		if i, ok := idx.lookup(filepath.ToSlash(b)); !ok || i != 1 {
			t.Errorf("forward-slash spelling: %d, %v", i, ok)
		}
		if i, ok := idx.lookup(strings.ToUpper(b)); !ok || i != 1 {
			t.Errorf("upper-case spelling: %d, %v", i, ok)
		}
	}
	if _, ok := idx.lookup(filepath.Join(root, "c", ".git")); ok {
		t.Error("a missing folder matched")
	}

	link := filepath.Join(root, "link")
	if err := os.Symlink(filepath.Join(root, "b"), link); err != nil {
		if runtime.GOOS == "windows" {
			t.Skipf("symlinks need Developer Mode or admin rights on Windows: %v", err)
		}
		t.Fatal(err)
	}
	if i, ok := idx.lookup(filepath.Join(link, ".git")); !ok || i != 1 {
		t.Errorf("lookup through a symlink = %d, %v; want 1", i, ok)
	}
}
