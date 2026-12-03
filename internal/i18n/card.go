package i18n

// Card holds every user-facing string for the SVG card and the `card` subcommand.
type Card struct {
	// CLI strings.
	Usage            string
	WroteCard        string
	ErrBadSchema     string
	ErrReadInput     string
	ErrParseInput    string
	ErrWriteFile     string
	ErrInputWithPath string
	ErrInputWithScan string // --year/--email with --input

	// Card header & summary.
	Title       string
	ScanSummary string
	ProjectOne  string
	ProjectMany string
	RepoOne     string
	RepoMany    string
	NoRepos     string

	// Headline KPIs.
	CommitsLabel     string
	ActiveDaysLabel  string
	StreakLabel      string
	LinesLabel       string
	VsPrev           string
	FirstYear        string
	PctOfYear        string
	StreakDayOne     string
	StreakDays       string
	Dash             string
	FilesTouchedOne  string
	FilesTouchedMany string

	// Section headers & empty states.
	ActivityLabel    string
	CalendarUnit     string // after the legend's ranges
	LanguagesLabel   string
	NoLanguages      string
	ByMonthLabel     string
	PeakMonth        string
	TopProjectsLabel string
	NoProjects       string
	BusiestDay       string
	CommitOne        string
	CommitMany       string
	FooterBrand      string

	// Calendar labels.
	MonthInitials [12]string
	MonthShort    [12]string
	WeekdayShort  [7]string

	// Personas.
	PersonaNames         map[string]string
	PersonaTaglines      map[string]string
	PersonaWhy           map[string]string
	PersonaWhyStreakOne  string
	PersonaWhyCommitOne  string
	PersonaWhyCommitZero string
}

// CardEN is the English strings for the SVG card and `card` subcommand.
var CardEN = Card{
	Usage: `gitstories card — render your year in git as an SVG card.

Usage:
  gitstories card [path] [flags]   scan repos under path (default ".")

Flags:
  --year N        year to show (default: this year)
  --email ADDR    also count commits by ADDR (repeatable)
  -o FILE         output SVG file (default: gitstories-<year>.svg; "-" for stdout)
  --show-repos    include top 3 project names on the card
  --input FILE    read a Report JSON (from gitstories --json) instead of scanning ("-" for stdin)
`,
	WroteCard:        "wrote %s",
	ErrBadSchema:     "unsupported report schema_version %d (expected %d)",
	ErrReadInput:     "reading input: %v",
	ErrParseInput:    "parsing report JSON: %v",
	ErrWriteFile:     "writing %s: %v",
	ErrInputWithPath: "cannot pass a path together with --input",
	ErrInputWithScan: "--year and --email choose what to scan; with --input the year and the emails come from the JSON. Drop them or drop --input.",

	Title:       "%d in git",
	ScanSummary: "%s · %s",
	ProjectOne:  "1 project",
	ProjectMany: "%s projects",
	RepoOne:     "1 repo",
	RepoMany:    "%s repos",
	NoRepos:     "0 repos scanned",

	CommitsLabel:     "COMMITS",
	ActiveDaysLabel:  "ACTIVE DAYS",
	StreakLabel:      "LONGEST STREAK",
	LinesLabel:       "LINES CHANGED",
	VsPrev:           "%s vs %d",
	FirstYear:        "first year",
	PctOfYear:        "%d%% of %d",
	StreakDayOne:     "1 day",
	StreakDays:       "%s days",
	Dash:             "—",
	FilesTouchedOne:  "1 file touched",
	FilesTouchedMany: "%s files touched",

	ActivityLabel:    "ACTIVITY",
	CalendarUnit:     "commits a day",
	LanguagesLabel:   "LANGUAGES",
	NoLanguages:      "No language data",
	ByMonthLabel:     "BY MONTH",
	PeakMonth:        "%s · %s",
	TopProjectsLabel: "TOP PROJECTS",
	NoProjects:       "No project activity",
	BusiestDay:       "Busiest day: %s (%s)",
	CommitOne:        "1 commit",
	CommitMany:       "%s commits",
	FooterBrand:      "gitstories",

	MonthInitials: [12]string{"J", "F", "M", "A", "M", "J", "J", "A", "S", "O", "N", "D"},
	MonthShort:    [12]string{"Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"},
	WeekdayShort:  [7]string{"Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"},

	PersonaNames: map[string]string{
		"night_owl":       "Night Owl",
		"early_bird":      "Early Bird",
		"weekend_warrior": "Weekend Warrior",
		"streak_machine":  "Streak Machine",
		"code_surgeon":    "Code Surgeon",
		"steady_shipper":  "Steady Shipper",
	},
	PersonaTaglines: map[string]string{
		"night_owl":       "Shipping after midnight",
		"early_bird":      "First commit before breakfast",
		"weekend_warrior": "Building on Saturday and Sunday",
		"streak_machine":  "Showing up day after day",
		"code_surgeon":    "Deleting more than adding",
		"steady_shipper":  "Consistent progress all year",
	},
	PersonaWhy: map[string]string{
		"night_share":   "%d%% of commits between 22:00 and 05:00",
		"morning_share": "%d%% of commits between 05:00 and 09:00",
		"weekend_share": "%d%% of commits on weekends",
		"streak_days":   "%s consecutive days of commits",
		"delete_ratio":  "%d lines deleted per 100 added",
		"commits":       "%s commits shipped",
	},
	PersonaWhyStreakOne:  "1 consecutive day of commits",
	PersonaWhyCommitOne:  "1 commit shipped",
	PersonaWhyCommitZero: "0 commits recorded",
}
