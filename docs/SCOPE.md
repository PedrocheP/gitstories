# v1.0 scope

## Why gitstories (checked 2026-12-01, see research/)
Nobody combines these; every local competitor has < 10 stars:
- **All repos under a folder**, commits deduplicated by hash (clones!), several emails merged.
- **Animated full-screen stories** in the terminal (Bubble Tea), progress bar on top.
- **One Go binary**, 100 % offline, fast (parallel scan).
- **Shareable without leaking work:** repo names hidden on the card by default.
- Colours from the Omarchy theme when present.

## Stories (in this order)
1. Intro — year, number of repos/projects scanned.
2. Total commits + active days + calendar heatmap that fills in.
3. Longest streak.
4. Rhythm: peak hour and weekday (hour × day heatmap).
5. **Persona** (Night Owl, Early Bird, Weekend Warrior, Streak Machine, Code Surgeon…) — the centrepiece.
6. Languages (% bars, by extension of changed files).
7. Top projects (clones grouped into one project).
8. Busiest day + lines added/deleted (surgeon ratio).
9. Commit words: top word, fix/feat/wip split.
10. vs last year (+/- %).
11. Summary + "press S to save your card".

## Flags
`gitstories [path]` (default `.`), `--year`, `--email` (repeatable), `--json`,
`--autoplay` (fixed pacing, for VHS recordings), `card -o file.svg [--show-repos]`.

## Later (v1.1+)
Spanish UI, repo-hopper vs deep-diver score, holiday commits, PNG 1080×1350 social card.

### Idea for v1.1: optional GitHub data (decided 2026-12-08, not in v1.0)
v1.0 stays 100 % local: no network, no token, nothing to trust. That is the
main selling point ("100 % local" in the README and the launch posts).
GitHub could add what git alone cannot see: pull requests, issues, reviews,
repos never cloned on this machine, commits made in the web UI.
Rules if it is built:
- **Opt-in flag only** (e.g. `--github`). Without it the binary makes zero network calls.
- Read through the user's own `gh` CLI or a token they provide; never store it.
- Same privacy as the card today: nothing private is shown unless asked.
- The README must keep saying "100 % local by default", and mean it.
