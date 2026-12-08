package scan

import (
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"

	"github.com/PedrocheP/gitstories/internal/testrepo"
)

// realTempDir is t.TempDir() as Repos reports paths: with symlinks resolved.
// On macOS the temp folder lives under /var, a link to /private/var; on
// Windows it may be an 8.3 short name (RUNNER~1) that EvalSymlinks expands.
func realTempDir(t *testing.T) string {
	t.Helper()
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return dir
}

// symlink makes a symbolic link, skipping the test where Windows does not
// allow it (no Developer Mode, no admin rights).
func symlink(t *testing.T, target, link string) {
	t.Helper()
	if err := os.Symlink(target, link); err != nil {
		if runtime.GOOS == "windows" {
			t.Skipf("cannot create symlinks here: %v", err)
		}
		t.Fatal(err)
	}
}

func TestRepos(t *testing.T) {
	root := realTempDir(t)
	a := testrepo.Init(t, filepath.Join(root, "a"))
	a.Commit("me@x.io", "2026-01-01T10:00:00Z", "init", map[string]string{"f": "1"})
	testrepo.Init(t, filepath.Join(root, "a", "nested", "b"))         // nested repo
	testrepo.Init(t, filepath.Join(root, "group", "c"))               // deeper
	testrepo.Init(t, filepath.Join(root, "web", "node_modules", "d")) // skipped dir
	testrepo.Init(t, filepath.Join(root, ".dotfiles"))                // hidden but a repo
	testrepo.Init(t, filepath.Join(root, ".cache", "e"))              // hidden, not a repo itself
	testrepo.Init(t, filepath.Join(root, "build"))                    // repo named like a skipped dir
	testrepo.Init(t, filepath.Join(root, "build", "inner"))           // its insides are not walked
	a.Git("worktree", "add", "-q", filepath.Join(root, "a-wt"))       // .git is a file
	// A link to a repo is not followed. Windows without symlink rights still
	// runs the rest of the test.
	if err := os.Symlink(filepath.Join(root, "a"), filepath.Join(root, "link")); err != nil {
		if runtime.GOOS != "windows" {
			t.Fatal(err)
		}
		t.Logf("no symlink: %v", err)
	}

	got, err := Repos(root)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		filepath.Join(root, ".dotfiles"),
		filepath.Join(root, "a"),
		filepath.Join(root, "a-wt"),
		filepath.Join(root, "a", "nested", "b"),
		filepath.Join(root, "build"),
		filepath.Join(root, "group", "c"),
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got  %v\nwant %v", got, want)
	}
}

func TestRootIsRepo(t *testing.T) {
	root := realTempDir(t)
	testrepo.Init(t, root)
	got, err := Repos(root)
	if err != nil || len(got) != 1 || got[0] != root {
		t.Fatalf("got %v, %v", got, err)
	}
}

func TestMissingRoot(t *testing.T) {
	if _, err := Repos(filepath.Join(t.TempDir(), "nope")); err == nil {
		t.Fatal("want error for a missing folder")
	}
}

func TestSymlinkedRootAndFileRoot(t *testing.T) {
	real := t.TempDir()
	testrepo.Init(t, filepath.Join(real, "a"))
	file := filepath.Join(real, "README.md")
	if err := os.WriteFile(file, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Repos(file); err == nil {
		t.Fatal("want an error for a file root")
	}

	link := filepath.Join(t.TempDir(), "Projects")
	symlink(t, real, link)
	got, err := Repos(link)
	if err != nil || len(got) != 1 {
		t.Fatalf("symlinked root: got %v, %v", got, err)
	}
	if want, _ := filepath.EvalSymlinks(filepath.Join(real, "a")); got[0] != want {
		t.Fatalf("symlinked root: got %v, want %s (the link resolved)", got, want)
	}
}
