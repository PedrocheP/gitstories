package gitlog

import (
	"path/filepath"
	"testing"

	"github.com/PedrocheP/gitstories/internal/testrepo"
)

func TestPathKeyWindows(t *testing.T) {
	same := [][]string{
		// git's spelling, Go's spelling, a trailing separator, a lower-case drive.
		{"C:/Users/me/src/app/.git", `C:\Users\me\src\app\.git`, `C:\Users\me\src\app\.git\`, "c:/Users/me/src/app/.git"},
		{`C:\Users\me\src\app\.git`, `C:\Users\me\src\wt\..\app\.\.git`, `\\?\C:\Users\me\src\app\.git`},
		{`\\server\share\repo\.git`, "//server/share/repo/.git", `\\server\share\repo\.git\`},
		{`C:\`, "C:/", "c:/"},
	}
	for _, group := range same {
		want := pathKey(group[0], true)
		for _, p := range group[1:] {
			if got := pathKey(p, true); got != want {
				t.Errorf("pathKey(%q) = %q, want %q (as %q)", p, got, want, group[0])
			}
		}
	}
	if got := pathKey(`C:\Users\me\src\app\.git`, true); got != "C:/Users/me/src/app/.git" {
		t.Errorf("key = %q", got)
	}
	differ := [][2]string{
		{`\\server\share\repo`, `\server\share\repo`}, // UNC is not a rooted path
		{`C:\src\app`, `D:\src\app`},
		{`C:\src\App`, `C:\src\app`}, // case: left to os.SameFile
	}
	for _, d := range differ {
		if a, b := pathKey(d[0], true), pathKey(d[1], true); a == b {
			t.Errorf("pathKey(%q) == pathKey(%q) == %q", d[0], d[1], a)
		}
	}
}

func TestPathKeyUnix(t *testing.T) {
	for in, want := range map[string]string{
		"/home/me/src/app/.git":       "/home/me/src/app/.git",
		"/home/me/src/app/.git/":      "/home/me/src/app/.git",
		"/home/me/src/wt/../app/.git": "/home/me/src/app/.git",
		`/home/me/odd\name`:           `/home/me/odd\name`, // a backslash is a file name character
		"C:/x":                        "C:/x",
	} {
		if got := pathKey(in, false); got != want {
			t.Errorf("pathKey(%q) = %q, want %q", in, got, want)
		}
	}
}

// Inspect returns a native path for the common dir (git prints forward
// slashes on Windows) that names the real .git folder.
func TestInspectCommonDirIsNative(t *testing.T) {
	r := testrepo.Init(t, t.TempDir())
	info := mustInspect(t, r.Dir)
	if info.CommonDir != filepath.Clean(info.CommonDir) || !filepath.IsAbs(info.CommonDir) {
		t.Fatalf("common dir %q is not a clean absolute native path", info.CommonDir)
	}
	want, err := filepath.EvalSymlinks(filepath.Join(r.Dir, ".git"))
	if err != nil {
		t.Fatal(err)
	}
	got, err := filepath.EvalSymlinks(info.CommonDir)
	if err != nil {
		t.Fatal(err)
	}
	if PathKey(got) != PathKey(want) {
		t.Fatalf("common dir %q, want %q", got, want)
	}
}
