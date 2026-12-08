package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/PedrocheP/gitstories/internal/stats"
)

// userHomeDir is a variable so tests can point it at a throw-away home.
var userHomeDir = os.UserHomeDir

// codeFolders are the places people usually keep their repos, under $HOME.
var codeFolders = []string{"Projects", "code", "dev", "src", "work"}

// checkRoot says, in a sentence, why root cannot be scanned; "" when it can
// (or when the reason is something else, which the scan reports itself).
func checkRoot(root string) string {
	fi, err := os.Stat(root)
	switch {
	case err == nil && !fi.IsDir():
		return fmt.Sprintf(txt.ErrNotFolder, safe(root))
	case os.IsNotExist(err):
		return fmt.Sprintf(txt.ErrNoFolder, safe(root))
	}
	return ""
}

// codeFolderCommands are the existing code folders under home, as paths
// to type ("~/Projects"), leaving out the folder that was just scanned.
func codeFolderCommands(home, root string) []string {
	if home == "" {
		return nil
	}
	scanned, _ := filepath.Abs(root)
	scannedInfo, _ := os.Stat(root)
	var out []string
	for _, name := range codeFolders {
		dir := filepath.Join(home, name)
		fi, err := os.Stat(dir)
		if err != nil || !fi.IsDir() {
			continue
		}
		// The same folder may be spelt differently: another case on macOS or
		// Windows, a symlink (/var -> /private/var on macOS), a short 8.3 name.
		if dir == scanned || (scannedInfo != nil && os.SameFile(fi, scannedInfo)) {
			continue
		}
		out = append(out, "~/"+name)
	}
	return out
}

// printNothingFound is the plain-text answer when no commit matched: it says
// whether there were no repositories at all or none with your commits, and
// what to try next.
func printNothingFound(w io.Writer, r stats.Report, root string) {
	home, _ := userHomeDir()
	shown := safe(displayPath(root, home))
	if r.Scan.Repos == 0 {
		cmds := codeFolderCommands(home, root)
		if len(cmds) == 0 {
			fmt.Fprintf(w, txt.NoRepos+"\n", shown)
			return
		}
		fmt.Fprintf(w, txt.NoReposHead+"\n", shown)
		for _, c := range cmds {
			fmt.Fprintf(w, txt.NoReposCmd+"\n", c)
		}
		return
	}
	emails := safe(strings.Join(r.Identity, ", "))
	if r.Scan.Repos == 1 {
		fmt.Fprintf(w, txt.NoCommitsOne+"\n", shown, emails, r.Year)
	} else {
		fmt.Fprintf(w, txt.NoCommits+"\n", r.Scan.Repos, shown, emails, r.Year)
	}
	tips := txt.NoCommitsTips
	for i, t := range tips {
		if i == len(tips)-1 {
			t = fmt.Sprintf(t, r.Year-1)
		}
		fmt.Fprintln(w, t)
	}
}
