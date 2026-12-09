# gitstories guide

The complete explanation of what `gitstories` reads, how it counts and what it prints. For a short overview, see the [README](../README.md).

## Contents

- [In one paragraph](#in-one-paragraph)
- [Concepts](#concepts)
- [How it works](#how-it-works)
- [Who counts as you](#who-counts-as-you)
- [Commands and flags](#commands-and-flags)
- [The 11 stories](#the-11-stories)
- [The SVG card](#the-svg-card)
- [The JSON report](#the-json-report)
- [Troubleshooting](#troubleshooting)
- [Known limits](#known-limits)
- [Privacy and offline](#privacy-and-offline)
- [Questions people ask](#questions-people-ask)

## In one paragraph

`gitstories` is a single command-line program, written in Go, that shows your year in git. You point it at a folder (for example `~/Projects`). It finds every git repository under that folder, reads them by running the `git` already installed on your computer, keeps only the commits whose author email is yours (from `user.email`, any `--email` you pass, and `.mailmap`), counts each commit once even when the same repository is cloned several times, and turns the year into numbers: commits, active days, streaks, hours, languages, projects and more. It shows them as up to 11 full-screen animated "stories" in the terminal, and can also save an SVG card for a GitHub profile README (`gitstories card`) or print everything as JSON (`--json`). It never connects to the network, never needs an account or a token, never changes your repositories, and writes a file only when you ask for a card. The card leaves out your emails, commit messages and, unless you pass `--show-repos`, your project names.

## Concepts

| Word | Meaning |
|---|---|
| **Repo** | One git repository on disk: a folder with a `.git` folder or `.git` file inside. Linked worktrees of one repository count as one repo. |
| **Clone** | Another copy of the same history somewhere else on disk: a second clone, a fork, or a copy rewritten by a rebase. |
| **Project** | A group of repos that hold the same code. Repos are put in one project when they share a root commit, share any commit, or have the same `origin` URL (`https` and `ssh` spellings of one URL are treated as equal). |
| **Active project** | A project with at least one of your commits in the chosen year. |
| **Active day** | A calendar day with at least one of your commits, by the commit's own local date. |
| **Persona** | A label for the habit that stands out most in your year. See below. |

**Project names.** A project is named after the most common repository name in its `origin` URLs (for `git@github.com:me/thing.git`, that is `thing`). Without a remote, the most common folder name is used. Ties go alphabetical. Two different projects with the same name become `name` and `name (2)`.

### How the persona is chosen

The rules are in `internal/stats/persona.go`.

1. With **fewer than 10 commits** in the year you are a **Steady Shipper**. With so few commits, every share is noise.
2. Otherwise each persona below is a candidate when its number reaches its threshold:

   | Persona | Number | Threshold |
   |---|---|---|
   | Night Owl | share of commits between 22:00 and 04:59 | 30 % |
   | Early Bird | share of commits between 05:00 and 08:59 | 25 % |
   | Weekend Warrior | share of commits on Saturday and Sunday | 40 % |
   | Streak Machine | longest streak, in days | 14 days |
   | Code Surgeon | lines deleted ÷ lines added | 0.80 (only when added + deleted is at least 1,000 lines) |

3. Each candidate gets a score: its number ÷ its threshold, capped at 4. The highest score wins. On a tie, the persona higher in the table wins.
4. If no persona reaches its threshold, you are a **Steady Shipper**.

All hours are the commit's own local time. The story and the card show the number that earned the persona, for example "53% of commits between 22:00 and 05:00".

## How it works

The pipeline is run by `internal/collect`. Each step is one line:

1. **scan** (`internal/scan`): walk the folder and list every directory that has a `.git` entry. Symlinks inside the folder are not followed.
2. **inspect** (`internal/gitlog`): ask git for each repo's shared git folder, whether it is shallow or partial, its `origin` URL and its `user.email`. Worktrees of one repo are read once.
3. **identity** (`internal/collect`): build the list of emails that count as you.
4. **log** (`internal/gitlog`): read your non-merge commits of the chosen year and the year before, from every ref, with line counts per file.
5. **dedup** (`internal/collect`): keep each commit once, by hash; also match rebased copies (same project, author email, author time and subject). The copy with known line counts wins.
6. **group** (`internal/collect`): join repos into projects and name them.
7. **stats** (`internal/stats`): compute the `stats.Report`.
8. **render**: the stories (`internal/tui`), the SVG card (`internal/card`) or JSON (`cmd/gitstories`). All three read only the `Report`.

Repos are inspected and read in parallel. If the folder you give has no repos below it but is inside a repo, that enclosing repo is scanned.

### Which commits count

- Commits whose **author** email is yours. The committer and `Co-authored-by:` lines do not matter.
- **Merge commits are left out.**
- **Every ref is read**: local branches, fetched remote branches, tags and the `HEAD` of every worktree. The stash, notes and `refs/original/` backups (left by `git filter-branch`) are not.
- A commit belongs to a year by its **author date on the author's own clock**. A commit made at 00:30 on 1 January in Madrid belongs to the new year, wherever you run `gitstories`.

### What is skipped while scanning

These folders are never entered: `node_modules`, `vendor`, `bower_components`, `venv`, `__pycache__`, `site-packages`, `target`, `dist`, `build`, `Pods`, `DerivedData`, every hidden folder (name starting with `.`) and the Go module cache (a `pkg` folder inside a folder named `go`, or one that holds `mod/cache`). A folder with one of those names that is itself a repo (for example `~/.dotfiles`) is still counted; only its insides are not walked. The scan does go inside repos to find nested ones. Unreadable folders are skipped silently.

## Who counts as you

Your identity is the union of:

- every `--email` you pass,
- `user.email` from your global git config,
- the `user.email` that git reports inside each repo found (so an address set only in one repo's local config counts as you everywhere).

Emails are compared **case-insensitively**. The intro story shows the list ("Commits by: …"), and `--json` prints it as `identity`.

### .mailmap

`gitstories` lets git apply the repo's `.mailmap`, so its rules work as they do in `git log`. Every form works, because git itself does the mapping (using the author name when the entry has one):

```text
New Name <old@home.com>
<new@corp.com> <old@home.com>
New Name <new@corp.com> <old@home.com>
New Name <new@corp.com> Old Name <old@home.com>
```

A commit is yours when:

1. its author email as written in the commit is one of yours, or
2. its email after `.mailmap` is one of yours, or
3. it was made directly as the canonical address that `.mailmap` maps one of your commits to. Example: you pass `--email me@home.com`, and `.mailmap` maps `me@home.com` to `me@work.com`. Commits made as `me@work.com` count too.

Someone else whose address `.mailmap` maps onto that same canonical address does **not** count, unless you list their address or the canonical address itself.

## Commands and flags

```text
gitstories [path] [flags]          show the stories
gitstories card [path] [flags]     save the SVG card
```

- `path` defaults to `.` (the current folder only). Pass the folder where you keep your code.
- Flags can come before or after the path, with one or two dashes (`--year 2025`, `-year 2025`, `--year=2025`).
- Everything after `--` is read as a path.
- The first argument `card` is the subcommand. To scan a folder named `card`, write `./card`.
- `--help` (or `-h`) prints the usage of each command.
- Exit codes: `0` success (including "nothing found"), `1` error, `2` wrong usage.

### `gitstories`

| Flag | Default | Meaning |
|---|---|---|
| `--year N` | the current year | Year to show. Must be between 1970 and 9999. |
| `--email ADDR` | none | Also count commits by `ADDR`. Repeatable. Your `user.email` is always included. |
| `--json` | off | Print the full report as JSON instead of the stories. |
| `--autoplay` | off | Move to the next story every 5 seconds and quit after the last one. Hides your emails on the intro story. Made for screen recordings. |
| `--theme NAME` | `auto` | Colours of the stories: `auto`, `ansi`, `dark` or `light` (any case). Same as `GITSTORIES_THEME=NAME`; the flag wins over the variable. Any other value is an error (exit code `2`). See [Colours](#colours). |
| `--version` | | Print `gitstories <version>`. Builds from source without release flags print `gitstories dev`. |

What you get depends on where the output goes:

- `--json`: the JSON report, always.
- Output is a terminal and at least one commit matched: the stories.
- Output is not a terminal (piped or redirected), or no commit matched: a short plain-text summary, or the reason nothing matched. Example on the demo repos:

  ```text
  Your 2026 in git
    96 commits on 89 days, across 4 projects (5 repos scanned)
    longest streak: 15 days
    +4133 / -1289 lines
    persona: Night Owl
  ```

Examples:

```sh
gitstories ~/Projects
gitstories ~/Projects --year 2025
gitstories ~/Projects --email me@work.com --email old@example.com
gitstories ~/Projects --json > my-2026.json
gitstories ~/Projects --autoplay
```

### `gitstories card`

| Flag | Default | Meaning |
|---|---|---|
| `--year N` | the current year | Year to show. |
| `--email ADDR` | none | Also count commits by `ADDR`. Repeatable. |
| `-o FILE` | `gitstories-<year>.svg` in the current folder | Where to write the card. `-` writes the SVG to stdout. An existing file is overwritten. |
| `--show-repos` | off | Add your top 3 project names to the card. |
| `--input FILE` | | Render from a JSON report made by `gitstories --json` instead of scanning. `-` reads stdin. Cannot be combined with a path, `--year` or `--email`. |

Examples:

```sh
gitstories card ~/Projects -o card.svg
gitstories card ~/Projects --year 2025
gitstories card ~/Projects --show-repos
gitstories ~/Projects --json | gitstories card --input - -o card.svg
```

### Keys in the stories

| Key | Action |
|---|---|
| `→` `Space` `Enter` `l` `n` | next story |
| `←` `Backspace` `h` `p` | previous story |
| `s` | save the card (only on the last story) |
| `q` `Esc` `Ctrl-C` | quit |

The first and last stories do not wrap around. A progress bar at the top has one segment per story. The stories need a terminal of at least 60 columns × 20 rows.

### Colours

On [Omarchy](https://omarchy.org), the stories use the current theme's colours, read from `colors.toml` or `alacritty.toml` in `$XDG_STATE_HOME/omarchy/current/theme` (default `~/.local/state/omarchy/current/theme`) or `$XDG_CONFIG_HOME/omarchy/current/theme` (default `~/.config/omarchy/current/theme`). The card does not use the theme.

How the theme is chosen with `--theme auto` (the default):

1. An Omarchy theme, when one is found.
2. Otherwise a built-in theme, when the terminal shows 256 colours or more, `NO_COLOR` is not set and motion is on (no `--no-motion`, `GITSTORIES_NO_MOTION` or `NO_MOTION`). It is based on [Catppuccin](https://catppuccin.com): **dark** (Mocha) by default; at start gitstories asks the terminal for its background colour, and if it is light (relative luminance above 0.5) it uses **light** (Latte, with its text colours deepened) instead. The first frame waits up to 150 ms for that answer, so a light terminal never flashes the dark theme; a terminal that does not answer gets dark. A built-in theme paints every cell of the screen with its own background and text colour, so it looks the same whatever the terminal's own colours are, and every text colour, muted grey included, has a contrast of at least 4.5:1 against its background. It has a full palette, so every story shows its animated scene.
3. Otherwise the terminal's 16 ANSI colours (no scenes), exactly as before.

`--theme ansi` always uses the 16 ANSI colours; `--theme dark` and `--theme light` always use that built-in theme (even with `--no-motion`, without the scenes). `GITSTORIES_THEME` takes the same values; `--theme` wins over it.

## The 11 stories

A story is skipped when there is nothing to show, so you may see fewer than 11.

| # | Story | What the numbers mean | Shown when |
|---|---|---|---|
| 1 | **Intro** | The year; how many repos were found and how many clones were merged into projects; how many of all projects you committed to this year; the emails that count as you. With only 1 or 2 repos found, a hint suggests scanning a bigger folder. | always |
| 2 | **Commits** | Total commits; active days and their percentage of the days in the year; average commits on an active day; busiest month; a calendar, one square per day, fuller and greener for more commits. | always |
| 3 | **Longest streak** | The most days in a row with at least one commit, with first and last day, and its share of the year. A streak never crosses into another year. | streak ≥ 1 day |
| 4 | **Rhythm** | Peak hour and busiest weekday, and a grid of hour × weekday. | any commit |
| 5 | **Persona** | Your persona, the number that earned it, and how it was chosen. | always |
| 6 | **Languages** | Share of the lines you changed (added + deleted), by file extension. Top 6, the rest as "Other". | any line in a known language |
| 7 | **Top projects** | Your projects by number of commits (up to 5 on screen), each with its share and how many clones were merged into it. | any active project |
| 8 | **Busiest day and lines** | The day with the most commits; lines added and deleted; lines deleted per 100 added; the biggest commit (most lines changed), with project, date and size. | any data for these |
| 9 | **Commit words** | Your most used words in commit subjects, and how many commits are features, fixes, refactors, docs, tests, chores, wip or other. | any word or commit |
| 10 | **vs last year** | Change in commits compared with the year before, in percent, plus commits and active days of both years. | the year before had commits |
| 11 | **Summary** | The headline numbers on one screen, and "Press S to save your card". | always |

How some numbers are counted:

- **Lines, languages, biggest commit and files touched** leave out lock files (`package-lock.json`, `yarn.lock`, `pnpm-lock.yaml`, `bun.lock`, `bun.lockb`, `go.sum`, `Cargo.lock`, `poetry.lock`, `Pipfile.lock`, `composer.lock`, `Gemfile.lock`, `uv.lock`, `flake.lock`, `pubspec.lock`, `mix.lock`, `packages.lock.json`), anything under `node_modules/`, `vendor/`, `third_party/`, `dist/`, `build/`, `.next/`, `__pycache__/`, `.venv/`, `venv/`, `target/`, and files ending in `.min.js`, `.min.css`, `.map`, `.lock`, `.pb.go`, `_generated.go`, `.csv`, `.tsv`, `.geojson`, `.ipynb`, `.svg`, `.parquet`, `.log`. The commit itself still counts.
- **Languages** come from the file extension (and a few file names such as `Dockerfile`, `Makefile`, `CMakeLists.txt`, `justfile`, `PKGBUILD`). Files with an unknown extension count for lines but not for languages.
- **Commit kinds** come from a conventional-commit prefix (`feat:`, `fix(ui):`, `refactor!:`…). Without one, the first word is used (`Add`, `Fix`, `Update`, `Bump`, `WIP`… and some Spanish words). Anything else is "other".
- **Words** are taken from commit subjects: lowercased, at least 3 letters, each counted once per subject. English and Spanish filler words, commit-kind words, numbers and hash-like strings are left out. A known prefix such as `feat(ui):` is dropped; an unknown one such as `parser:` is kept as a word.
- **Ties**: the busiest day and the longest streak are the earliest ones; the peak hour and weekday are the earliest in the day and week (Monday first).

## The SVG card

`gitstories card` (or `s` on the last story) writes one SVG file, 840 × 440 px (840 × 516 with `--show-repos`). It has light and dark colours, chosen by the viewer's `prefers-color-scheme` setting. The accent colour depends on your persona.

The card shows: the year; how many projects and repos were scanned; your persona with its reason; commits with the change vs last year; active days with their percentage of the year; the longest streak with its dates; lines added and deleted with files touched; the calendar; languages; commits by month; the busiest day. With `--show-repos`, your top 3 projects (names cut to 16 characters).

**Privacy guarantees:**

| Never on the card | |
|---|---|
| Your emails | never |
| Commit messages, top words, the biggest commit, commit hashes | never |
| Project and repo names | only with `--show-repos` |
| JavaScript, web fonts, links, remote images | never; the file is self-contained |

The `s` key in the stories always saves the card without project names, to `gitstories-<year>.svg` in the current folder.

To use it on your GitHub profile, commit the file to your profile repo and add it to its README:

```markdown
![My 2026 in git](gitstories-2026.svg)
```

## The JSON report

`gitstories [path] --json` prints a `stats.Report` (`internal/stats/report.go`). This is the contract between the engine and every renderer; `gitstories card --input` reads it back. Every date is `YYYY-MM-DD`; every hour, weekday and date uses the commit's own time zone. Shares (`*_share`) are fractions from 0 to 1 with three decimals; percentages (`percent`, `commits_change_pct`) are 0–100 with one decimal.

The JSON contains your emails, project names, your top words and the subject and hash of your biggest commit. Treat it as private.

| Field | Type | Meaning |
|---|---|---|
| `schema_version` | int | Version of this layout. Currently `1`. `card --input` refuses any other. |
| `year` | int | The year reported. |
| `identity` | string[] | The emails that count as you: lowercased, sorted, unique. |
| `scan.repos` | int | Repositories found. Worktrees of one repo count once. |
| `scan.repos_with_commits` | int | Of those, how many have your commits this year. |
| `scan.projects` | int | Every project found, active this year or not. Repos without your commits are grouped by `origin` URL only, so this can be slightly high, never low. |
| `totals.commits` | int | Your commits in the year, each counted once. |
| `totals.active_days` | int | Days with at least one commit. |
| `totals.lines_added` | int | Lines added, without lock, vendored, generated and data files. |
| `totals.lines_deleted` | int | Lines deleted, same exclusions. |
| `totals.files_touched` | int | Distinct (project, file path) pairs changed, same exclusions. |
| `calendar` | int[] | Commits per day: one entry per day of the year (365 or 366), index 0 = 1 January. |
| `months` | int[12] | Commits per month, index 0 = January. |
| `longest_streak.days` | int | Most consecutive active days inside the year. |
| `longest_streak.start` | string | First day of that streak. Left out when `days` is 0. |
| `longest_streak.end` | string | Last day of that streak. Left out when `days` is 0. |
| `rhythm.grid` | int[7][24] | Commits per weekday and hour. Weekday 0 = Monday … 6 = Sunday; hour 0–23. |
| `rhythm.peak_hour` | int | Hour (0–23) with the most commits. |
| `rhythm.peak_weekday` | int | Weekday with the most commits, 0 = Monday. |
| `rhythm.night_share` | float | Share of commits from 22:00 to 04:59. |
| `rhythm.morning_share` | float | Share of commits from 05:00 to 08:59. |
| `rhythm.weekend_share` | float | Share of commits on Saturday and Sunday. |
| `persona.id` | string | `night_owl`, `early_bird`, `weekend_warrior`, `streak_machine`, `code_surgeon` or `steady_shipper`. |
| `persona.metric` | string | What earned it: `night_share`, `morning_share`, `weekend_share`, `streak_days`, `delete_ratio`, or `commits` for Steady Shipper. |
| `persona.value` | float | The metric's value: a share (0–1), a number of days, lines deleted ÷ lines added (divided by 1 when nothing was added), or a number of commits. |
| `languages[]` | array | Biggest first. At most 6, plus `Other` for the rest. |
| `languages[].name` | string | Language name, for example `Go`. |
| `languages[].lines` | int | Lines added + deleted in that language. |
| `languages[].percent` | float | Share of all language lines, 0–100. |
| `projects[]` | array | Projects with your commits this year, most commits first. |
| `projects[].name` | string | Project name (see [Concepts](#concepts)). |
| `projects[].commits` | int | Your commits in it this year. |
| `projects[].percent` | float | Its share of the year's commits, 0–100. |
| `projects[].lines_added` | int | Lines added in it, same exclusions as the totals. |
| `projects[].lines_deleted` | int | Lines deleted in it. |
| `projects[].clones` | int | Repositories on disk that belong to it. |
| `busiest_day.date` | string | The day with the most commits. Left out when there are none. |
| `busiest_day.commits` | int | Commits that day. |
| `biggest_commit` | object or null | The commit with the most lines changed. `null` when no commit has known line counts. |
| `biggest_commit.hash` | string | Full commit hash. |
| `biggest_commit.project` | string | Its project. |
| `biggest_commit.subject` | string | Its subject line. |
| `biggest_commit.date` | string | Its date. |
| `biggest_commit.added` | int | Lines added. |
| `biggest_commit.deleted` | int | Lines deleted. |
| `biggest_commit.files` | int | Files changed, without the excluded ones. |
| `words.top[]` | array | Up to 10 most used words, most used first; ties alphabetical. |
| `words.top[].word` | string | The word, lowercased. |
| `words.top[].count` | int | How many commit subjects use it. |
| `words.kinds` | object | Commits per kind; always has the keys `feat`, `fix`, `refactor`, `docs`, `test`, `chore`, `wip`, `other`. |
| `previous_year.year` | int | The year before. |
| `previous_year.commits` | int | Your commits that year. |
| `previous_year.active_days` | int | Active days that year. |
| `previous_year.commits_change_pct` | float or null | Change in commits vs that year, in percent. `null` when that year had no commits. |

Example (shortened) from the demo repos made by `scripts/demo-repos.sh`:

```json
{
  "schema_version": 1,
  "year": 2026,
  "identity": ["alex@demo.local"],
  "scan": { "repos": 5, "repos_with_commits": 5, "projects": 4 },
  "totals": { "commits": 96, "active_days": 89, "lines_added": 4133, "lines_deleted": 1289, "files_touched": 15 },
  "longest_streak": { "days": 15, "start": "2026-10-05", "end": "2026-10-19" },
  "persona": { "id": "night_owl", "metric": "night_share", "value": 0.531 },
  "busiest_day": { "date": "2026-10-12", "commits": 6 },
  "previous_year": { "year": 2025, "commits": 32, "active_days": 32, "commits_change_pct": 200 }
}
```

## Troubleshooting

Every message `gitstories` can print, and what to do.

| Message | Meaning | What to do |
|---|---|---|
| `gitstories needs git: install it and make sure it is in your PATH.` | `git` was not found. | Install git. |
| ``I don't know which commits are yours: run `git config --global user.email you@example.com` or pass --email.`` | No email was found: none passed, none in your global config, none in any repo found. This also shows when the folder has no repos and you have no global `user.email`. | Set `user.email`, or pass `--email`. |
| `--year must be a year like 2026.` | `--year` is outside 1970–9999. | Use a four-digit year. |
| `No such folder: <path>` | The path does not exist. | Check the path. |
| `<path> is a file, not a folder` | The path is a file. | Pass its folder. |
| `No git repositories found under <folder>. Point gitstories at the folder where you keep your code, for example: gitstories ~/Projects` | No repo under that folder. If `~/Projects`, `~/code`, `~/dev`, `~/src` or `~/work` exist, they are listed as ready-to-run commands instead. | Run one of the suggested commands, or pass your code folder. |
| `Found <N> repositories under <folder>, but none have commits by <emails> in <year>.` (or `Found 1 repository under <folder>, but it has no commits by <emails> in <year>.`) followed by three tips | Repos were found, but no commit matched your emails in that year. | Check `git config user.email`; add other addresses with `--email you@other.com`; try `--year <year − 1>`. |
| `warning: skipped <path>: <git error>` | git could not read one repo (for example a broken `.git` file). The others are still counted. | Fix or ignore that repo. |
| `Only <N> repos found in <folder>. Have more? Run: gitstories ~/Projects` (on the intro story) | Only 1 or 2 repos were found. | If you have more code elsewhere, scan the parent folder. |
| `Make the terminal at least 60×20 (now <W>×<H>).  q quits.` | The terminal is too small for the stories. | Make the window bigger. |
| `Saved <file>` / `Could not save the card: <error>` (on the summary) | Result of pressing `s`. | On an error, check that the current folder is writable. |
| `wrote <file>` | `gitstories card` wrote the card. | |
| `gitstories: writing <file>: <error>` | The card could not be written. | Check the `-o` path. |
| `cannot pass a path together with --input` | `card --input` reads a report; it does not scan. | Drop the path or `--input`. |
| `--year and --email choose what to scan; with --input the year and the emails come from the JSON. Drop them or drop --input.` | Same reason. | Drop them or drop `--input`. |
| `gitstories: reading input: <error>` | The `--input` file could not be read. | Check the path. |
| `gitstories: parsing report JSON: <error>` | The `--input` file is not a valid report. | Make it with `gitstories --json`. |
| `gitstories: unsupported report schema_version <N> (expected 1)` | The report comes from an incompatible version. | Make it again with the same `gitstories`. |
| `flag provided but not defined: -<name>`, then the usage | Unknown flag. | See `gitstories --help` or `gitstories card --help`. |
| The usage text alone | More than one path was given. | Pass one folder. |

## Known limits

- **Commits only.** No pull requests, issues, reviews or comments. Only the commit author counts; `Co-authored-by:` lines are ignored.
- **Only what is on disk.** Repos you never cloned on this machine, and commits you never fetched, are not seen.
- **Shallow clones** (`git clone --depth …`): history before the cut is missing. The boundary commit's line counts are dropped, because git shows it as adding the whole tree; another clone's copy is used when there is one. Shallow clones are grouped into projects by `origin` URL, not by root commit.
- **Partial clones** (`--filter=blob:none` and similar): file contents are not on disk, so their line counts are skipped, never fetched. Commits still count.
- **Skipped folders**: see [What is skipped while scanning](#what-is-skipped-while-scanning). Repos inside them are not found. Symlinks inside the folder are not followed (the folder you pass may itself be a symlink).
- **Year boundaries** use each commit's own time zone, not your computer's. A commit made late on 31 December in one zone can be 1 January in yours; it counts for the year its author saw on the clock.
- **Odd dates**: git stops walking by committer date. A commit whose committer date is more than two days *older* than its author date (forged dates, a broken clock) can be missed.
- **Rebased copies** are matched only inside one project, by author email, author time and subject.
- **Words and commit kinds** know English and Spanish only. The interface is in English.

## Privacy and offline

- `gitstories` makes **no network calls**. It does not link Go's `net` package.
- The only external program it runs is the system **`git`**, with read commands only (`rev-parse`, `config --get…`, `log`, `rev-list`).
- The git commands that read your repos run with `GIT_NO_LAZY_FETCH=1` (a partial clone never fetches missing objects), `GIT_ALLOW_PROTOCOL=file` (only local transports), `GIT_TERMINAL_PROMPT=0` and `GIT_OPTIONAL_LOCKS=0` (no index refresh). See `command()` in `internal/gitlog/gitlog.go`.
- It **never changes your repos**. The only file it writes is the card, when you run `gitstories card` or press `s`.
- The intro story shows your emails on screen (`--autoplay` hides them). The JSON contains emails, project names and some commit subjects. The card contains neither emails nor commit text.

How to check it yourself, from a clone of the source:

```sh
go list -deps ./cmd/gitstories | grep -x net                       # prints nothing: no networking package
grep -rn 'exec.Command' --include='*.go' cmd internal | grep -v _test   # only "git" is ever run
grep -n 'GIT_NO_LAZY_FETCH' internal/gitlog/gitlog.go
```

On Linux you can also run it with no network at all, in an empty network namespace (needs unprivileged user namespaces, on by default in most distributions):

```sh
unshare -rn gitstories ~/Projects --json > /dev/null && echo "worked offline"
```

## Questions people ask

**What is gitstories?**
A terminal program that shows your year in git, from every repo under a folder, as animated stories, plus an SVG card. It is free (MIT licence) and runs fully offline.

**How do I see my 2025?**
`gitstories ~/Projects --year 2025`. For the card: `gitstories card ~/Projects --year 2025`.

**Why does it say I have no commits?**
It prints which of these it hit. "No git repositories found" means the folder is wrong: pass the folder where your code is (`gitstories ~/Projects`). "Found N repositories … but none have commits by …" means the email or the year is wrong: check `git config user.email`, add other addresses with `--email`, or try another `--year`. Running `gitstories` without a path scans only the current folder.

**I commit with several emails (work, personal, GitHub noreply). What do I do?**
Pass each one: `gitstories ~/Projects --email me@work.com --email 12345+me@users.noreply.github.com`. Or map them in your repos' `.mailmap`.

**Can I use it on Windows or macOS?**
Release builds are made for both (`amd64` and `arm64`), and `go install` builds there too. The test suite runs on Linux, macOS and Windows in CI on every push. The stories have been used by hand on Linux and Windows; nobody has used them by hand on macOS yet.

**How do I hide project names?**
They are hidden on the card by default. They appear only with `gitstories card --show-repos`. The stories in your terminal do show project names, and so does `--json`.

**Does it upload anything or need a GitHub token?**
No. It reads local repos with your own `git` and never connects to the network.

**Why is my number different from GitHub's contribution graph?**
GitHub counts pull requests, issues, reviews and repos you never cloned here, with its own rules for commits. `gitstories` counts your non-merge commits in the repos on your disk, on every local or fetched branch, each once.

**How do I put the card on my GitHub profile?**
Run `gitstories card ~/Projects`, commit `gitstories-<year>.svg` to your profile repo (the repo named after your username), and add `![My year in git](gitstories-2026.svg)` to its README.

**Can I script it?**
Yes: `gitstories ~/Projects --json` prints the whole report. The fields are described in [The JSON report](#the-json-report).
