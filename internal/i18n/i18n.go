// Package i18n holds every user-facing string. v1 ships English only; a
// translation is a copy of EN with the values changed.
package i18n

// Text is one language.
type Text struct {
	Usage        string
	ErrNoGit     string
	ErrNoIdent   string
	ErrBadYear   string
	Warning      string
	NoCommits    string
	SummaryTitle string
	SummaryLines []string // fmt verbs, filled in order by cmd/gitstories
	Personas     map[string]string
}

// EN is English.
var EN = Text{
	Usage: `gitstories — your year in git, as stories in your terminal.

Usage:
  gitstories [path] [flags]     scan every repo under path (default ".")

Flags:
  --year N        year to show (default: this year)
  --email ADDR    also count commits by ADDR (repeatable); user.email from
                  git config is always included, and .mailmap is honoured
  --json          print the raw stats as JSON instead of the stories
  --version       print the version
`,
	ErrNoGit:     "gitstories needs git: install it and make sure it is in your PATH.",
	ErrNoIdent:   "I don't know which commits are yours: run `git config --global user.email you@example.com` or pass --email.",
	ErrBadYear:   "--year must be a year like 2026.",
	Warning:      "warning: skipped %s",
	NoCommits:    "No commits by %s in %d under %s.",
	SummaryTitle: "Your %d in git (stories coming soon; try --json)",
	SummaryLines: []string{
		"  %d commits on %d days, across %d projects (%d repos scanned)",
		"  longest streak: %d days",
		"  +%d / -%d lines",
		"  persona: %s",
	},
	Personas: map[string]string{
		"night_owl":       "Night Owl",
		"early_bird":      "Early Bird",
		"weekend_warrior": "Weekend Warrior",
		"streak_machine":  "Streak Machine",
		"code_surgeon":    "Code Surgeon",
		"steady_shipper":  "Steady Shipper",
	},
}
