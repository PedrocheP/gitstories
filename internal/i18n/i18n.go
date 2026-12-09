// Package i18n holds every user-facing string. v1 ships English only; a
// translation is a copy of EN with the values changed.
package i18n

// Text is one language.
type Text struct {
	Usage        string
	ErrNoGit     string
	ErrNoIdent   string
	ErrBadYear   string
	ErrBadTheme  string // %s "--theme" or "GITSTORIES_THEME", %q the value given
	Warning      string
	ErrNoFolder  string // %s the path
	ErrNotFolder string // %s the path
	// NoRepos* say that nothing was found to scan (%s the folder).
	NoRepos       string   // when no common code folder exists
	NoReposHead   string   // before the list of existing code folders
	NoReposCmd    string   // one ready-to-run command, %s the folder
	NoCommits     string   // %d repos, %s folder, %s emails, %d year
	NoCommitsOne  string   // same, for a single repo
	NoCommitsTips []string // hints; the last one has %d, the year before
	SummaryTitle  string
	SummaryLines  []string // fmt verbs, filled in order by cmd/gitstories
	Personas      map[string]string
	// PersonaTaglines is a short joke per persona; PersonaWhy is the sentence
	// with the metric that earned it, keyed by stats.Metric* (fmt verbs).
	PersonaTaglines map[string]string
	PersonaWhy      map[string]string
	MonthsShort     [12]string
	MonthsLong      [12]string
	WeekdaysShort   [7]string // Monday first
	WeekdaysLong    [7]string // Monday first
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

	Intro     IntroStory
	Commits   CommitsStory
	Streak    StreakStory
	Rhythm    RhythmStory
	Persona   PersonaStory
	Languages LanguagesStory
	Projects  ProjectsStory
	Lines     LinesStory
	Words     WordsStory
	VsLast    VsLastStory
	Summary   SummaryStory
}

// IntroStory is story 1.
type IntroStory struct {
	Title    string // year
	Subtitle string
	Scanned  string // repos found, projects after grouping clones
	Clones   string // shown only when clones were grouped: repos − projects
	Active   string // projects with your commits this year, of all projects
	Identity string // the emails that count as you
	FewRepos string // %s how many, %s folder: hint when only 2 repos were found
	FewOne   string // %s folder: same, for a single repo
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

// StreakStory is story 3.
type StreakStory struct {
	Unit     string // after the big number
	UnitOne  string
	Range    string // %s first day, %s last day
	RangeOne string // a one-day streak: %s the day
	OfYear   string // %s percent of the year
	What     string // what a streak is, in one line
}

// RhythmStory is story 4.
type RhythmStory struct {
	Title      string
	PeakHour   string // %s hour range, e.g. "22:00–23:00"
	PeakDay    string // %s weekday
	GridWhy    string // how to read the hour × weekday grid
	LegendUnit string // after the shade ranges
}

// PersonaStory is story 5.
type PersonaStory struct {
	Lead       string // before the reveal
	Earned     string // label above the metric that earned the persona
	How        string // how a persona is chosen
	HowDefault string // for the persona nothing stood out for
}

// LanguagesStory is story 6.
type LanguagesStory struct {
	Title    string
	Why      string // what the bars measure
	Lines    string // %s lines changed
	LinesOne string
}

// ProjectsStory is story 7.
type ProjectsStory struct {
	Title      string
	Commits    string // %s commits
	CommitsOne string
	Clones     string // %s clones merged into this project
	More       string // %s more projects not shown
	Why        string // what the bars measure, and that clones are merged
}

// LinesStory is story 8: the busiest day, lines added and deleted, and the
// biggest commit. Each part is left out when there is no data for it.
type LinesStory struct {
	BusiestDay   string // %s weekday and date
	BusiestCount string // %s commits
	BusiestOne   string
	Added        string // %s lines
	Deleted      string
	Ratio        string // %s lines deleted per 100 added
	RatioWhy     string // what the ratio means
	LinesWhy     string // which files are not counted
	Biggest      string // heading of the biggest commit
	BiggestWhere string // %s project, %s date
	BiggestSize  string // %s added, %s deleted, %s files
	BiggestOne   string // same, for a single file
	BiggestWhy   string // what "biggest" means
}

// WordsStory is story 9.
type WordsStory struct {
	TopWord    string // %s the word, %s how many times
	TopWordOne string
	WordsHead  string
	WordsWhy   string
	KindsHead  string
	KindsWhy   string
	Times      string // %s times
	TimesOne   string
	Kinds      map[string]string // by stats.Kinds
}

// VsLastStory is story 10.
type VsLastStory struct {
	More       string // after the big percentage, %d the previous year
	Fewer      string
	Same       string
	Commits    string // heading of the commits bars
	ActiveDays string // heading of the active-days bars
	Why        string
}

// SummaryStory is story 11.
type SummaryStory struct {
	Title      string // %d year
	Commits    string // label
	ActiveDays string
	Projects   string
	Streak     string
	Persona    string
	TopLang    string
	Lines      string
	VsLast     string // %d the previous year
	Days       string // %s days
	DaysOne    string
	SaveHint   string // %s the key, %s the file name
	SaveKey    string
	Privacy    string // what the card leaves out
	Saved      string // %s the file written
	SaveFailed string // %v the error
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
  --autoplay      advance the stories by themselves (for recordings);
                  hides your emails on the first story
  --no-motion     no animation, backgrounds or transitions: every story
                  shows its final frame (same as GITSTORIES_NO_MOTION=1 or
                  NO_MOTION=1; NO_COLOR also turns the effects off)
  --theme NAME    colours: auto (default), ansi, dark or light (same as
                  GITSTORIES_THEME=NAME). auto uses your Omarchy theme if
                  you have one, else a built-in dark theme (light on a
                  light terminal), else your terminal's 16 colours (fewer
                  than 256 colours, NO_COLOR or --no-motion); ansi always
                  uses your terminal's 16 colours
  --version       print the version

Without a path, only the current folder is scanned.

Examples:
  gitstories ~/Projects
  gitstories ~/Projects --year 2025
  gitstories ~/Projects --email me@work.com
  gitstories card ~/Projects -o card.svg

  gitstories card [path] [flags]   save your year as an SVG card
                                   (gitstories card --help)
`,
	ErrNoGit:     "gitstories needs git: install it and make sure it is in your PATH.",
	ErrNoIdent:   "I don't know which commits are yours: run `git config --global user.email you@example.com` or pass --email.",
	ErrBadYear:   "--year must be a year like 2026.",
	ErrBadTheme:  "%s must be auto, ansi, dark or light (got %q).",
	Warning:      "warning: skipped %s",
	ErrNoFolder:  "No such folder: %s",
	ErrNotFolder: "%s is a file, not a folder",
	NoRepos:      "No git repositories found under %s. Point gitstories at the folder where you keep your code, for example: gitstories ~/Projects",
	NoReposHead:  "No git repositories found under %s. Point gitstories at the folder where you keep your code, for example:",
	NoReposCmd:   "  gitstories %s",
	NoCommits:    "Found %d repositories under %s, but none have commits by %s in %d.",
	NoCommitsOne: "Found 1 repository under %s, but it has no commits by %s in %d.",
	NoCommitsTips: []string{
		"  - Your git email is shown by `git config user.email`.",
		"  - Add other addresses with --email you@other.com.",
		"  - Try another year with --year %d.",
	},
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
	WeekdaysLong:  [7]string{"Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday", "Sunday"},
	Card:          CardEN,
	Stories: Stories{
		KeysHelp:     "← back   → / space next   q quit",
		KeysHelpLast: "← back   s save card   q quit",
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
			FewRepos: "Only %s repos found in %s. Have more? Run: gitstories ~/Projects",
			FewOne:   "Only 1 repo found in %s. Have more? Run: gitstories ~/Projects",
		},
		Commits: CommitsStory{
			Unit:        "commits in %d",
			UnitOne:     "commit in %d",
			ActiveDays:  "on %s active days: %s%% of the %d days in the year",
			PerDay:      "%s commits on a typical active day (average)",
			BusiestMon:  "Busiest month: %s, with %s commits",
			LegendNone:  "none",
			LegendUnit:  "commits a day",
			CalendarWhy: "Each square is one day: fuller and greener means more commits.",
		},
		Streak: StreakStory{
			Unit:     "days in a row with commits",
			UnitOne:  "day in a row with commits",
			Range:    "from %s to %s",
			RangeOne: "on %s",
			OfYear:   "%s%% of the year",
			What:     "Your longest streak: days in a row with at least one commit.",
		},
		Rhythm: RhythmStory{
			Title:      "When you commit",
			PeakHour:   "Peak hour: %s",
			PeakDay:    "Busiest weekday: %s",
			GridWhy:    "Each square is an hour of the week: fuller and greener means more commits.",
			LegendUnit: "commits in that hour",
		},
		Persona: PersonaStory{
			Lead:       "Your persona is",
			Earned:     "What earned it",
			How:        "gitstories picks the habit that stands out most in your year.",
			HowDefault: "No habit stood out more than the rest, so you get the all-rounder.",
		},
		Languages: LanguagesStory{
			Title:    "Languages",
			Why:      "Share of the lines you changed, by file extension. Lock files, vendored and generated files are left out.",
			Lines:    "%s lines",
			LinesOne: "1 line",
		},
		Projects: ProjectsStory{
			Title:      "Top projects",
			Commits:    "%s commits",
			CommitsOne: "1 commit",
			Clones:     "%s clones merged",
			More:       "and %s more",
			Why:        "Bars show each project's share of your commits. Clones and forks of the same code count as one project.",
		},
		Lines: LinesStory{
			BusiestDay:   "Busiest day: %s",
			BusiestCount: "%s commits that day",
			BusiestOne:   "1 commit that day",
			Added:        "%s lines added",
			Deleted:      "%s lines deleted",
			Ratio:        "You deleted %s lines for every 100 you added",
			RatioWhy:     "100 would mean you deleted as much as you wrote.",
			LinesWhy:     "Lock files, vendored and generated files are left out.",
			Biggest:      "Biggest commit",
			BiggestWhere: "%s, %s",
			BiggestSize:  "%s added, %s deleted, in %s files",
			BiggestOne:   "%s added, %s deleted, in 1 file",
			BiggestWhy:   "The commit that changed the most lines.",
		},
		Words: WordsStory{
			TopWord:    "Your most used word: %s (%s times)",
			TopWordOne: "Your most used word: %s (1 time)",
			WordsHead:  "Words in your commit messages",
			WordsWhy:   "Common words and type prefixes (feat, fix…) are left out.",
			KindsHead:  "What kind of commits",
			KindsWhy:   "Read from the message prefix (feat:, fix:…) or its first word.",
			Times:      "%s×",
			TimesOne:   "1×",
			Kinds: map[string]string{
				"feat": "features", "fix": "fixes", "refactor": "refactors", "docs": "docs",
				"test": "tests", "chore": "chores", "wip": "wip", "other": "other",
			},
		},
		VsLast: VsLastStory{
			More:       "more commits than in %d",
			Fewer:      "fewer commits than in %d",
			Same:       "the same number of commits as in %d",
			Commits:    "Commits",
			ActiveDays: "Active days",
			Why:        "Both years are counted the same way: your commits in every repo found.",
		},
		Summary: SummaryStory{
			Title:      "Your %d, in short",
			Commits:    "Commits",
			ActiveDays: "Active days",
			Projects:   "Projects",
			Streak:     "Longest streak",
			Persona:    "Persona",
			TopLang:    "Top language",
			Lines:      "Lines",
			VsLast:     "vs %d",
			Days:       "%s days",
			DaysOne:    "1 day",
			SaveHint:   "Press %s to save your card as %s",
			SaveKey:    "S",
			Privacy:    "The card never shows repo names or emails.",
			Saved:      "Saved %s",
			SaveFailed: "Could not save the card: %v",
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
