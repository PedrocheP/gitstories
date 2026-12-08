package gitlog

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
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
	testrepo.Run(t, ".", nil, "clone", "-q", "--depth=2", testrepo.FileURL(src.Dir), dst)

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
	// Windows cannot create file names with quotes or control characters, so
	// there the same test runs with plain names (the quoting cases stay covered
	// on Linux and macOS).
	odd, safe, arrowIn, arrowOut := "we\"ird\tname.go", "subject\x1fsafe.go", "vendor/a => b.js", "b => c.go"
	if runtime.GOOS == "windows" { // no quotes, control characters or ">" in names
		odd, safe, arrowIn, arrowOut = "we ird name.go", "subject safe.go", "vendor/a ~ b.js", "b ~ c.go"
	}
	r := testrepo.Init(t, t.TempDir())
	r.Commit("me@x.io", "2026-01-01T10:00:00Z", "add", map[string]string{
		odd:              testrepo.Lines(30, "w"),
		arrowIn:          "x\n",
		"src/{tpl}/f.go": testrepo.Lines(30, "t"),
		safe:             "y\n",
	})
	r.Git("mv", odd, arrowOut)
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
	if !paths[arrowOut] || !paths["src/{new}/f.go"] || len(paths) != 2 {
		t.Errorf("renamed paths = %v", paths)
	}
	paths = map[string]bool{}
	for _, f := range cs[1].Files {
		paths[f.Path] = true
	}
	for _, p := range []string{odd, arrowIn, "src/{tpl}/f.go", safe} {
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
	testrepo.Run(t, ".", nil, "clone", "-q", "--filter=blob:none", "--no-checkout", testrepo.FileURL(src.Dir), dst)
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

// commitAs commits as name <email> at date; files are written first.
func commitAs(t *testing.T, r *testrepo.Repo, name, email, date, msg string, files map[string]string) string {
	t.Helper()
	for p, content := range files {
		if err := os.WriteFile(filepath.Join(r.Dir, p), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	r.Git("add", "-A")
	testrepo.Run(t, r.Dir, []string{
		"GIT_AUTHOR_NAME=" + name, "GIT_AUTHOR_EMAIL=" + email,
		"GIT_AUTHOR_DATE=" + date, "GIT_COMMITTER_DATE=" + date,
	}, "commit", "-q", "--allow-empty", "-m", msg)
	return r.Git("rev-parse", "HEAD")
}

// isolate keeps the developer's own git config (mailmap.file…) out of Log.
func isolate(t *testing.T) {
	t.Setenv("GIT_CONFIG_GLOBAL", "/dev/null")
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
}

// A 4-field entry only maps "Old Name <old@home.com>": git check-mailmap with
// just the email does not map it, but --use-mailmap rewrites the commits.
func TestMailmapFourFieldsOldEmail(t *testing.T) {
	isolate(t)
	r := testrepo.Init(t, t.TempDir())
	commitAs(t, r, "Old Name", "old@home.com", "2026-01-01T10:00:00Z", "one", map[string]string{
		".mailmap": "New Name <new@corp.com> Old Name <old@home.com>\n",
	})
	commitAs(t, r, "Old Name", "old@home.com", "2026-01-02T10:00:00Z", "two", map[string]string{"a.go": "a\nb\n"})
	cs := mustLog(t, mustInspect(t, r.Dir), "old@home.com")
	if len(cs) != 2 {
		t.Fatalf("got %d commits, want 2: %+v", len(cs), cs)
	}
	for _, c := range cs {
		if c.Email != "new@corp.com" {
			t.Errorf("email = %s, want the mapped new@corp.com", c.Email)
		}
	}
	if cs[0].Subject != "two" || len(cs[0].Files) != 1 || cs[0].Files[0] != (File{Path: "a.go", Added: 2}) {
		t.Errorf("newest first with its files, got %+v", cs[0])
	}
}

// Every .mailmap form: a commit by "Old Name <old@home.com>" is yours whether
// you list the address it was made with, the address it maps to, or both, and
// it counts once.
func TestMailmapForms(t *testing.T) {
	isolate(t)
	forms := []struct {
		name, line, mapped string
	}{
		{"name only", "New Name <old@home.com>", "old@home.com"},
		{"email only", "<new@corp.com> <old@home.com>", "new@corp.com"},
		{"name and email", "New Name <new@corp.com> <old@home.com>", "new@corp.com"},
		{"four fields", "New Name <new@corp.com> Old Name <old@home.com>", "new@corp.com"},
		{"four fields, mixed case", "New Name <New@Corp.com> old name <OLD@home.com>", "new@corp.com"},
	}
	for _, f := range forms {
		t.Run(f.name, func(t *testing.T) {
			r := testrepo.Init(t, t.TempDir())
			commitAs(t, r, "Old Name", "old@home.com", "2026-01-01T10:00:00Z", "old", map[string]string{
				".mailmap": f.line + "\n",
			})
			commitAs(t, r, "Someone", "someone@else.org", "2026-01-02T10:00:00Z", "theirs", nil)
			info := mustInspect(t, r.Dir)
			for _, emails := range [][]string{{"old@home.com"}, {f.mapped}, {"OLD@home.com", f.mapped, "new@corp.com"}} {
				cs := mustLog(t, info, emails...)
				if len(cs) != 1 || cs[0].Subject != "old" || cs[0].Email != f.mapped {
					t.Errorf("emails %v: got %+v", emails, cs)
				}
			}
		})
	}
}

// A 4-field entry maps one name+email pair only: the same address under another
// name stays unmapped, and is still yours.
func TestMailmapFourFieldsOtherName(t *testing.T) {
	isolate(t)
	r := testrepo.Init(t, t.TempDir())
	commitAs(t, r, "Old Name", "old@home.com", "2026-01-01T10:00:00Z", "mapped", map[string]string{
		".mailmap": "New Name <new@corp.com> Old Name <old@home.com>\n",
	})
	commitAs(t, r, "Laptop", "old@home.com", "2026-01-02T10:00:00Z", "unmapped", nil)
	got := map[string]string{}
	for _, c := range mustLog(t, mustInspect(t, r.Dir), "old@home.com") {
		got[c.Subject] = c.Email
	}
	if len(got) != 2 || got["mapped"] != "new@corp.com" || got["unmapped"] != "old@home.com" {
		t.Fatalf("got %v", got)
	}
}

// subjects returns the subjects of cs in order, failing on a repeated hash.
func subjects(t *testing.T, cs []Commit) []string {
	t.Helper()
	seen := map[string]bool{}
	var out []string
	for _, c := range cs {
		if seen[c.Hash] {
			t.Errorf("commit %s %q returned twice", c.Hash, c.Subject)
		}
		seen[c.Hash] = true
		out = append(out, c.Subject)
	}
	return out
}

// If .mailmap maps your old address to a canonical one, commits made directly
// as the canonical address are yours too, even when you only listed the old
// one. Listing both counts every commit once.
func TestMailmapCanonicalAuthoredCommitsCount(t *testing.T) {
	isolate(t)
	forms := []struct{ name, line string }{
		{"two fields", "New Name <new@corp.com> <old@home.com>"},
		{"email only", "<new@corp.com> <old@home.com>"},
		{"four fields", "New Name <new@corp.com> Old Name <old@home.com>"},
	}
	for _, f := range forms {
		t.Run(f.name, func(t *testing.T) {
			r := testrepo.Init(t, t.TempDir())
			commitAs(t, r, "Old Name", "old@home.com", "2026-01-01T10:00:00Z", "old", map[string]string{
				".mailmap": f.line + "\n",
			})
			commitAs(t, r, "Someone", "someone@else.org", "2026-01-02T10:00:00Z", "theirs", nil)
			commitAs(t, r, "At Work", "new@corp.com", "2026-01-03T10:00:00Z", "direct", map[string]string{"w.go": "w\n"})
			info := mustInspect(t, r.Dir)
			for _, emails := range [][]string{{"old@home.com"}, {"new@corp.com"}, {"old@home.com", "NEW@corp.com"}} {
				cs := mustLog(t, info, emails...)
				if got := subjects(t, cs); len(got) != 2 || got[0] != "direct" || got[1] != "old" {
					t.Errorf("emails %v: got %v, want [direct old]", emails, got)
				}
				for _, c := range cs {
					if c.Email != "new@corp.com" {
						t.Errorf("emails %v: %q email = %s", emails, c.Subject, c.Email)
					}
				}
				if len(cs) == 2 && (len(cs[0].Files) != 1 || cs[0].Files[0] != (File{Path: "w.go", Added: 1})) {
					t.Errorf("emails %v: direct commit files = %+v", emails, cs[0].Files)
				}
			}
		})
	}
}

// Another person whom .mailmap maps onto the same canonical address as one of
// yours is not you, unless you listed the canonical address yourself. Commits
// made directly as the canonical address are yours.
func TestMailmapDoesNotCountOthersMappedToYourCanonical(t *testing.T) {
	isolate(t)
	r := testrepo.Init(t, t.TempDir())
	commitAs(t, r, "Me", "me@personal.com", "2026-01-01T10:00:00Z", "mine", map[string]string{
		".mailmap": "Team <team@corp.com> <me@personal.com>\nTeam <team@corp.com> Bob <bob@corp.com>\n",
	})
	commitAs(t, r, "Bob", "bob@corp.com", "2026-01-02T10:00:00Z", "bob's", nil)
	commitAs(t, r, "Team", "team@corp.com", "2026-01-03T10:00:00Z", "canonical", nil)
	info := mustInspect(t, r.Dir)

	cs := mustLog(t, info, "me@personal.com")
	if got := subjects(t, cs); len(got) != 2 || got[0] != "canonical" || got[1] != "mine" {
		t.Fatalf("got %v, want [canonical mine] without Bob", got)
	}
	if got := subjects(t, mustLog(t, info, "me@personal.com", "team@corp.com")); len(got) != 3 {
		t.Fatalf("listing the canonical address takes everything mapped to it, got %v", got)
	}
	if got := subjects(t, mustLog(t, info, "bob@corp.com")); len(got) != 2 || got[0] != "canonical" || got[1] != "bob's" {
		t.Fatalf("Bob listing himself: got %v", got)
	}
}

// Without .mailmap only the listed addresses count (exact, any case), as before.
func TestNoMailmapOnlyListedEmails(t *testing.T) {
	isolate(t)
	r := testrepo.Init(t, t.TempDir())
	commitAs(t, r, "Me", "me@x.io", "2026-01-01T10:00:00Z", "mine", map[string]string{"a.go": "a\n"})
	commitAs(t, r, "Other Me", "ME@x.io", "2026-01-02T10:00:00Z", "mine, upper case", nil)
	commitAs(t, r, "Me", "me@work.io", "2026-01-03T10:00:00Z", "unlisted address", nil)
	commitAs(t, r, "Me", "me@x.io.evil", "2026-01-04T10:00:00Z", "superstring", nil)
	commitAs(t, r, "Bob", "bob@x.io", "2026-01-05T10:00:00Z", "bob's", nil)
	info := mustInspect(t, r.Dir)

	cs := mustLog(t, info, "me@x.io", " Me@X.io ", "")
	if got := subjects(t, cs); len(got) != 2 || got[0] != "mine, upper case" || got[1] != "mine" {
		t.Fatalf("got %v", got)
	}
	if cs[1].Email != "me@x.io" || len(cs[1].Files) != 1 || cs[1].Files[0] != (File{Path: "a.go", Added: 1}) {
		t.Errorf("mine = %+v", cs[1])
	}
	if cs[0].Email != "me@x.io" || cs[0].Files == nil || len(cs[0].Files) != 0 {
		t.Errorf("empty commit = %+v (want known, empty files)", cs[0])
	}
	if got := subjects(t, mustLog(t, info, "me@x.io", "me@work.io")); len(got) != 3 {
		t.Fatalf("two listed addresses: got %v", got)
	}
}
