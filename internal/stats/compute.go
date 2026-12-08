package stats

import (
	"math"
	"sort"
	"time"
)

// Compute builds the Report for year from your deduplicated commits. Commits
// outside year (and year-1, used for the comparison) are ignored. A commit
// belongs to the year of its *local* date, the one its author saw on the clock.
// Identity and Scan are left for the caller to fill in.
func Compute(commits []Commit, year int) Report {
	r := Report{
		SchemaVersion: SchemaVersion,
		Year:          year,
		Identity:      []string{},
		Calendar:      make([]int, daysIn(year)),
		Languages:     []Share{},
		Projects:      []Project{},
		Words:         Words{Top: []WordCount{}, Kinds: map[string]int{}},
		PreviousYear:  YearDelta{Year: year - 1},
	}
	for _, k := range Kinds {
		r.Words.Kinds[k] = 0
	}

	prevDays := map[int]bool{}
	langLines := map[string]int{}
	wordCounts := map[string]int{}
	files := map[[2]string]bool{}
	projects := map[string]*Project{}
	var big *BigCommit

	for _, c := range commits {
		y, _, _ := c.When.Date()
		if y == year-1 {
			r.PreviousYear.Commits++
			prevDays[c.When.YearDay()] = true
			continue
		}
		if y != year {
			continue
		}

		r.Totals.Commits++
		r.Calendar[c.When.YearDay()-1]++
		r.Months[c.When.Month()-1]++
		r.Rhythm.Grid[mondayFirst(c.When.Weekday())][c.When.Hour()]++

		p := projects[c.Project]
		if p == nil {
			p = &Project{Name: c.Project}
			projects[c.Project] = p
		}
		p.Commits++

		r.Words.Kinds[kindOf(c.Subject)]++
		for _, w := range words(c.Subject) {
			wordCounts[w]++
		}

		if c.Files == nil {
			continue
		}
		var added, deleted, nfiles int
		for _, f := range c.Files {
			if !counted(f.Path) {
				continue
			}
			nfiles++
			files[[2]string{c.Project, f.Path}] = true
			added += f.Added
			deleted += f.Deleted
			if l := language(f.Path); l != "" {
				langLines[l] += f.Added + f.Deleted
			}
		}
		r.Totals.LinesAdded += added
		r.Totals.LinesDeleted += deleted
		p.LinesAdded += added
		p.LinesDeleted += deleted
		// A commit with no changed lines (binary files, mode changes, empty
		// files) is never "the biggest": it would show as +0/-0.
		if nfiles > 0 && added+deleted > 0 && (big == nil || added+deleted > big.Added+big.Deleted ||
			(added+deleted == big.Added+big.Deleted && c.Hash < big.Hash)) {
			big = &BigCommit{
				Hash: c.Hash, Project: c.Project, Subject: c.Subject,
				Date: c.When.Format(time.DateOnly), Added: added, Deleted: deleted, Files: nfiles,
			}
		}
	}

	r.Totals.FilesTouched = len(files)
	r.BiggestCommit = big
	r.Words.Top = topWords(wordCounts, 10)

	for day, n := range r.Calendar {
		if n == 0 {
			continue
		}
		r.Totals.ActiveDays++
		if n > r.BusiestDay.Commits {
			r.BusiestDay = Day{Date: dateOf(year, day), Commits: n}
		}
	}
	r.LongestStreak = longestStreak(r.Calendar, year)
	r.Rhythm = rhythm(r.Rhythm.Grid, r.Totals.Commits)
	r.Languages = languageShares(langLines)
	// Scan.Projects is every project found on disk, active or not: only the
	// caller, which saw the repos, knows it.
	r.Projects = projectList(projects, r.Totals.Commits)

	r.PreviousYear.ActiveDays = len(prevDays)
	if r.PreviousYear.Commits > 0 {
		pct := round1(100 * float64(r.Totals.Commits-r.PreviousYear.Commits) / float64(r.PreviousYear.Commits))
		r.PreviousYear.CommitsChangePct = &pct
	}

	r.Persona = pickPersona(r)
	return r
}

func daysIn(year int) int {
	return time.Date(year, 12, 31, 0, 0, 0, 0, time.UTC).YearDay()
}

// dateOf turns a 0-based day index of year into YYYY-MM-DD.
func dateOf(year, dayIndex int) string {
	return time.Date(year, 1, 1+dayIndex, 0, 0, 0, 0, time.UTC).Format(time.DateOnly)
}

func mondayFirst(w time.Weekday) int { return (int(w) + 6) % 7 }

func longestStreak(cal []int, year int) Streak {
	var best Streak
	run := 0
	for i, n := range cal {
		if n == 0 {
			run = 0
			continue
		}
		run++
		if run > best.Days {
			best = Streak{Days: run, Start: dateOf(year, i-run+1), End: dateOf(year, i)}
		}
	}
	return best
}

func rhythm(grid [7][24]int, total int) Rhythm {
	r := Rhythm{Grid: grid}
	if total == 0 {
		return r
	}
	var hours [24]int
	var days [7]int
	var night, morning, weekend int
	for d := range grid {
		for h, n := range grid[d] {
			hours[h] += n
			days[d] += n
			switch {
			case h >= 22 || h < 5:
				night += n
			case h < 9:
				morning += n
			}
			if d >= 5 {
				weekend += n
			}
		}
	}
	r.PeakHour = argmax(hours[:])
	r.PeakWeekday = argmax(days[:])
	t := float64(total)
	r.NightShare = round3(float64(night) / t)
	r.MorningShare = round3(float64(morning) / t)
	r.WeekendShare = round3(float64(weekend) / t)
	return r
}

// argmax returns the first index of the largest value.
func argmax(xs []int) int {
	best := 0
	for i, x := range xs {
		if x > xs[best] {
			best = i
		}
	}
	return best
}

const maxLanguages = 6

func languageShares(lines map[string]int) []Share {
	total := 0
	out := make([]Share, 0, len(lines))
	for name, n := range lines {
		if n == 0 {
			continue
		}
		total += n
		out = append(out, Share{Name: name, Lines: n})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Lines != out[j].Lines {
			return out[i].Lines > out[j].Lines
		}
		return out[i].Name < out[j].Name
	})
	if len(out) > maxLanguages+1 { // keep a lone 7th language instead of "Other" with one entry
		other := Share{Name: "Other"}
		for _, s := range out[maxLanguages:] {
			other.Lines += s.Lines
		}
		out = append(out[:maxLanguages], other)
	}
	for i := range out {
		out[i].Percent = round1(100 * float64(out[i].Lines) / float64(total))
	}
	return out
}

func projectList(m map[string]*Project, total int) []Project {
	out := make([]Project, 0, len(m))
	for _, p := range m {
		p.Percent = round1(100 * float64(p.Commits) / float64(total))
		out = append(out, *p)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Commits != out[j].Commits {
			return out[i].Commits > out[j].Commits
		}
		return out[i].Name < out[j].Name
	})
	return out
}

// round1 rounds to one decimal and never returns -0 (JSON would print "-0").
func round1(x float64) float64 { return math.Round(x*10)/10 + 0 }
func round3(x float64) float64 { return math.Round(x*1000) / 1000 }
