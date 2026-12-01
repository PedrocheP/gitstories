# Progress

Target: v1.0.0 released **Tue 2026-12-15** (hard limit Fri 12-18).

| Phase | What | Owner | Status |
|---|---|---|---|
| F0 | Name, scope, repo | Claude Code (+ Gemini research) | done 2026-12-01 |
| F1 | Stats engine + `--json` | Claude Code, Opus 5.5 high; review Gemini 4 Neon xhigh | done 2026-12-01 |
| F2 | TUI stories | Claude Code | todo |
| F3 | SVG card (parallel, worktree `feat/svg-card`) | Gemini Orchestrator via agy | todo |
| F4 | GoReleaser, AUR, README, demo GIF | Gemini 4 Hydrogen via agy | todo |
| F5 | Beta with friends, fixes | Claude Code | todo |
| F6 | Launch | Pablo | todo |

## F1 · Stats engine (2026-12-01)

Branch `feat/stats-engine` (commit 9bc0e52, pushed; not merged into main yet).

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
