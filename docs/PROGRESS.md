# Progress

Target: v1.0.0 released **Tue 2026-12-15** (hard limit Fri 12-18).

| Phase | What | Owner | Status |
|---|---|---|---|
| F0 | Name, scope, repo | Claude Code (+ Gemini research) | done 2026-12-01 |
| F1 | Stats engine + `--json` | Claude Code, Opus 5.5 high; review Gemini 4 Neon xhigh | done 2026-12-01 |
| F2 | TUI stories | Claude Code | step 1 approved 2026-12-03; step 2 (stories 3–11) approved 2026-12-08 → F2 done |
| F3 | SVG card (parallel, worktree `feat/svg-card`) | Gemini Orchestrator via agy | done 2026-12-03, merged into main |
| F4 | GoReleaser, AUR, README, demo GIF | Gemini via agy; reviewed by Claude Code | done 2026-12-08 |
| F5 | Beta with friends, fixes | Claude Code | review fixes merged 2026-12-08; beta Fri 12-11 |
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
  positive, 1 accepted limit. The full review is not kept in the repo.
- **Tests:** 38 tests, real throw-away repos built in `t.TempDir()`;
  `go test -race ./...` green.

Open for F2: persona thresholds were tuned by reasoning, not on many users;
revisit in F5 beta. `Words.Top` mixes English and Spanish stop words only.

## F2 · TUI stories — step 1: story system (2026-12-03)

Branch `feat/tui` (from `main` after merging F1; `main` with F3 merged back in). Approved 2026-12-03.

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
  ignored, theme loading (new/old Omarchy, broken file, none), emails hidden
  with `--autoplay` (recordings get shared).
  Smoke test on real data in a pty (80×24, `--autoplay`): exits 0 after 10 s.

## F2 · TUI stories — step 2: stories 3–11 (2026-12-03)

Branch `feat/tui`. Approved 2026-12-08, merged into `main` (fast-forward).

- **Stories** (`internal/tui/stories.go`, one `story{id, render}` each, SCOPE
  order): 3 `streak`, 4 `rhythm`, 5 `persona`, 6 `languages`, 7 `projects`,
  8 `lines` (busiest day, lines added/deleted with the "per 100 added" ratio,
  biggest commit), 9 `words` (top words + commit kinds), 10 `vs-last-year`,
  11 `summary`.
- **Skipped when there is no data** (so the progress bar only counts real
  pages): streak (0 days), rhythm (empty grid), languages (none), projects (no
  project with commits), lines (no busiest day, no lines and no biggest
  commit; each part is also left out on its own), words (no words, no kinds),
  vs-last-year (`CommitsChangePct == nil`). Intro, commits, persona and summary
  always show.
- **Every number says what it is and why:** a muted line under each block
  explains how to read it (what a streak is, what the shades mean, that lock
  files/vendored files are not counted, that clones count as one project…).
  Persona: the metric that earned it, with `i18n.EN.PersonaWhy` and
  `PersonaTaglines`, the same strings as the card (a test checks that the card
  prints the same sentence). Calendar and hour × weekday legends print the
  real commit range of each shade, from `internal/heat` (`heatLegend`).
- **Bars** (`barRows`): `█` filled, `░` empty, eighths of a cell while they
  grow, values aligned in columns; they read without colour.
- **Summary + save:** "Press S to save your card as gitstories-<year>.svg".
  `S` only works on the last story; it calls `card.Render` with the default
  options (no repo names, no emails) and writes into `Options.SaveDir` ("" =
  current folder). The result ("Saved …" / "Could not save the card: …") shows
  on the summary and clears when you leave it. Footer of the last story now
  says `s save card`.
- **Safety:** names that come from repos (projects, languages, commit
  subject, words) go through `clean()`: control characters become spaces, so
  a commit message cannot send escape sequences to the terminal. Tested.
- **Text:** only in `internal/i18n` (new `Stories.Streak … Summary`,
  `Text.WeekdaysLong`). The big-number font got `+ - . %`.
- **Not touched:** `stats`, `gitlog`, `card`, `cmd/gitstories` (no field was
  missing from `stats.Report`).
- **Tests:** `TestScreens` golden for all 11 stories × 80×24, 120×40, 200×60
  (stories 1–2 only changed in the progress bar and the `n/11` counter);
  `TestFitsEverySize` now runs 6 reports (sample, one commit, leap year,
  very long/wide names and huge numbers, corrupt values, empty) × every story ×
  10 sizes × 5 animation points; plus order and skip rules, content of every
  story, persona sentence = card sentence, save (right file, SVG, no names or
  emails, nothing saved outside the summary, error shown), hostile text, and
  percentage formatting. `go test -race ./...` green.
- **Smoke test on real data in a pty** (80×24, `~/Projects`): → to the last
  story, `s` writes `gitstories-2026.svg` (only the brand and `@media` match a
  search for names/emails), `q` exits 0.
- Decision 2026-12-08: with `--autoplay` only emails are hidden; project names
  (stories 7, 8, 9) stay. The demo GIF is recorded on generated sample repos
  (F4 `scripts/demo-repos.sh`), never on real ones, and the README says so.

## F3 · SVG card (2026-12-03)

Built by Gemini Orchestrator (Neon) via `agy --mode accept-edits` in worktree
`../gitstories-svg-card` (branch `feat/svg-card`), reviewed by Claude Code,
merged into `main` (267871b).

- `gitstories card [path] [-o FILE|-] [--show-repos] [--input FILE|-]`
  (+ `--year`, `--email` when scanning). Default file `gitstories-<year>.svg`.
- 840×440 (840×516 with `--show-repos`), light/dark via
  `prefers-color-scheme`, no script/external resources (works in an `<img>`
  on GitHub). Persona with the metric that earned it, KPIs, calendar,
  languages, months, busiest day, vs last year.
- Privacy: never reads emails, commit words or the biggest commit; project
  names only with `--show-repos` (top 3). Tested.
- Review changes: calendar legend shows the commit range of each shade
  (`0 · 1–2 · 3–5 · 6–19 · 20–93 commits a day`), computed by the new
  `internal/heat` package that the TUI uses too; `--input` with `--year` or
  `--email` is an error instead of silently ignoring them.
- Shared text: persona names, taglines, "why" sentences, month and weekday
  names live once in `i18n.Text`; the card's strings are `i18n.EN.Card`.
- agy note: in `--mode accept-edits` headless, any shell command not in
  `permissions.allow` ends the run. Pass `--settings` with an allow-list
  (go, gofmt, read-only tools, git status/diff/log/show; never commit/push).
- Known: `gitstories card` is always the subcommand; to scan a folder named
  `card`, write `gitstories ./card`.

## F4 · Packaging, CI and README (2026-12-08)

Branch `feat/release` (worktree `../gitstories-release`).

- **GoReleaser** (`.goreleaser.yaml`, v2): builds `gitstories` (`./cmd/gitstories`)
  for `linux`/`darwin`/`windows` × `amd64`/`arm64` with `CGO_ENABLED=0`, `-trimpath`,
  and `-ldflags "-s -w -X main.version={{.Version}}"` (matching `var version` in
  `cmd/gitstories/main.go`); packages `tar.gz` (`zip` on Windows) with `LICENSE` and
  `README.md`, plus `checksums.txt`.
- **GitHub Actions:** `.github/workflows/ci.yml` (`gofmt -l`, `go vet`,
  `go test -race ./...` on push/PR) and `.github/workflows/release.yml` (runs
  GoReleaser v2 on `v*` tags), both using `go-version-file: go.mod`.
- **AUR** (`packaging/aur/PKGBUILD` + `.SRCINFO`): `gitstories-bin` for `x86_64`
  and `aarch64`, downloading the GitHub Release `tar.gz`, `depends=('git')`, MIT
  license, and marked SHA256 placeholders to fill from `checksums.txt` at release
  time. `.SRCINFO` generated with `makepkg --printsrcinfo`.
- **Demo repos & VHS:** `scripts/demo-repos.sh` creates 5 deterministic sample repos
  (4 projects + 1 local clone, fake `alex@demo.local` identity, 2025 + 2026 commits
  across all 12 months, multiple hours/weekends, 15-day streak, 5 languages,
  `feat:`/`fix:`/`refactor:`/`docs:`/`test:`/`chore:`/`wip:` messages) with isolated
  git config (`GIT_CONFIG_GLOBAL=/dev/null`). Verified byte-identical `--json` across
  runs and all 11 stories populated. `demo.tape` targets ~100×32 dark theme
  (`Catppuccin Mocha`) running `gitstories --autoplay` (~60 s) to `docs/demo.gif`.
- **README.md:** demo GIF placeholder (`docs/demo.gif`) noting generated sample
  repos, one-line install (AUR, `go install`, Releases), 100 % local/offline,
  feature overview, exact CLI & `card` flags from code, Omarchy theme paths, card
  privacy guarantees, VHS recording command, and MIT license.
- **Checked by Claude Code (2026-12-08):** `goreleaser check` and
  `goreleaser release --snapshot --clean` (6 archives, `LICENSE` + `README.md` +
  binary at the archive root, as the PKGBUILD expects); `makepkg --printsrcinfo`
  equals `.SRCINFO`; `demo-repos.sh` gives identical `--json` on two runs;
  `docs/demo.gif` recorded with VHS (58 s, 11 stories, sample repos only).
- **Branding:** `docs/banner.jpg` (README header) and `docs/logo.jpg` (avatar),
  generated with Nano Banana.
- **Still open for the tag:** fill the two sha256 in `packaging/aur/PKGBUILD`
  from `checksums.txt` after `v1.0.0`, then `makepkg --printsrcinfo > .SRCINFO`.

## F5 · Review fixes (2026-12-08)

Cross-review by Gemini 4 Neon xhigh (read-only) on `main`: 15 findings. Claude
Code checked each against the code and fixed the real, relevant ones with 5
subagents in separate worktrees (merged via `fix/review`):

- **Intro counts:** `Scan.Projects` is now every project found (clone groups),
  active or not; the intro no longer says "merged N clones" for inactive repos.
  The plain-text summary counts active projects (`len(r.Projects)`).
- **Terminal safety:** repo paths, emails, git stderr and the saved path go
  through `clean()` (TUI) / `safe()`, `safeErr()` (`cmd/gitstories/safe.go`).
  `--json` is machine output and is not filtered.
- **Delete-only year:** "N lines deleted, none added" instead of an invented ratio.
- **.mailmap 4-field entries** no longer hide your commits: `gitlog.Log` selects
  by raw or mapped email in one pass, then numstat for the chosen commits in a
  second (two git processes per repo). Commits authored directly as the mapped
  address count; other people mapped onto it do not. Same totals as before on
  the real ~/Projects (263 commits), ~10 % slower on a 120k-commit synthetic repo.
- **Omarchy theme:** inline `#` comments in colors.toml / alacritty.toml.
- **Small:** zero-line biggest commit, `1000k` -> `1M`, repos under `pkg/`.
- **First-run clarity:** no repos vs no commits messages with the next command,
  `No such folder`, `--help` examples and `--autoplay`, intro hint when only 1-2
  repos are found, README Quick start and "Not seeing your commits?".
- **Left for v1.1:** #6 several user.email with includeIf, #7 root-commit walk on
  huge repos, #9 years 1970/71, #10 partial-clone detection, #11 shallow memory,
  #14 Windows displayPath and `--` as flag value. GitHub data (opt-in) is noted
  in docs/SCOPE.md.

## F6: visual overhaul (branch `visual`, 2026-12-09)

Triggered by beta feedback ("flat", "ugly", legend contradiction). Built by
subagents in separate worktrees, merged into `visual`; not on `main` yet.

- **Wave 0 (`internal/fx`):** global clock, Motion (Full/Reduced/Off), adaptive
  tick, particle and transition engine, colour profile. Gating: at least 80x24,
  256 colours, known background colour.
- **Wave 1:** scene framework (`Scene` per story, palette derived from the
  theme), shape primitives, linked transitions (iris, stripes, blinds, morph,
  dissolve), the spotlight rule (a scrim behind text, WCAG >= 4.5:1 measured
  by tests, no flashing above 3 Hz) and the Streak ("fire") and Rhythm
  ("sky of the day") scenes. Written up in `docs/ART-DIRECTION.md`.
- **Wave 2:** the other nine scenes in four parallel worktrees: Intro, Commits,
  Summary; Persona (six worlds) and Words; Languages and Projects; Lines and
  Vs-last-year. Each owns its story file and registers its transition links
  from its own `init()`.
- **Built-in themes:** a dark and a light preset (Catppuccin Mocha and Latte,
  MIT) with a full palette, used when there is no Omarchy theme, so scenes run
  on Windows, macOS and plain Linux. `--theme auto|ansi|dark|light` and
  `GITSTORIES_THEME`. The presets paint every cell, so the look does not depend
  on the terminal's own colours. `NO_COLOR` and `--no-motion` keep the old ANSI
  look byte for byte.
- **Tests:** contrast, flash-rate and fit tests over every scene, size, clock
  and theme. They ran for ~12 min sequentially under `-race`; now parallel
  (~6.5 min on 12 cores) with explicit CI timeouts (25 min race, 15 min other).
- **Open:** frames in the middle of a transition cost ~7 ms at 200x60 (target
  4 ms), under way. Nobody has judged the look on macOS; Windows testers have
  not yet seen the new build (beta.3 is packaged, not sent).
