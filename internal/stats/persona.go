package stats

// Persona IDs. Their names and jokes live in internal/i18n.
const (
	PersonaNightOwl       = "night_owl"
	PersonaEarlyBird      = "early_bird"
	PersonaWeekendWarrior = "weekend_warrior"
	PersonaStreakMachine  = "streak_machine"
	PersonaCodeSurgeon    = "code_surgeon"
	PersonaSteadyShipper  = "steady_shipper" // the default when nothing stands out
)

// Metric names, the "why" of a persona.
const (
	MetricNightShare   = "night_share"   // Value: 0–1
	MetricMorningShare = "morning_share" // Value: 0–1
	MetricWeekendShare = "weekend_share" // Value: 0–1
	MetricStreakDays   = "streak_days"   // Value: days
	MetricDeleteRatio  = "delete_ratio"  // Value: lines deleted / max(lines added, 1); see pickPersona
	MetricCommits      = "commits"       // Value: commits (default persona)
)

// Thresholds: a persona qualifies when its metric reaches the threshold; among
// those that qualify, the one furthest above its threshold (value/threshold)
// wins. Ties go to the earlier persona in the list.
const (
	nightThreshold   = 0.30 // 30 % of commits between 22:00 and 04:59
	morningThreshold = 0.25 // 25 % between 05:00 and 08:59
	weekendThreshold = 0.40 // 40 % on Sat+Sun (an even spread is 28.6 %)
	streakThreshold  = 14   // two weeks in a row
	deleteThreshold  = 0.80 // deleted ≥ 80 % of what was added…
	surgeonMinLines  = 1000 // …over at least this many changed lines
	minCommits       = 10   // below this, every share is noise
	maxScore         = 4.0
)

func pickPersona(r Report) Persona {
	if r.Totals.Commits < minCommits {
		return Persona{ID: PersonaSteadyShipper, Metric: MetricCommits, Value: float64(r.Totals.Commits)}
	}
	type candidate struct {
		p         Persona
		threshold float64
	}
	cands := []candidate{
		{Persona{PersonaNightOwl, MetricNightShare, r.Rhythm.NightShare}, nightThreshold},
		{Persona{PersonaEarlyBird, MetricMorningShare, r.Rhythm.MorningShare}, morningThreshold},
		{Persona{PersonaWeekendWarrior, MetricWeekendShare, r.Rhythm.WeekendShare}, weekendThreshold},
		{Persona{PersonaStreakMachine, MetricStreakDays, float64(r.LongestStreak.Days)}, streakThreshold},
	}
	if a, d := r.Totals.LinesAdded, r.Totals.LinesDeleted; a+d >= surgeonMinLines {
		// A year of only deletions is surgery at its purest, but has no real
		// ratio: dividing by max(a, 1) keeps Value finite (JSON has no +Inf)
		// and the score capped. Renderers must not show it as "per 100
		// added" when Totals.LinesAdded is 0.
		cands = append(cands, candidate{
			Persona{PersonaCodeSurgeon, MetricDeleteRatio, round3(float64(d) / float64(max(a, 1)))}, deleteThreshold,
		})
	}

	best := Persona{ID: PersonaSteadyShipper, Metric: MetricCommits, Value: float64(r.Totals.Commits)}
	bestScore := 1.0
	for _, c := range cands {
		// Cap the score: a ratio like 99 deleted per added line must not beat
		// every share-based persona by default (their max is 1/0.25 = 4).
		if score := min(c.p.Value/c.threshold, maxScore); score >= bestScore && (best.ID == PersonaSteadyShipper || score > bestScore) {
			best, bestScore = c.p, score
		}
	}
	return best
}
