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
	// PersonaTaglines is a short joke per persona; PersonaWhy is the sentence
	// with the metric that earned it, keyed by stats.Metric* (fmt verbs).
	PersonaTaglines map[string]string
	PersonaWhy      map[string]string
	MonthsShort     [12]string
	MonthsLong      [12]string
	WeekdaysShort   [7]string // Monday first
	Stories         Stories
	Card            Card
}

// Stories is the text of the full-screen stories (internal/tui).
type Stories struct {
	KeysHelp     string // footer on every story but the last
	KeysHelpLast string // footer on the last story
	AutoplayHelp string // footer with --autoplay
	TooSmall     string // %d×%d wanted, %d×%d now
	Thousands    string // thousands separator in big numbers

	Intro   IntroStory
	Commits CommitsStory
}

// IntroStory is story 1.
type IntroStory struct {
	Title    string // year
	Subtitle string
	Scanned  string // repos found, projects after grouping clones
	Clones   string // shown only when clones were grouped: repos − projects
	Active   string // projects with your commits this year, of all projects
	Identity string // the emails that count as you
}

// CommitsStory is story 2.
type CommitsStory struct {
	Unit        string // after the big number, %d = year
	UnitOne     string
	ActiveDays  string // %s active days, %s percent, %d days in the year
	PerDay      string // average commits on an active day
	BusiestMon  string // %s month name, %s commits
	LegendNone  string
	LegendUnit  string // after the ranges, e.g. "commits a day"
	CalendarWhy string // one line that says how to read the calendar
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

  gitstories card [path] [flags]   save your year as an SVG card
                                   (gitstories card --help)
`,
	ErrNoGit:     "gitstories needs git: install it and make sure it is in your PATH.",
	ErrNoIdent:   "I don't know which commits are yours: run `git config --global user.email you@example.com` or pass --email.",
	ErrBadYear:   "--year must be a year like 2026.",
	Warning:      "warning: skipped %s",
	NoCommits:    "No commits by %s in %d under %s.",
	SummaryTitle: "Your %d in git",
	SummaryLines: []string{
		"  %d commits on %d days, across %d projects (%d repos scanned)",
		"  longest streak: %d days",
		"  +%d / -%d lines",
		"  persona: %s",
	},
	Personas:        personaNames,
	PersonaTaglines: personaTaglines,
	PersonaWhy:      personaWhy,
	MonthsShort:     monthsShort,
	MonthsLong: [12]string{"January", "February", "March", "April", "May", "June",
		"July", "August", "September", "October", "November", "December"},
	WeekdaysShort: weekdaysShort,
	Card:          CardEN,
	Stories: Stories{
		KeysHelp:     "← back   → / space next   q quit",
		KeysHelpLast: "← back   q quit",
		AutoplayHelp: "autoplay   q quit",
		TooSmall:     "Make the terminal at least %d×%d (now %d×%d).  q quits.",
		Thousands:    ",",
		Intro: IntroStory{
			Title:    "%d",
			Subtitle: "your year in git",
			Scanned:  "I found %s git repositories under %s",
			Clones:   "and merged %s clones and forks of the same code, so each project counts once.",
			Active:   "You committed to %s of %s projects this year.",
			Identity: "Commits by: %s",
		},
		Commits: CommitsStory{
			Unit:        "commits in %d",
			UnitOne:     "commit in %d",
			ActiveDays:  "on %s active days: %s%% of the %d days in the year",
			PerDay:      "%s commits on a typical active day (average)",
			BusiestMon:  "Busiest month: %s, with %s commits",
			LegendNone:  "none",
			LegendUnit:  "commits a day",
			CalendarWhy: "Each square is one day; darker means more commits that day.",
		},
	},
}

// Shared by the stories and the card, so both always say the same.
var (
	personaNames = map[string]string{
		"night_owl":       "Night Owl",
		"early_bird":      "Early Bird",
		"weekend_warrior": "Weekend Warrior",
		"streak_machine":  "Streak Machine",
		"code_surgeon":    "Code Surgeon",
		"steady_shipper":  "Steady Shipper",
	}
	personaTaglines = map[string]string{
		"night_owl":       "Shipping after midnight",
		"early_bird":      "First commit before breakfast",
		"weekend_warrior": "Building on Saturday and Sunday",
		"streak_machine":  "Showing up day after day",
		"code_surgeon":    "Deleting more than adding",
		"steady_shipper":  "Consistent progress all year",
	}
	personaWhy = map[string]string{
		"night_share":   "%d%% of commits between 22:00 and 05:00",
		"morning_share": "%d%% of commits between 05:00 and 09:00",
		"weekend_share": "%d%% of commits on weekends",
		"streak_days":   "%s consecutive days of commits",
		"delete_ratio":  "%d lines deleted per 100 added",
		"commits":       "%s commits shipped",
	}
	monthsShort   = [12]string{"Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"}
	weekdaysShort = [7]string{"Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"}
)
