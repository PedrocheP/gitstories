package scan

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/PedrocheP/gitstories/internal/testrepo"
)

func TestRepos(t *testing.T) {
	root := t.TempDir()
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
	if err := os.Symlink(filepath.Join(root, "a"), filepath.Join(root, "link")); err != nil {
		t.Fatal(err)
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
	root := t.TempDir()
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
	link := filepath.Join(t.TempDir(), "Projects")
	if err := os.Symlink(real, link); err != nil {
		t.Fatal(err)
	}
	got, err := Repos(link)
	if err != nil || len(got) != 1 {
		t.Fatalf("symlinked root: got %v, %v", got, err)
	}
	file := filepath.Join(real, "README.md")
	if err := os.WriteFile(file, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Repos(file); err == nil {
		t.Fatal("want an error for a file root")
	}
}
