// Package scan finds git repositories under a folder.
package scan

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// skipDirs are never entered: they hold dependencies or caches, not your repos,
// and walking them is what makes a naive scan slow.
var skipDirs = map[string]bool{
	"node_modules": true, "vendor": true, "bower_components": true,
	"venv": true, "__pycache__": true, "site-packages": true,
	"target": true, "dist": true, "build": true, "Pods": true,
	"DerivedData": true,
}

// isGoModCache reports whether dir is a Go module cache root (GOPATH/pkg): a
// folder named "pkg" whose parent is called "go", or that holds mod/cache. Any
// other "pkg" is an ordinary folder (Go monorepo layout) and is walked.
func isGoModCache(dir string) bool {
	if filepath.Base(dir) != "pkg" {
		return false
	}
	if filepath.Base(filepath.Dir(dir)) == "go" {
		return true
	}
	fi, err := os.Stat(filepath.Join(dir, "mod", "cache"))
	return err == nil && fi.IsDir()
}

// Repos returns the working-tree roots of every repository under root (root
// included), sorted. A directory is a repository when it has a ".git" entry,
// either a folder or a file (worktrees, submodules). The walk keeps going inside
// repositories to find nested ones. Hidden folders are skipped unless they are
// a repository themselves (e.g. ~/.dotfiles); the same goes for dependency
// folders (a repo called "build" is kept, its insides are not walked). Symlinks are not followed.
// Unreadable folders are skipped silently.
func Repos(root string) ([]string, error) {
	root, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	// Follow a symlink given as the root itself (~/Projects -> /mnt/data/…);
	// links inside it are still not followed.
	if root, err = filepath.EvalSymlinks(root); err != nil {
		return nil, err
	}
	if fi, err := os.Stat(root); err != nil {
		return nil, err
	} else if !fi.IsDir() {
		return nil, fmt.Errorf("%s is not a folder", root)
	}
	var repos []string
	err = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			if d != nil && d.IsDir() && path != root {
				return fs.SkipDir
			}
			if path == root {
				return err
			}
			return nil
		}
		if !d.IsDir() {
			return nil
		}
		name := d.Name()
		if name == ".git" && path != root {
			return fs.SkipDir
		}
		if hasGit(path) {
			repos = append(repos, path)
		}
		if path != root && (skipDirs[name] || strings.HasPrefix(name, ".") || isGoModCache(path)) {
			return fs.SkipDir // but a repo *named* build/ or .dotfiles was kept above
		}
		return nil
	})
	sort.Strings(repos)
	return repos, err
}

func hasGit(dir string) bool {
	_, err := os.Lstat(filepath.Join(dir, ".git"))
	return err == nil
}
