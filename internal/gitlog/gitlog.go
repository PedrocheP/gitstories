// Package gitlog reads repository facts and commits by running the system git.
//
// We shell out instead of using go-git. Measured 2026-12-01 on a real
// ~/Projects (10 repos, 1.3k commits), one author, two years, line stats:
// go-git 1.9 s vs `git log --numstat` 0.33 s serial (~0.1 s in parallel).
// go-git also ignores .mailmap. Anyone running gitstories has git anyway.
package gitlog

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// ErrNoGit is returned when the git executable cannot be found.
var ErrNoGit = errors.New("git not found in PATH")

// Info describes one repository on disk.
type Info struct {
	Path      string // working-tree root
	CommonDir string // absolute path of the shared .git dir: worktrees of one repo share it
	Main      bool   // Path is the main working tree (.git is a folder), not a linked worktree
	Shallow   bool
	// Partial is true for partial clones (--filter=blob:none…): their file
	// contents are not on disk, so line counts are skipped rather than fetched.
	Partial bool
	// Boundary lists the cut-off commits of a shallow clone: git shows them as
	// if they added the whole tree, so their line counts are meaningless.
	Boundary map[string]bool
	Remote   string // origin URL, "" if none
	Email    string // user.email as configured for this repo, "" if unset
}

// Commit is one commit read from a repository.
type Commit struct {
	Hash    string
	Email   string    // author email after .mailmap, lowercased
	When    time.Time // author date in the author's own zone
	Subject string
	// Files is nil when line counts are unknown (shallow boundary, partial clone).
	Files []File
}

// File is one numstat entry.
type File struct {
	Path    string
	Added   int
	Deleted int
	Binary  bool
}

// command builds a git invocation that can never reach the network and is
// immune to user configuration that would change the output.
func command(ctx context.Context, dir string, args ...string) *exec.Cmd {
	full := append([]string{"-C", dir,
		"-c", "color.ui=never",
		"-c", "log.showsignature=false",
		"-c", "log.showroot=true", // root commits must show their diff
		"-c", "i18n.logoutputencoding=UTF-8",
		"--no-pager"}, args...)
	cmd := exec.CommandContext(ctx, "git", full...)
	cmd.Env = append(os.Environ(),
		"GIT_TERMINAL_PROMPT=0", "GIT_OPTIONAL_LOCKS=0", "LC_ALL=C",
		// Offline, always: never lazy-fetch missing objects of a partial clone,
		// and refuse every transport except local files.
		"GIT_NO_LAZY_FETCH=1", "GIT_ALLOW_PROTOCOL=file",
	)
	return cmd
}

func git(ctx context.Context, dir string, args ...string) ([]byte, error) {
	cmd := command(ctx, dir, args...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	return out, wrapErr(args[0], err, &stderr)
}

func wrapErr(sub string, err error, stderr *bytes.Buffer) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, exec.ErrNotFound) {
		return ErrNoGit
	}
	msg := strings.TrimSpace(stderr.String())
	if i := strings.IndexByte(msg, '\n'); i >= 0 {
		msg = msg[:i]
	}
	return fmt.Errorf("git %s: %w: %s", sub, err, msg)
}

// Inspect reads the facts about the repository at dir.
func Inspect(ctx context.Context, dir string) (Info, error) {
	info := Info{Path: dir}
	out, err := git(ctx, dir, "rev-parse", "--path-format=absolute", "--git-common-dir", "--is-shallow-repository")
	if err != nil {
		return info, err
	}
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	if len(lines) != 2 {
		return info, fmt.Errorf("unexpected rev-parse output %q", out)
	}
	info.CommonDir = filepath.Clean(lines[0])
	info.Shallow = lines[1] == "true"
	if fi, err := os.Lstat(filepath.Join(dir, ".git")); err == nil {
		info.Main = fi.IsDir()
	}

	// Exit status 1 just means none of the keys is set.
	if out, err := git(ctx, dir, "config", "--get-regexp",
		`^(remote\.origin\.url|user\.email|extensions\.partialclone|remote\..*\.promisor)$`); err == nil {
		for _, l := range strings.Split(string(out), "\n") {
			k, v, _ := strings.Cut(strings.TrimSpace(l), " ")
			switch k {
			case "remote.origin.url":
				info.Remote = v
			case "user.email":
				info.Email = strings.ToLower(v)
			case "extensions.partialclone":
				info.Partial = info.Partial || v != ""
			default: // remote.<name>.promisor (how newer git marks partial clones)
				info.Partial = info.Partial || v == "true"
			}
		}
	}

	if info.Shallow {
		info.Boundary = map[string]bool{}
		if b, err := os.ReadFile(filepath.Join(info.CommonDir, "shallow")); err == nil {
			for _, h := range strings.Fields(string(b)) {
				info.Boundary[h] = true
			}
		}
	}
	return info, nil
}

// Roots returns the root commits of a repository, used to recognise forks of
// one project. It walks the whole history, so the caller only asks for repos
// that have your commits. Shallow clones return nil: their "roots" are fake.
func Roots(ctx context.Context, info Info) []string {
	if info.Shallow {
		return nil
	}
	out, err := git(ctx, info.Path, "rev-list", "--max-parents=0", "--all")
	if err != nil {
		return nil // an empty repo has no commits: not an error
	}
	return strings.Fields(string(out))
}

// canonical returns emails plus what this repo's .mailmap maps them to, so a
// mailmap entry "Me <me@work> <me@home>" still finds commits when you only told
// us about me@home.
func canonical(ctx context.Context, info Info, emails []string) []string {
	set := map[string]bool{}
	args := []string{"check-mailmap"}
	for _, e := range emails {
		e = strings.ToLower(e)
		set[e] = true
		args = append(args, "<"+e+">")
	}
	if out, err := git(ctx, info.Path, args...); err == nil {
		for _, l := range strings.Split(string(out), "\n") {
			if i, j := strings.LastIndexByte(l, '<'), strings.LastIndexByte(l, '>'); i >= 0 && j > i {
				set[strings.ToLower(l[i+1:j])] = true
			}
		}
	}
	out := make([]string, 0, len(set))
	for e := range set {
		out = append(out, e)
	}
	return out
}

// Log returns the non-merge commits in the repository authored by any of
// emails (matched before or after .mailmap, case-insensitively) whose author
// date, on the author's own clock, falls in fromYear…toYear. Every ref is read
// (including other worktrees' HEADs) except stash, notes and filter-branch
// backups, so unmerged branches and work pushed from elsewhere count.
//
// Known limit: git applies --since to the *committer* date and stops walking
// after a few older commits. A commit whose committer date is more than two
// days older than its author date (forged dates, broken clocks) can be missed.
func Log(ctx context.Context, info Info, emails []string, fromYear, toYear int) ([]Commit, error) {
	if len(emails) == 0 {
		return nil, nil
	}
	emails = canonical(ctx, info, emails)
	want := map[string]bool{}
	args := []string{"log",
		"--exclude=refs/stash", "--exclude=refs/notes/*", "--exclude=refs/original/*", "--all",
		"--no-merges", "--use-mailmap", "--regexp-ignore-case", "--fixed-strings",
		"-z", "--no-ext-diff", "--no-textconv",
		// Committer date ≥ author date in practice, so this lower bound keeps
		// our commits while letting git stop walking old history early. Two
		// days of slack cover every time zone.
		"--since=" + time.Date(fromYear, 1, 1, 0, 0, 0, 0, time.UTC).AddDate(0, 0, -2).Format(time.RFC3339),
		"--format=%x1e%H%x1f%ae%x1f%aE%x1f%aI%x1f%s",
	}
	if !info.Partial {
		args = append(args, "--numstat", "-M")
	}
	for _, e := range emails {
		want[e] = true
		args = append(args, "--author=<"+e+">")
	}

	cmd := command(ctx, info.Path, args...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, wrapErr("log", err, &stderr)
	}
	commits, perr := parse(stdout, want, fromYear, toYear, info)
	if perr != nil {
		_, _ = io.Copy(io.Discard, stdout)
	}
	if err := cmd.Wait(); err != nil {
		return nil, wrapErr("log", err, &stderr)
	}
	return commits, perr
}

// parse reads `git log -z --numstat` output: a header token per commit
// ("\x1e" + fields joined by "\x1f", subject last), then one token per file,
// "added\tdeleted\tpath", or for renames "added\tdeleted\t" followed by two
// tokens, old and new path. Paths are never quoted with -z.
func parse(r io.Reader, want map[string]bool, fromYear, toYear int, info Info) ([]Commit, error) {
	br := bufio.NewReaderSize(r, 256*1024)
	var commits []Commit
	var cur *Commit
	skip := false // current commit is not ours / out of range: ignore its files
	flush := func() {
		if cur != nil && !skip {
			if info.Partial || info.Boundary[cur.Hash] {
				cur.Files = nil
			}
			commits = append(commits, *cur)
		}
		cur = nil
	}
	next := func() (string, error) {
		tok, err := br.ReadString(0)
		if err == io.EOF && tok == "" {
			return "", io.EOF
		}
		if err != nil && err != io.EOF {
			return "", err
		}
		return strings.TrimSuffix(tok, "\x00"), nil
	}

	for {
		tok, err := next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		tok = strings.TrimLeft(tok, "\n")
		if tok == "" {
			continue
		}
		if tok[0] == 0x1e {
			flush()
			head := strings.SplitN(tok[1:], "\x1f", 5)
			if len(head) != 5 {
				return nil, fmt.Errorf("unexpected log header %q", tok)
			}
			raw, mapped := strings.ToLower(head[1]), strings.ToLower(head[2])
			when, err := time.Parse(time.RFC3339, head[3])
			if err != nil {
				return nil, fmt.Errorf("commit %s: %w", head[0], err)
			}
			cur = &Commit{Hash: head[0], Email: mapped, When: when, Subject: head[4], Files: []File{}}
			// --author matched a substring of something else, or the year is out of range.
			y := when.Year()
			skip = !(want[raw] || want[mapped]) || y < fromYear || y > toYear
			continue
		}
		if cur == nil {
			return nil, fmt.Errorf("numstat before any commit: %q", tok)
		}
		f, rename, ok := parseNumstat(tok)
		if !ok {
			return nil, fmt.Errorf("commit %s: unexpected numstat %q", cur.Hash, tok)
		}
		if rename {
			if _, err := next(); err != nil { // old path
				return nil, fmt.Errorf("commit %s: truncated rename", cur.Hash)
			}
			if f.Path, err = next(); err != nil { // new path
				return nil, fmt.Errorf("commit %s: truncated rename", cur.Hash)
			}
		}
		if !skip {
			cur.Files = append(cur.Files, f)
		}
	}
	flush()
	return commits, nil
}

// parseNumstat parses "added\tdeleted\tpath"; binary files show "-". An empty
// path means a rename whose old and new paths follow as separate tokens.
func parseNumstat(tok string) (f File, rename, ok bool) {
	parts := strings.SplitN(tok, "\t", 3)
	if len(parts) != 3 {
		return File{}, false, false
	}
	f.Path = parts[2]
	if parts[0] == "-" && parts[1] == "-" {
		f.Binary = true
	} else {
		var err1, err2 error
		f.Added, err1 = strconv.Atoi(parts[0])
		f.Deleted, err2 = strconv.Atoi(parts[1])
		if err1 != nil || err2 != nil {
			return File{}, false, false
		}
	}
	return f, f.Path == "", true
}
