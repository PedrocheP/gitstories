# gitstories — rules for every coding agent

`gitstories` is a single Go binary that finds every git repo under a folder,
merges *your* commits from all of them (several author emails allowed) and shows
your year as full-screen animated "stories" in the terminal, plus an SVG card
for a GitHub profile README. **100 % offline: no network calls, ever.**

Two agents work on this repo (Claude Code and Gemini via Antigravity), so:

1. **Only touch the files your task names.** If you need a change elsewhere, say so
   in your final message instead of making it.
2. **The contract is `stats.Report`** (`internal/stats`), serialised by
   `gitstories --json`. The TUI and the SVG card only read a `Report`; they never
   read git themselves. Changing its fields is an explicit, separate task.
3. Before you finish: `gofmt -l .` prints nothing, `go vet ./...` and
   `go test ./...` pass.
4. No new dependency without a one-line reason in your final message.
   Allowed so far: charmbracelet (bubbletea, lipgloss, harmonica), go-git.
5. Code, comments and identifiers in English. User-facing strings live in
   `internal/i18n` only.
6. Never commit or push; the orchestrator does that.
7. Update `docs/PROGRESS.md` only when your task says so.

## Layout (target)

```
cmd/gitstories/     main, flags
internal/scan/      find repos under a path (skip node_modules, vendor, .cache…)
internal/gitlog/    read commits of one repo for one identity and year
internal/stats/     Report struct + all calculations (pure, well tested)
internal/i18n/      all user-facing text
internal/tui/       Bubble Tea stories (reads a Report)
internal/card/      SVG card (reads a Report)
```

## Known traps

- **The same repo is often cloned several times** (e.g. 4 clones of one project
  under ~/Projects). Deduplicate commits by hash across repos, and group clones
  into one "project" (same root commit) for per-project stats.
