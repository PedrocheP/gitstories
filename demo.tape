# VHS tape for recording the gitstories README demo GIF.
# Generates deterministic sample repos via scripts/demo-repos.sh (never real repos).
#
# Run from the repository root:
#   go build ./cmd/gitstories && vhs demo.tape

Output docs/demo.gif

Require git

Set Shell "bash"
Set FontSize 16
Set Padding 20
# ~100 columns x 32 rows at FontSize 16
Set Width 1000
Set Height 660
Set Framerate 30
Set TypingSpeed 40ms
Set Theme "Catppuccin Mocha"

Hide
Type 'export PATH="$PWD:$PATH"'
Enter
Type 'export GIT_CONFIG_GLOBAL=/dev/null'
Enter
# Same look on every machine: the built-in dark theme, truecolour (never the recorder's own Omarchy theme).
Type 'export GITSTORIES_THEME=dark COLORTERM=truecolor'
Enter
Type "./scripts/demo-repos.sh /tmp/gitstories-demo >/dev/null"
Enter
Sleep 3s
Type "clear"
Enter
Show

Type "gitstories /tmp/gitstories-demo --year 2026 --autoplay"
Enter
Sleep 57s

Hide
Type "rm -rf /tmp/gitstories-demo"
Enter
Show
