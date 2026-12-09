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
   Allowed so far: charmbracelet (bubbletea, lipgloss, harmonica).
   Git is read by running the system `git` (see `internal/gitlog`); go-git was
   measured and rejected (1.9 s vs 0.1 s on a real ~/Projects, and no .mailmap).
5. Code, comments and identifiers in English. User-facing strings live in
   `internal/i18n` only.
6. Never commit or push; the orchestrator does that.
7. Update `docs/PROGRESS.md` only when your task says so.

## Layout (target)

```
cmd/gitstories/     main, flags
internal/scan/      find repos under a path (skip node_modules, vendor, .cache…)
internal/gitlog/    run git: repo facts (Inspect) and your commits (Log)
internal/collect/   pipeline: scan → inspect → identity → log → dedup → group → stats
internal/stats/     Report struct + all calculations (pure, well tested)
internal/testrepo/  helpers that build throw-away repos in tests
internal/i18n/      all user-facing text
internal/tui/       Bubble Tea stories (reads a Report), one file per story, each
                    with its own Scene; scenes.go = shared scene-pair registry;
                    theme.go = Omarchy and ANSI themes, preset.go = built-in
                    dark/light themes and how --theme picks one
internal/fx/        visual engine: easing, colour, shapes, scenes, backgrounds,
                    transitions, the full-screen fill pass of the built-in
                    themes (fill.go) (pure; its package doc has the spotlight and
                    attention rules and how to add a shape or an effect)
docs/ART-DIRECTION.md  the 11 scenes, the Scene API and the contrast rule
internal/card/      SVG card (reads a Report)
```

## Known traps

- **The same repo is often cloned several times** (e.g. 4 clones of one project
  under ~/Projects). Commits are deduplicated by hash, and clones are grouped into
  one project by shared root commit, shared commit or same origin URL.
- **Rebased copies:** a fork with rewritten history has the same commits under new
  hashes. Commits with the same author email + author time + subject count once.
- **Worktrees** (`.git` is a file) share one repo: read once (same common dir).
- **Shallow clones:** the boundary commit's diff is the whole tree. Its line
  counts are dropped (`Files == nil`) and another clone's copy is preferred.
- **Time zones:** every date/hour/year uses the commit's own offset (`%aI`), never
  the machine's zone or UTC.
