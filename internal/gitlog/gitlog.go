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
	"path"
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
	// git prints forward slashes on Windows too ("C:/x/.git"); make it a
	// native path. Compare common dirs with PathKey or os.SameFile.
	info.CommonDir = filepath.Clean(filepath.FromSlash(strings.TrimSuffix(lines[0], "\r")))
	info.Shallow = strings.TrimSpace(lines[1]) == "true"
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

// PathKey is p as a map key that does not depend on who spelt it: git
// writes "C:/x/.git" where Go writes `C:\x\.git`, and either may end with a
// separator or hold "." and ".." elements. Keys use forward slashes. On
// Windows backslashes count as separators and the drive letter is
// upper-cased; the rest keeps its case, because only the file system knows
// whether case matters (use os.SameFile when the path exists).
func PathKey(p string) string { return pathKey(p, filepath.Separator == '\\') }

func pathKey(p string, windows bool) string {
	if !windows {
		return path.Clean(p)
	}
	p = strings.ReplaceAll(p, `\`, "/")
	p = strings.TrimPrefix(p, "//?/") // extended-length prefix: //?/C:/x is C:/x
	unc := strings.HasPrefix(p, "//") && !strings.HasPrefix(p, "///")
	if len(p) >= 2 && p[1] == ':' && ('a' <= p[0] && p[0] <= 'z') {
		p = string(p[0]-'a'+'A') + p[1:]
	}
	p = path.Clean(p)
	if unc { // path.Clean squeezes the leading "//" of //server/share
		p = "/" + p
	}
	return p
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

// Log returns the non-merge commits in the repository authored by any of
// emails (case-insensitively) whose author date, on the author's own clock,
// falls in fromYear…toYear. Every ref is read (including other worktrees' HEADs)
// except stash, notes and filter-branch backups, so unmerged branches and work
// pushed from elsewhere count.
//
// A commit is yours when its author email before .mailmap OR after .mailmap is
// one of emails, or when it was made directly as the canonical address that
// .mailmap maps one of your commits to. Another address that .mailmap merely
// maps onto that same canonical address is not yours unless you listed it (or
// the canonical address). Each commit is returned once.
//
// git cannot filter on that itself: with --use-mailmap, --author only sees the
// rewritten author, and `git check-mailmap <email>` cannot resolve name+email
// entries ("New <new@x> Old <old@x>") without the name. So Log runs two git
// processes per repo, never one per commit: a cheap header-only walk that
// selects commits by their raw (%ae) and mapped (%aE) email, then one
// `--no-walk --stdin --numstat` over just the selected hashes for line counts.
//
// Known limit: git applies --since to the *committer* date and stops walking
// after a few older commits. A commit whose committer date is more than two
// days older than its author date (forged dates, broken clocks) can be missed.
func Log(ctx context.Context, info Info, emails []string, fromYear, toYear int) ([]Commit, error) {
	want := make(map[string]bool, len(emails))
	for _, e := range emails {
		if e = strings.ToLower(strings.TrimSpace(e)); e != "" {
			want[e] = true
		}
	}
	if len(want) == 0 {
		return nil, nil
	}

	// Pass 1: who wrote what, when. No diffs, so walking foreign commits is cheap.
	// %aE honours .mailmap with or without --use-mailmap; %ae never does.
	commits, err := run(ctx, info.Path, nil, func(r io.Reader) ([]Commit, error) {
		return parseHeaders(r, want, fromYear, toYear, info)
	}, "log",
		"--exclude=refs/stash", "--exclude=refs/notes/*", "--exclude=refs/original/*", "--all",
		"--no-merges", "-z",
		// Committer date ≥ author date in practice, so this lower bound keeps
		// our commits while letting git stop walking old history early. Two
		// days of slack cover every time zone.
		"--since="+time.Date(fromYear, 1, 1, 0, 0, 0, 0, time.UTC).AddDate(0, 0, -2).Format(time.RFC3339),
		"--format=%x1e%H%x1f%ae%x1f%aE%x1f%aI%x1f%s",
	)
	if err != nil || info.Partial {
		return commits, err
	}

	// Pass 2: line counts of the selected commits only. Shallow boundaries are
	// skipped: their diff is the whole tree and is dropped anyway.
	byHash := make(map[string]*Commit, len(commits))
	var hashes strings.Builder
	for i := range commits {
		if commits[i].Files != nil {
			byHash[commits[i].Hash] = &commits[i]
			hashes.WriteString(commits[i].Hash)
			hashes.WriteByte('\n')
		}
	}
	if len(byHash) == 0 {
		return commits, nil
	}
	_, err = run(ctx, info.Path, strings.NewReader(hashes.String()), func(r io.Reader) ([]Commit, error) {
		return nil, parseNumstats(r, byHash)
	}, "log", "--no-walk=unsorted", "--stdin", "-z", "--no-ext-diff", "--no-textconv",
		"--numstat", "-M", "--format=%x1e%H")
	if err != nil {
		return nil, err
	}
	return commits, nil
}

// run streams the stdout of one git invocation into read.
func run(ctx context.Context, dir string, stdin io.Reader, read func(io.Reader) ([]Commit, error), args ...string) ([]Commit, error) {
	cmd := command(ctx, dir, args...)
	cmd.Stdin = stdin
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, wrapErr(args[0], err, &stderr)
	}
	commits, perr := read(stdout)
	if perr != nil {
		_, _ = io.Copy(io.Discard, stdout)
	}
	if err := cmd.Wait(); err != nil {
		return nil, wrapErr(args[0], err, &stderr)
	}
	return commits, perr
}

// parseHeaders reads header-only `git log -z` output, one token per commit:
// "\x1e" + hash, raw email, mapped email, author date, subject (joined by
// "\x1f", subject last), and keeps, in git's order, the commits whose author
// year is in range and that are yours:
//
//   - the raw or the mapped email is wanted (you listed it), or
//   - the raw email is the canonical address that .mailmap gives one of your
//     commits: if your me@home maps to me@work, commits made as me@work are
//     yours too. Someone else mapped onto me@work is not: their raw email
//     is not a canonical address of yours.
//
// The canonical addresses are only known after the whole walk (4-field
// entries need the author name, which only the commits carry), so the other
// headers are held until the end. Files is nil when line counts will not be
// read (partial clone, shallow boundary), else empty, to be filled.
func parseHeaders(r io.Reader, want map[string]bool, fromYear, toYear int, info Info) ([]Commit, error) {
	type header struct {
		fields      []string // hash, raw, mapped, date, subject
		raw, mapped string   // lowercased
		listed      bool     // raw or mapped is wanted
	}
	var heads []header
	canonical := map[string]bool{} // mapped emails of your listed commits
	err := readLog(r, func(tok string) error {
		f := strings.SplitN(tok, "\x1f", 5)
		if len(f) != 5 {
			return fmt.Errorf("unexpected log header %q", tok)
		}
		h := header{fields: f, raw: strings.ToLower(f[1]), mapped: strings.ToLower(f[2])}
		h.listed = want[h.raw] || want[h.mapped]
		if h.listed {
			canonical[h.mapped] = true
		}
		heads = append(heads, h)
		return nil
	}, func(File) error {
		return errors.New("unexpected numstat in header-only log")
	})
	if err != nil {
		return nil, err
	}

	var commits []Commit
	for _, h := range heads {
		if !h.listed && !canonical[h.raw] {
			continue
		}
		when, err := time.Parse(time.RFC3339, h.fields[3])
		if err != nil {
			return nil, fmt.Errorf("commit %s: %w", h.fields[0], err)
		}
		if y := when.Year(); y < fromYear || y > toYear {
			continue
		}
		c := Commit{Hash: h.fields[0], Email: h.mapped, When: when, Subject: h.fields[4]}
		if !info.Partial && !info.Boundary[c.Hash] {
			c.Files = []File{}
		}
		commits = append(commits, c)
	}
	return commits, nil
}

// parseNumstats reads `git log -z --numstat --format=%x1e%H` output and
// appends each file to its commit in byHash.
func parseNumstats(r io.Reader, byHash map[string]*Commit) error {
	var cur *Commit
	return readLog(r, func(tok string) error {
		cur = byHash[tok]
		if cur == nil {
			return fmt.Errorf("git log returned unrequested commit %q", tok)
		}
		return nil
	}, func(f File) error {
		if cur == nil {
			return fmt.Errorf("numstat before any commit: %q", f.Path)
		}
		cur.Files = append(cur.Files, f)
		return nil
	})
}

// readLog tokenises `git log -z [--numstat]` output: a header token per commit
// ("\x1e" + the --format fields), passed to header without the "\x1e", then
// one token per file, "added\tdeleted\tpath", or for renames
// "added\tdeleted\t" followed by two tokens, old and new path. Paths are never
// quoted with -z.
func readLog(r io.Reader, header func(string) error, file func(File) error) error {
	br := bufio.NewReaderSize(r, 256*1024)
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
			return err
		}
		tok = strings.TrimLeft(tok, "\n")
		if tok == "" {
			continue
		}
		if tok[0] == 0x1e {
			if err := header(tok[1:]); err != nil {
				return err
			}
			continue
		}
		f, rename, ok := parseNumstat(tok)
		if !ok {
			return fmt.Errorf("unexpected numstat %q", tok)
		}
		if rename {
			if _, err := next(); err != nil { // old path
				return fmt.Errorf("truncated rename %q", tok)
			}
			if f.Path, err = next(); err != nil { // new path
				return fmt.Errorf("truncated rename %q", tok)
			}
		}
		if err := file(f); err != nil {
			return err
		}
	}
	return nil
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
