// Package collect runs the whole pipeline: find repos, read your commits in
// parallel, deduplicate them across clones, group clones into projects and
// compute the stats.Report.
package collect

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"

	"github.com/PedrocheP/gitstories/internal/gitlog"
	"github.com/PedrocheP/gitstories/internal/scan"
	"github.com/PedrocheP/gitstories/internal/stats"
)

// Options configures a run.
type Options struct {
	Root   string   // folder to scan
	Year   int      // year to report
	Emails []string // extra author emails (--email)
	// NoConfigEmails ignores user.email from git config (tests use it).
	NoConfigEmails bool
}

// Result is the report plus non-fatal problems (unreadable repos…).
type Result struct {
	Report   stats.Report
	Warnings []string
}

// ErrNoIdentity means we do not know which commits are yours.
var ErrNoIdentity = fmt.Errorf("no author email")

// Run executes the pipeline.
func Run(ctx context.Context, opt Options) (Result, error) {
	var res Result
	if _, err := exec.LookPath("git"); err != nil {
		return res, gitlog.ErrNoGit
	}
	paths, err := scan.Repos(opt.Root)
	if err != nil {
		return res, err
	}
	if len(paths) == 0 {
		// Maybe Root is a sub-folder of a repository.
		if out, err := exec.CommandContext(ctx, "git", "-C", opt.Root, "rev-parse", "--show-toplevel").Output(); err == nil {
			paths = []string{filepath.Clean(strings.TrimSpace(string(out)))}
		}
	}

	// 1. Inspect every repo. Worktrees of one repo share a common dir and are
	// read once, through the main working tree when it was found.
	infos := make([]gitlog.Info, len(paths))
	errs := make([]error, len(paths))
	parallel(len(paths), func(i int) { infos[i], errs[i] = gitlog.Inspect(ctx, paths[i]) })
	if err := ctx.Err(); err != nil {
		return res, err
	}
	var repos []gitlog.Info
	var configEmails []string // user.email of every worktree, not just the one we read
	byDir := newDirIndex()
	for i, info := range infos {
		if errs[i] != nil {
			res.Warnings = append(res.Warnings, fmt.Sprintf("%s: %v", paths[i], errs[i]))
			continue
		}
		if info.Email != "" {
			configEmails = append(configEmails, info.Email)
		}
		if k, ok := byDir.lookup(info.CommonDir); ok {
			if info.Main && !repos[k].Main {
				repos[k] = info
			}
			continue
		}
		byDir.add(info.CommonDir, len(repos))
		repos = append(repos, info)
	}

	// 2. Who are you?
	emails := identity(ctx, opt, configEmails)
	if len(emails) == 0 {
		return res, ErrNoIdentity
	}

	// 3. Read commits (this year and last year, for the comparison), then the
	// root commits of the repos that have some (walking every history of a big
	// third-party clone you never touched would be wasted time).
	logs := make([][]gitlog.Commit, len(repos))
	roots := make([][]string, len(repos))
	errs = make([]error, len(repos))
	parallel(len(repos), func(i int) {
		logs[i], errs[i] = gitlog.Log(ctx, repos[i], emails, opt.Year-1, opt.Year)
		if len(logs[i]) > 0 {
			roots[i] = gitlog.Roots(ctx, repos[i])
		}
	})
	if err := ctx.Err(); err != nil {
		return res, err
	}
	for i := range repos {
		if errs[i] != nil {
			res.Warnings = append(res.Warnings, fmt.Sprintf("%s: %v", repos[i].Path, errs[i]))
		}
	}

	commits, scanInfo, clones := merge(repos, roots, logs, opt.Year)
	r := stats.Compute(commits, opt.Year)
	r.Identity = emails
	r.Scan = scanInfo
	for i := range r.Projects {
		r.Projects[i].Clones = clones[r.Projects[i].Name]
	}
	res.Report = r
	return res, nil
}

// dirIndex finds the repo already read for a git common dir, however the
// path is spelt: forward or back slashes (gitlog.PathKey), or another name
// for the same folder that only the file system can tell (os.SameFile):
// different case on macOS and Windows, a symlink such as /tmp or
// /var -> /private/var on macOS, an 8.3 short name on Windows.
type dirIndex struct {
	keys  map[string]int
	stats []dirStat
}

type dirStat struct {
	fi os.FileInfo
	i  int
}

func newDirIndex() *dirIndex { return &dirIndex{keys: map[string]int{}} }

func (d *dirIndex) lookup(dir string) (int, bool) {
	if i, ok := d.keys[gitlog.PathKey(dir)]; ok {
		return i, true
	}
	fi, err := os.Stat(dir)
	if err != nil {
		return 0, false
	}
	for _, s := range d.stats {
		if os.SameFile(fi, s.fi) {
			return s.i, true
		}
	}
	return 0, false
}

func (d *dirIndex) add(dir string, i int) {
	d.keys[gitlog.PathKey(dir)] = i
	if fi, err := os.Stat(dir); err == nil {
		d.stats = append(d.stats, dirStat{fi, i})
	}
}

// identity is --email plus user.email from git config (global and per repo),
// lowercased, sorted and unique.
func identity(ctx context.Context, opt Options, configEmails []string) []string {
	set := map[string]bool{}
	for _, e := range opt.Emails {
		if e = strings.ToLower(strings.TrimSpace(e)); e != "" {
			set[e] = true
		}
	}
	if !opt.NoConfigEmails {
		if out, err := exec.CommandContext(ctx, "git", "config", "--global", "--get", "user.email").Output(); err == nil {
			if e := strings.ToLower(strings.TrimSpace(string(out))); e != "" {
				set[e] = true
			}
		}
		for _, e := range configEmails {
			set[e] = true
		}
	}
	out := make([]string, 0, len(set))
	for e := range set {
		out = append(out, e)
	}
	sort.Strings(out)
	return out
}

// merge deduplicates commits across repos and names their projects.
//
// Repos are first grouped into projects: same root commit, same commit hash
// or same origin URL. Then, two commits are the same when they share a hash
// (clones, forks) or, within one project, the same author email, author time
// and subject (the copy left behind by a rebase or cherry-pick). The copy with
// known line counts wins.
// It also returns what was scanned (Scan.Projects counts every group, active
// or not) and how many repos (clones) each project name has.
func merge(repos []gitlog.Info, roots [][]string, logs [][]gitlog.Commit, year int) ([]stats.Commit, stats.Scan, map[string]int) {
	uf := newUnionFind(len(repos))
	byRoot := map[string]int{}
	byRemote := map[string]int{}
	for i, r := range repos {
		// Shallow clones have no real root, so the remote URL is what ties them.
		if u := normalizeRemote(r.Remote); u != "" {
			if j, ok := byRemote[u]; ok {
				uf.union(i, j)
			} else {
				byRemote[u] = i
			}
		}
		for _, root := range roots[i] {
			if j, ok := byRoot[root]; ok {
				uf.union(i, j)
			} else {
				byRoot[root] = i
			}
		}
	}

	firstRepo := map[string]int{}
	for i, cs := range logs {
		for _, c := range cs {
			if j, ok := firstRepo[c.Hash]; ok {
				uf.union(i, j)
			} else {
				firstRepo[c.Hash] = i
			}
		}
	}

	type kept struct {
		c    gitlog.Commit
		repo int
	}
	var all []kept
	byHash := map[string]int{} // hash → index in all
	byKey := map[string]int{}
	scanInfo := stats.Scan{Repos: len(repos)}
	for i, cs := range logs {
		hasYear := false
		for _, c := range cs {
			if c.When.Year() == year {
				hasYear = true
			}
			key := fmt.Sprintf("%d|%s|%d|%s|%s", uf.find(i), c.Email, c.When.Unix(), c.When.Format("-0700"), c.Subject)
			k, ok := byHash[c.Hash]
			if !ok {
				k, ok = byKey[key]
			}
			if ok {
				if all[k].c.Files == nil && c.Files != nil {
					all[k] = kept{c, i}
				}
				continue
			}
			byHash[c.Hash] = len(all)
			byKey[key] = len(all)
			all = append(all, kept{c, i})
		}
		if hasYear {
			scanInfo.ReposWithCommits++
		}
	}

	names := projectNames(repos, uf)
	// Every group is a project found on disk, active this year or not. Repos
	// without your commits have no root commits read (see Run), so they are
	// grouped by origin URL only: the count may be slightly high, never low.
	scanInfo.Projects = len(names)
	clones := map[string]int{}
	for i := range repos {
		clones[names[uf.find(i)]]++
	}
	out := make([]stats.Commit, len(all))
	for i, k := range all {
		out[i] = stats.Commit{
			Hash: k.c.Hash, Project: names[uf.find(k.repo)],
			When: k.c.When, Subject: k.c.Subject,
		}
		if k.c.Files != nil {
			out[i].Files = make([]stats.File, len(k.c.Files))
			for j, f := range k.c.Files {
				out[i].Files[j] = stats.File(f)
			}
		}
	}
	return out, scanInfo, clones
}

// projectNames picks one name per group: the most common origin repo name
// among its clones, else the most common folder name; ties go alphabetical.
// Different groups with the same name get " (2)", " (3)"… in path order.
func projectNames(repos []gitlog.Info, uf *unionFind) map[int]string {
	remote := map[int]map[string]int{}
	folder := map[int]map[string]int{}
	var groups []int
	for i, r := range repos {
		g := uf.find(i)
		if remote[g] == nil {
			remote[g], folder[g] = map[string]int{}, map[string]int{}
			groups = append(groups, g)
		}
		if n := repoName(r.Remote); n != "" {
			remote[g][n]++
		}
		folder[g][filepath.Base(r.Path)]++
	}
	sort.Ints(groups)
	names := map[int]string{}
	taken := map[string]bool{}
	for _, g := range groups {
		base := mostCommon(remote[g])
		if base == "" {
			base = mostCommon(folder[g])
		}
		n := base
		for k := 2; taken[n]; k++ {
			n = fmt.Sprintf("%s (%d)", base, k)
		}
		taken[n] = true
		names[g] = n
	}
	return names
}

// repoName extracts "thing" from git@github.com:me/thing.git,
// https://host/me/thing(.git)(/), /local/path/thing or a Windows path such
// as `C:\src\thing` (a clone of a local folder records it as its origin).
func repoName(url string) string {
	url = strings.TrimRight(strings.TrimSpace(url), `/\`)
	if i := strings.LastIndexAny(url, `/:\`); i >= 0 {
		url = url[i+1:]
	}
	return strings.TrimSuffix(url, ".git")
}

// normalizeRemote makes https and ssh spellings of one URL equal:
// "git@github.com:Me/Thing.git" and "https://github.com/me/thing" both become
// "github.com/me/thing". Backslashes count as slashes, so the two spellings
// of a local Windows origin (`C:\src\thing`, C:/src/thing) are equal too.
func normalizeRemote(url string) string {
	u := strings.ToLower(strings.ReplaceAll(strings.TrimSpace(url), `\`, "/"))
	if i := strings.Index(u, "://"); i >= 0 {
		u = u[i+3:]
	} else if at, colon := strings.Index(u, "@"), strings.Index(u, ":"); colon > 0 && (at < 0 || at < colon) && !strings.HasPrefix(u, "/") {
		u = u[:colon] + "/" + u[colon+1:] // scp-like: user@host:path
	}
	if at := strings.Index(u, "@"); at >= 0 && at < strings.Index(u+"/", "/") {
		u = u[at+1:]
	}
	return strings.TrimSuffix(strings.TrimRight(u, "/"), ".git")
}

func mostCommon(m map[string]int) string {
	best, n := "", 0
	for k, v := range m {
		if v > n || (v == n && k < best) {
			best, n = k, v
		}
	}
	return best
}

// parallel runs f(0…n-1) on up to NumCPU goroutines.
func parallel(n int, f func(i int)) {
	sem := make(chan struct{}, runtime.NumCPU())
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		sem <- struct{}{}
		go func(i int) {
			defer func() { <-sem; wg.Done() }()
			f(i)
		}(i)
	}
	wg.Wait()
}

type unionFind struct{ parent []int }

func newUnionFind(n int) *unionFind {
	p := make([]int, n)
	for i := range p {
		p[i] = i
	}
	return &unionFind{p}
}

func (u *unionFind) find(i int) int {
	for u.parent[i] != i {
		u.parent[i] = u.parent[u.parent[i]]
		i = u.parent[i]
	}
	return i
}

// union keeps the smaller index as the root so results do not depend on order.
func (u *unionFind) union(a, b int) {
	a, b = u.find(a), u.find(b)
	if a > b {
		a, b = b, a
	}
	u.parent[b] = a
}
