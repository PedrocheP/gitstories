#!/usr/bin/env bash
# Generate a deterministic set of sample git repositories for demos and VHS recordings.
# Never uses real repositories or personal emails.
#
# Usage:
#   ./scripts/demo-repos.sh [target_dir] [year]
#
# Prints the generated directory path on stdout.

set -euo pipefail

YEAR="${2:-2026}"
PREV_YEAR=$((YEAR - 1))

if [ -n "${1:-}" ]; then
    TARGET="$1"
    if [ -e "$TARGET" ] && [ ! -f "$TARGET/.gitstories-demo" ]; then
        echo "error: $TARGET already exists and was not created by demo-repos.sh" >&2
        exit 1
    fi
    rm -rf "$TARGET"
    mkdir -p "$TARGET"
else
    TARGET="$(mktemp -d "${TMPDIR:-/tmp}/gitstories-demo.XXXXXX")"
fi

touch "$TARGET/.gitstories-demo"

# Isolate git from user/system config so hashes and behavior are 100% deterministic.
export GIT_CONFIG_GLOBAL=/dev/null
export GIT_CONFIG_SYSTEM=/dev/null
export GIT_CONFIG_NOSYSTEM=1
export LC_ALL=C

AUTHOR_NAME="Alex Rivera"
AUTHOR_EMAIL="alex@demo.local"
TZ_OFFSET="+0100"

init_repo() {
    local dir="$TARGET/$1"
    mkdir -p "$dir"
    git -C "$dir" init -q -b main
    git -C "$dir" config user.name "$AUTHOR_NAME"
    git -C "$dir" config user.email "$AUTHOR_EMAIL"
}

# make_commit <repo> <YYYY-MM-DD> <HH:MM:SS> <file> <add_lines> <del_lines> <subject>
make_commit() {
    local repo="$1"
    local date="$2"
    local tod="$3"
    local file="$4"
    local add="$5"
    local del="$6"
    local subject="$7"
    local dir="$TARGET/$repo"
    local path="$dir/$file"
    local ts="${date}T${tod}${TZ_OFFSET}"

    mkdir -p "$(dirname "$path")"
    touch "$path"

    if [ "$del" -gt 0 ] && [ -s "$path" ]; then
        local total
        total="$(wc -l < "$path")"
        local keep=$((total - del))
        if [ "$keep" -lt 0 ]; then
            keep=0
        fi
        head -n "$keep" "$path" > "$path.tmp"
        mv "$path.tmp" "$path"
    fi

    if [ "$add" -gt 0 ]; then
        local i
        for ((i = 1; i <= add; i++)); do
            printf '// %s %s %s line %d\n' "$repo" "$date" "$tod" "$i" >> "$path"
        done
    fi

    git -C "$dir" add "$file"
    GIT_AUTHOR_NAME="$AUTHOR_NAME" \
    GIT_AUTHOR_EMAIL="$AUTHOR_EMAIL" \
    GIT_COMMITTER_NAME="$AUTHOR_NAME" \
    GIT_COMMITTER_EMAIL="$AUTHOR_EMAIL" \
    GIT_AUTHOR_DATE="$ts" \
    GIT_COMMITTER_DATE="$ts" \
    git -C "$dir" commit -q --allow-empty -m "$subject"
}

# 4 distinct projects (+ 1 local clone created at the end = 5 repos scanned).
init_repo "beacon"
init_repo "pulse-ui"
init_repo "drift"
init_repo "dotfiles"

# --- Previous year commits (enables the "vs last year" story) ---
PREV_SPECS=(
    "beacon|01-08|22:15:00|cmd/beacon/main.go|48|0|feat: bootstrap beacon cli parser"
    "beacon|01-19|23:05:00|internal/cache/store.go|62|0|feat: add local cache store"
    "pulse-ui|01-25|11:30:00|src/layout/grid.ts|54|0|feat: initial dashboard layout grid"
    "drift|02-04|21:40:00|drift/metrics.py|44|0|feat: compute rolling metrics"
    "beacon|02-14|23:20:00|internal/cache/store.go|18|8|fix: prevent stale cache reads"
    "dotfiles|02-22|16:10:00|bin/sync.sh|35|0|feat: add shell sync helper"
    "pulse-ui|03-03|22:45:00|src/theme/tokens.css|40|0|feat: define dark theme tokens"
    "beacon|03-15|14:20:00|internal/parser/log.go|75|0|feat: stream log parser"
    "drift|03-27|23:10:00|drift/report.py|50|12|refactor: simplify metrics report"
    "pulse-ui|04-06|10:15:00|src/render/chart.ts|68|0|feat: render activity sparkline"
    "beacon|04-18|22:50:00|internal/parser/log.go|24|14|fix: handle empty parser lines"
    "dotfiles|04-26|18:00:00|zsh/config.sh|28|6|chore: clean up shell config"
    "beacon|05-09|23:30:00|internal/sync/worker.go|64|0|feat: parallel repo sync worker"
    "pulse-ui|05-20|15:40:00|src/layout/panel.ts|45|10|refactor: tighten panel layout"
    "drift|06-02|22:05:00|drift/metrics.py|36|15|fix: align weekly metrics bucket"
    "beacon|06-14|00:25:00|internal/cache/index.go|52|0|feat: add cache index lookup"
    "pulse-ui|06-28|17:20:00|src/theme/tokens.css|22|10|fix: contrast on muted theme"
    "beacon|07-11|23:15:00|internal/parser/log.go|30|18|refactor: speed up log parser"
    "drift|07-23|19:10:00|drift/export.py|48|0|feat: export metrics summary"
    "dotfiles|08-05|21:55:00|bin/sync.sh|20|8|fix: guard missing sync target"
    "pulse-ui|08-17|11:05:00|src/render/chart.ts|42|16|feat: render hover tooltips"
    "beacon|08-29|22:40:00|internal/sync/worker.go|34|12|fix: cancel sync on interrupt"
    "drift|09-10|14:50:00|drift/metrics.py|38|10|test: cover metrics edge cases"
    "beacon|09-21|23:45:00|internal/cache/store.go|46|20|refactor: compact cache store"
    "pulse-ui|10-04|16:30:00|src/layout/grid.ts|30|14|fix: responsive layout overflow"
    "beacon|10-16|22:20:00|cmd/beacon/main.go|26|8|docs: document cli config flags"
    "dotfiles|10-28|19:35:00|zsh/config.sh|24|10|feat: add tmux theme config"
    "drift|11-08|23:00:00|drift/report.py|42|12|feat: compare yearly metrics"
    "pulse-ui|11-19|13:15:00|src/render/chart.ts|36|18|refactor: decouple chart render"
    "beacon|11-30|22:35:00|internal/parser/log.go|44|14|test: add parser fuzz corpus"
    "beacon|12-11|23:50:00|internal/sync/worker.go|38|10|fix: flush sync queue on exit"
    "pulse-ui|12-22|15:10:00|src/theme/tokens.css|20|8|chore: polish release theme"
)

for spec in "${PREV_SPECS[@]}"; do
    IFS='|' read -r repo md tod file add del msg <<< "$spec"
    make_commit "$repo" "${PREV_YEAR}-${md}" "$tod" "$file" "$add" "$del" "$msg"
done

# --- Current year commits (spread across all 12 months, hours, weekends, and a 15-day streak) ---
CURR_SPECS=(
    # January
    "beacon|01-04|22:15:00|cmd/beacon/main.go|55|10|feat: add yearly summary command"
    "beacon|01-04|23:40:00|internal/cache/store.go|32|12|fix: warm cache on cold start"
    "pulse-ui|01-10|11:20:00|src/layout/grid.ts|64|14|feat: add story card layout"
    "drift|01-15|22:50:00|drift/metrics.py|48|10|feat: track hourly commit metrics"
    "beacon|01-18|16:05:00|internal/parser/log.go|40|18|refactor: simplify parser state"
    "dotfiles|01-24|10:45:00|bin/sync.sh|30|8|feat: add backup sync profile"
    "pulse-ui|01-29|23:10:00|src/render/chart.ts|52|15|feat: animate heatmap render"

    # February
    "beacon|02-02|22:30:00|internal/sync/worker.go|68|16|feat: deduplicate clone sync"
    "pulse-ui|02-07|14:15:00|src/theme/tokens.css|38|12|feat: add omarchy theme palette"
    "drift|02-11|00:15:00|drift/report.py|44|14|fix: handle empty metrics range"
    "beacon|02-14|19:20:00|internal/cache/index.go|50|20|refactor: speed up cache lookup"
    "beacon|02-19|23:25:00|internal/parser/log.go|36|10|test: verify parser time zones"
    "dotfiles|02-22|15:30:00|zsh/config.sh|26|10|chore: tidy shell config exports"
    "pulse-ui|02-27|22:05:00|src/layout/panel.ts|46|14|fix: center narrow panel layout"

    # March
    "beacon|03-03|22:45:00|cmd/beacon/main.go|42|12|feat: support multiple email flags"
    "drift|03-07|17:40:00|drift/metrics.py|56|18|feat: compute streak metrics"
    "pulse-ui|03-11|23:30:00|src/render/chart.ts|60|22|refactor: batch canvas render"
    "beacon|03-14|11:50:00|internal/sync/worker.go|34|14|fix: skip unreadable sync dirs"
    "beacon|03-18|00:40:00|internal/cache/store.go|48|16|feat: compress cache snapshot"
    "dotfiles|03-22|13:10:00|bin/sync.sh|24|8|fix: quote paths in sync script"
    "pulse-ui|03-26|21:15:00|src/theme/tokens.css|30|10|docs: document theme variables"
    "drift|03-30|23:05:00|drift/export.py|52|14|feat: export json metrics schema"

    # April
    "beacon|04-04|15:20:00|internal/parser/log.go|72|24|feat: parse numstat line counts"
    "beacon|04-04|22:55:00|internal/parser/log.go|28|10|fix: ignore binary diff lines"
    "pulse-ui|04-09|22:20:00|src/layout/grid.ts|54|18|feat: add responsive grid layout"
    "drift|04-14|09:30:00|drift/metrics.py|36|12|fix: round percentage metrics"
    "beacon|04-18|18:45:00|internal/cache/index.go|44|16|test: cover cache eviction rules"
    "dotfiles|04-23|23:15:00|zsh/config.sh|22|6|feat: add terminal theme switch"
    "pulse-ui|04-28|22:40:00|src/render/chart.ts|48|20|fix: clip wide render labels"

    # May
    "beacon|05-02|11:10:00|internal/sync/worker.go|58|20|feat: detect shared root clones"
    "beacon|05-06|23:20:00|cmd/beacon/main.go|34|12|refactor: clean up cli config"
    "drift|05-10|16:35:00|drift/report.py|62|16|feat: add persona score metrics"
    "pulse-ui|05-15|22:10:00|src/layout/panel.ts|44|14|feat: animate progress layout"
    "beacon|05-20|01:05:00|internal/parser/log.go|50|22|fix: strip control chars in parser"
    "dotfiles|05-24|14:25:00|bin/sync.sh|28|12|refactor: streamline sync flags"
    "pulse-ui|05-29|23:35:00|src/render/chart.ts|40|14|test: snapshot chart render"

    # June
    "beacon|06-03|22:15:00|internal/cache/store.go|66|24|feat: add parallel cache loader"
    "drift|06-07|10:20:00|drift/metrics.py|42|14|feat: filter lockfile metrics"
    "pulse-ui|06-12|23:00:00|src/theme/tokens.css|36|12|feat: tune dark theme contrast"
    "beacon|06-16|19:50:00|internal/sync/worker.go|48|18|fix: resolve worktree sync root"
    "beacon|06-21|15:45:00|internal/parser/log.go|38|14|docs: explain parser pipeline"
    "drift|06-25|22:30:00|drift/export.py|46|16|refactor: unify export schema"
    "pulse-ui|06-29|23:50:00|src/layout/grid.ts|52|20|fix: stabilize grid layout height"

    # July
    "beacon|07-04|12:30:00|cmd/beacon/main.go|44|14|feat: add autoplay demo flag"
    "pulse-ui|07-08|22:45:00|src/render/chart.ts|58|18|feat: render weekday hour grid"
    "drift|07-13|08:40:00|drift/report.py|34|10|fix: sort tied language metrics"
    "beacon|07-18|17:15:00|internal/cache/index.go|46|18|refactor: reduce cache allocations"
    "dotfiles|07-22|23:10:00|zsh/config.sh|26|10|chore: update prompt config"
    "beacon|07-26|22:25:00|internal/sync/worker.go|54|16|test: test shallow clone sync"
    "pulse-ui|07-30|00:20:00|src/theme/tokens.css|28|10|fix: fallback ansi theme colors"

    # August
    "beacon|08-03|22:50:00|internal/parser/log.go|60|22|feat: honor mailmap in parser"
    "drift|08-08|14:05:00|drift/metrics.py|48|16|feat: classify commit word kinds"
    "pulse-ui|08-12|23:15:00|src/layout/panel.ts|42|14|refactor: simplify panel layout"
    "beacon|08-16|16:50:00|internal/cache/store.go|36|14|fix: handle corrupt cache file"
    "dotfiles|08-21|21:30:00|bin/sync.sh|32|10|feat: verify sync checksums"
    "pulse-ui|08-25|22:40:00|src/render/chart.ts|50|16|feat: render smooth bar growth"
    "drift|08-30|11:35:00|drift/export.py|38|12|test: validate export json output"

    # September
    "beacon|09-04|23:05:00|internal/sync/worker.go|56|18|feat: deduplicate rebased sync"
    "pulse-ui|09-08|18:20:00|src/layout/grid.ts|44|14|fix: align legend range layout"
    "beacon|09-12|13:40:00|cmd/beacon/main.go|40|12|feat: add svg card subcommand"
    "drift|09-17|22:30:00|drift/report.py|52|16|feat: add busiest day metrics"
    "beacon|09-21|00:35:00|internal/parser/log.go|34|14|fix: ignore stash refs in parser"
    "dotfiles|09-26|15:15:00|zsh/config.sh|24|8|docs: document shell config tips"
    "pulse-ui|09-30|22:55:00|src/render/chart.ts|46|18|refactor: share heat render scale"

    # October — 15-day consecutive streak (Oct 5 .. Oct 19) + busiest day (Oct 12) + biggest commit
    "beacon|10-05|22:10:00|internal/cache/store.go|48|14|feat: add incremental cache sync"
    "pulse-ui|10-06|23:05:00|src/layout/grid.ts|42|12|feat: add summary card layout"
    "drift|10-07|21:45:00|drift/metrics.py|38|10|fix: trim stop words in metrics"
    "beacon|10-08|22:40:00|internal/parser/log.go|44|16|refactor: unify parser tokenizer"
    "dotfiles|10-09|19:20:00|bin/sync.sh|26|8|chore: refine sync defaults"
    "pulse-ui|10-10|14:30:00|src/theme/tokens.css|34|10|feat: support light theme card"
    "beacon|10-11|17:10:00|internal/sync/worker.go|40|12|test: cover fork clone sync"
    # Oct 12: Busiest day (6 commits) including the biggest commit
    "beacon|10-12|09:15:00|internal/render/svg.go|210|12|feat: build self-contained svg card renderer"
    "beacon|10-12|11:40:00|internal/render/svg.go|42|10|feat: add dark mode css to card render"
    "beacon|10-12|15:05:00|internal/render/svg.go|28|14|fix: hide repo names by default"
    "pulse-ui|10-12|18:30:00|src/render/chart.ts|36|12|feat: match card calendar render"
    "drift|10-12|22:20:00|drift/report.py|30|8|test: verify card metrics parity"
    "beacon|10-12|23:50:00|cmd/beacon/main.go|24|6|docs: add card usage examples"
    "pulse-ui|10-13|22:35:00|src/layout/panel.ts|38|12|fix: preserve footer layout spacing"
    "drift|10-14|23:15:00|drift/metrics.py|44|14|feat: compute delete ratio metrics"
    "beacon|10-15|00:10:00|internal/cache/index.go|36|12|fix: guard empty cache index"
    "dotfiles|10-16|20:40:00|zsh/config.sh|22|6|wip: draft new theme aliases"
    "pulse-ui|10-17|15:50:00|src/render/chart.ts|46|16|feat: render top words bar chart"
    "beacon|10-18|11:25:00|internal/sync/worker.go|32|10|fix: deterministic project sort"
    "beacon|10-19|22:50:00|cmd/beacon/main.go|40|14|feat: wire save card shortcut"
    "drift|10-25|16:20:00|drift/export.py|36|12|refactor: simplify export config"
    "pulse-ui|10-30|23:25:00|src/layout/grid.ts|30|10|test: verify all layout sizes"

    # November
    "beacon|11-03|22:20:00|internal/parser/log.go|46|16|fix: handle quoted parser paths"
    "pulse-ui|11-07|13:50:00|src/theme/tokens.css|32|12|refactor: deduplicate theme rules"
    "drift|11-12|23:40:00|drift/metrics.py|40|14|feat: add commit kind breakdown"
    "beacon|11-16|18:10:00|internal/render/svg.go|38|14|fix: escape xml in card render"
    "dotfiles|11-21|10:30:00|bin/sync.sh|24|8|chore: add shellcheck config"
    "pulse-ui|11-26|22:30:00|src/render/chart.ts|44|16|fix: stop ticker after render"
    "beacon|11-30|23:55:00|internal/cache/store.go|36|12|test: race-check cache store"

    # December
    "beacon|12-03|22:15:00|cmd/beacon/main.go|34|10|feat: print version from ldflags"
    "pulse-ui|12-05|15:40:00|src/layout/panel.ts|30|10|docs: finalize story layout notes"
    "drift|12-07|23:10:00|drift/report.py|28|8|chore: prepare v1 release metrics"
)

for spec in "${CURR_SPECS[@]}"; do
    IFS='|' read -r repo md tod file add del msg <<< "$spec"
    make_commit "$repo" "${YEAR}-${md}" "$tod" "$file" "$add" "$del" "$msg"
done

# Create a 5th repo that is a local clone of beacon, so gitstories shows clone merging.
git clone -q "$TARGET/beacon" "$TARGET/beacon-clone"
git -C "$TARGET/beacon-clone" config user.name "$AUTHOR_NAME"
git -C "$TARGET/beacon-clone" config user.email "$AUTHOR_EMAIL"

printf '%s\n' "$TARGET"
