# Progress

Target: v1.0.0 released **Tue 2026-12-15** (hard limit Fri 12-18).

| Phase | What | Owner | Status |
|---|---|---|---|
| F0 | Name, scope, repo | Claude Code (+ Gemini research) | done 2026-12-01 |
| F1 | Stats engine + `--json` | Claude Code, Opus 5.5 high; review Gemini 4 Neon xhigh | done 2026-12-01 |
| F2 | TUI stories | Claude Code | step 1/2 done (story system + 2 stories), waiting for OK |
| F3 | SVG card (parallel, worktree `feat/svg-card`) | Gemini Orchestrator via agy | in progress |
| F4 | GoReleaser, AUR, README, demo GIF | Gemini 4 Hydrogen via agy | todo |
| F5 | Beta with friends, fixes | Claude Code | todo |
| F6 | Launch | Pablo | todo |

## F1 · Stats engine (2026-12-01)

Branch `feat/stats-engine` (commit 9bc0e52), merged into `main` (fast-forward) on 2026-12-03.

- `gitstories [path] [--year N] [--email ADDR]… [--json] [--version]`; flags may
  come after the path. Without `--json` it prints a 4-line text summary until F2.
- **Contract:** `stats.Report`, `schema_version: 1` (`internal/stats/report.go`).
  Renderers need nothing else: calendar per day, months, streak, hour×weekday grid,
  persona + the metric that earned it, languages, projects, busiest day, biggest
  commit, words + commit kinds, previous year.
- **Engine:** system `git log -z --numstat` in parallel, not go-git (1.9 s vs
  0.1 s on ~/Projects, and go-git ignores .mailmap). Never touches the network.
- **Measured:** `~/Projects` (10 repos) in ~110 ms; whole `~` in ~160 ms. Target was 5 s.
- **Real-data checks:** 248 commits / 17 active days, cross-checked with plain
  git (301 hashes − 53 rebased copies from the `Nasa` clone = 248). Output is
  byte-identical across runs.
- **Traps handled:** clones, forks, worktrees, shallow and partial clones,
  rebased copies, stash/notes refs, merges, .mailmap both ways, per-commit time
  zone, user git config that changes output. See AGENTS.md "Known traps".
- **Cross-review:** Gemini 4 Neon xhigh, 18 findings → 16 fixed, 1 false
  positive, 1 accepted limit. Details: `docs/reviews/2026-12-01-f1-neon.md`.
- **Tests:** 38 tests, real throw-away repos built in `t.TempDir()`;
  `go test -race ./...` green.

Open for F2: persona thresholds were tuned by reasoning, not on many users;
revisit in F5 beta. `Words.Top` mixes English and Spanish stop words only.

## F2 · TUI stories — step 1: story system (2026-12-03)

Branch `feat/tui` (from `main` after merging F1). Not committed yet.

- `internal/tui`: Bubble Tea **v2** + lipgloss v2 + harmonica. Reads only a
  `stats.Report` (plus the scanned folder, for display).
  - Keys: → / space / enter / l next, ← / h / backspace back, q / esc / Ctrl-C quit.
    On the first/last story the key does nothing (no wrap-around).
  - Progress bar on top: one segment per story; with `--autoplay` the current
    segment fills up over 5 s, then the next story; quits after the last one.
  - Animation: one critically damped spring per story (no overshoot, so
    counters never show a wrong number); frames stop when it settles (no idle CPU).
  - Layout: min 60×20 (below it, a "make the terminal bigger" message);
    content max 110 columns, centred both ways; every frame is clipped to the
    terminal. Blank lines between blocks are dropped first when space is short.
  - Theme: Omarchy `colors.toml` from `$XDG_STATE_HOME/omarchy/current/theme`
    (current Omarchy) or `~/.config/omarchy/current/theme` (older; also
    `alacritty.toml`); otherwise the 16 ANSI colours. A grey theme accent is
    replaced by the theme's blue. Calendar levels use different glyphs
    (· ░ ▒ ▓ █), so it still reads without colour.
- Stories done: **1 Intro** (year, repos found, clones merged, projects with
  commits, which emails count) and **2 Commits** (big number, active days and %
  of the year, average per active day, calendar that fills week by week, legend
  with the real commit ranges of each shade, busiest month).
- `cmd/gitstories`: `--autoplay`; the stories start only when stdout is a
  terminal and there are commits, otherwise the plain-text summary is printed.
- Text: all in `i18n.EN.Stories`.
- New deps (all charmbracelet): bubbletea/v2, lipgloss/v2, harmonica,
  x/term (is stdout a terminal), x/ansi (clip lines); tests only:
  x/exp/teatest/v2, x/exp/golden.
- Tests: golden screens as plain text in
  `internal/tui/testdata/TestScreens/` (80×24, 120×40, 200×60); every story ×
  10 sizes × 5 animation points stays inside the terminal; keys (teatest),
  autoplay ends by itself, animation settles and stops ticking, stale frames
  ignored, theme loading (new/old Omarchy, broken file, none).
  Smoke test on real data in a pty (80×24, `--autoplay`): exits 0 after 10 s.

Step 2 (Sonnet): stories 3–11 + summary, following `buildStories` in
`internal/tui/stories.go`: add one `story{id, render}` per SCOPE item.
