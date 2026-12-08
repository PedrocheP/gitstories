package scan

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func mkRepo(t *testing.T, dir string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Join(dir, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
}

func TestReposPkgOnlySkippedAsGoModuleCache(t *testing.T) {
	root := realTempDir(t)
	mkRepo(t, filepath.Join(root, "pkg", "mytool"))                            // ordinary pkg/: found
	mkRepo(t, filepath.Join(root, "mono", "pkg", "sub"))                       // monorepo pkg/: found
	mkRepo(t, filepath.Join(root, "go", "pkg", "mod", "github.com", "x", "y")) // module cache: skipped
	mkRepo(t, filepath.Join(root, "other", "pkg", "mod", "cache", "z"))        // pkg containing mod/cache: skipped
	mkRepo(t, filepath.Join(root, "node_modules", "z"))                        // skipped

	got, err := Repos(root)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		filepath.Join(root, "mono", "pkg", "sub"),
		filepath.Join(root, "pkg", "mytool"),
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got  %v\nwant %v", got, want)
	}
}
