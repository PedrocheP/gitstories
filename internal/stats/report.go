// Package stats turns a list of commits into a Report: the year-in-review
// numbers that the TUI and the SVG card render. It is pure (no I/O, no clock)
// so every calculation can be tested with hand-made commits.
//
// Report is the contract between the engine and every renderer, serialised by
// `gitstories --json`. Changing its fields is an explicit, separate task; bump
// SchemaVersion when you do.
package stats

import "time"

// SchemaVersion is the version of the Report JSON layout.
const SchemaVersion = 1

// Commit is one of *your* commits, already deduplicated across clones.
type Commit struct {
	Hash    string
	Project string    // project name after grouping clones
	When    time.Time // author date, in the author's own time zone
	Subject string
	// Files is nil when the line counts are unknown (e.g. the boundary commit
	// of a shallow clone, whose diff would be the whole tree).
	Files []File
}

// File is one changed path of a commit.
type File struct {
	Path    string
	Added   int
	Deleted int
	Binary  bool
}

// Report is the whole year, ready to render.
type Report struct {
	SchemaVersion int      `json:"schema_version"`
	Year          int      `json:"year"`
	Identity      []string `json:"identity"` // author emails that count as "you"
	Scan          Scan     `json:"scan"`
	Totals        Totals   `json:"totals"`

	// Calendar has one entry per day of Year (index 0 = 1 January): commits
	// that day, by the commit's own local date.
	Calendar []int   `json:"calendar"`
	Months   [12]int `json:"months"` // commits per month, index 0 = January

	LongestStreak Streak    `json:"longest_streak"`
	Rhythm        Rhythm    `json:"rhythm"`
	Persona       Persona   `json:"persona"`
	Languages     []Share   `json:"languages"` // biggest first, at most 6 + "Other"
	Projects      []Project `json:"projects"`  // most commits first
	BusiestDay    Day       `json:"busiest_day"`
	// BiggestCommit is nil when no commit has known line counts.
	BiggestCommit *BigCommit `json:"biggest_commit"`
	Words         Words      `json:"words"`
	PreviousYear  YearDelta  `json:"previous_year"`
}

// Scan says what was looked at.
type Scan struct {
	Repos            int `json:"repos"`              // distinct repositories found (worktrees count once)
	ReposWithCommits int `json:"repos_with_commits"` // of those, how many had your commits this year
	Projects         int `json:"projects"`           // every project found (clones/forks grouped into one), active this year or not
}

// Totals are the headline numbers of the year.
type Totals struct {
	Commits      int `json:"commits"`
	ActiveDays   int `json:"active_days"`
	LinesAdded   int `json:"lines_added"`   // lock files, vendored and data files excluded
	LinesDeleted int `json:"lines_deleted"` // same exclusions
	FilesTouched int `json:"files_touched"` // distinct (project, path) pairs
}

// Streak is a run of consecutive active days inside the year.
type Streak struct {
	Days  int    `json:"days"`
	Start string `json:"start,omitempty"` // YYYY-MM-DD
	End   string `json:"end,omitempty"`   // YYYY-MM-DD
}

// Rhythm is when you commit, in each commit's own local time.
type Rhythm struct {
	// Grid[weekday][hour] counts commits; weekday 0 = Monday … 6 = Sunday.
	Grid        [7][24]int `json:"grid"`
	PeakHour    int        `json:"peak_hour"`    // 0–23
	PeakWeekday int        `json:"peak_weekday"` // 0 = Monday
	// Shares are 0–1 fractions of the year's commits.
	NightShare   float64 `json:"night_share"`   // 22:00–04:59
	MorningShare float64 `json:"morning_share"` // 05:00–08:59
	WeekendShare float64 `json:"weekend_share"` // Saturday + Sunday
}

// Persona is the archetype picked for the year, with the number that earned it
// so a renderer can show *why* ("42 % of your commits after 22:00").
type Persona struct {
	ID     string  `json:"id"`     // see Persona* constants
	Metric string  `json:"metric"` // see Metric* constants (the default persona uses "commits")
	Value  float64 `json:"value"`  // the metric's value (a share, a day count or a ratio)
}

// Share is one slice of a breakdown.
type Share struct {
	Name    string  `json:"name"`
	Lines   int     `json:"lines"`   // lines added + deleted
	Percent float64 `json:"percent"` // 0–100, one decimal
}

// Project is a group of clones/forks of the same history.
type Project struct {
	Name         string  `json:"name"`
	Commits      int     `json:"commits"`
	Percent      float64 `json:"percent"` // of the year's commits, 0–100, one decimal
	LinesAdded   int     `json:"lines_added"`
	LinesDeleted int     `json:"lines_deleted"`
	Clones       int     `json:"clones"` // repositories on disk that belong to it
}

// Day is a single calendar day.
type Day struct {
	Date    string `json:"date,omitempty"` // YYYY-MM-DD
	Commits int    `json:"commits"`
}

// BigCommit is the commit with the most changed lines.
type BigCommit struct {
	Hash    string `json:"hash"`
	Project string `json:"project"`
	Subject string `json:"subject"`
	Date    string `json:"date"` // YYYY-MM-DD
	Added   int    `json:"added"`
	Deleted int    `json:"deleted"`
	Files   int    `json:"files"`
}

// Words summarises commit subjects.
type Words struct {
	Top []WordCount `json:"top"` // at most 10, stop words and commit types removed
	// Kinds counts commits by type: fix, feat, refactor, docs, test, chore,
	// wip, other (conventional-commit prefix first, then a first-word guess).
	Kinds map[string]int `json:"kinds"`
}

// WordCount is one word and how many subjects used it.
type WordCount struct {
	Word  string `json:"word"`
	Count int    `json:"count"`
}

// YearDelta compares with the year before.
type YearDelta struct {
	Year       int `json:"year"`
	Commits    int `json:"commits"`
	ActiveDays int `json:"active_days"`
	// CommitsChangePct is nil when the previous year had no commits.
	CommitsChangePct *float64 `json:"commits_change_pct"`
}
