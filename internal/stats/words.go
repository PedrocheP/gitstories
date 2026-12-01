package stats

import (
	"regexp"
	"sort"
	"strings"
	"unicode"
)

// Commit kinds, in the order renderers should show them.
var Kinds = []string{"feat", "fix", "refactor", "docs", "test", "chore", "wip", "other"}

var conventional = regexp.MustCompile(`^([a-zA-Z]+)(\([^)]*\))?!?:`)

// kindAliases maps conventional-commit types and common first words to a kind.
var kindAliases = map[string]string{
	"feat": "feat", "feature": "feat", "add": "feat", "adds": "feat", "added": "feat",
	"implement": "feat", "implements": "feat", "new": "feat",
	"añade": "feat", "añadir": "feat", "añadido": "feat", "nuevo": "feat", "nueva": "feat",
	"fix": "fix", "fixes": "fix", "fixed": "fix", "bugfix": "fix", "hotfix": "fix",
	"arregla": "fix", "arreglar": "fix", "arreglo": "fix", "corrige": "fix", "corregir": "fix",
	"refactor": "refactor", "refactors": "refactor", "refactoring": "refactor",
	"cleanup": "refactor", "clean": "refactor", "perf": "refactor", "style": "refactor",
	"docs": "docs", "doc": "docs", "readme": "docs",
	"test": "test", "tests": "test",
	"chore": "chore", "build": "chore", "ci": "chore", "bump": "chore", "release": "chore",
	"merge": "chore", "revert": "chore", "update": "chore", "updates": "chore",
	"wip": "wip", "tmp": "wip", "temp": "wip",
}

// kindOf classifies one subject.
func kindOf(subject string) string {
	s := strings.TrimSpace(subject)
	if m := conventional.FindStringSubmatch(s); m != nil {
		if k, ok := kindAliases[strings.ToLower(m[1])]; ok {
			return k
		}
		return "other"
	}
	first := strings.ToLower(strings.TrimRightFunc(firstField(s), func(r rune) bool {
		return !unicode.IsLetter(r)
	}))
	if k, ok := kindAliases[first]; ok {
		return k
	}
	return "other"
}

func firstField(s string) string {
	if f := strings.Fields(s); len(f) > 0 {
		return f[0]
	}
	return ""
}

// words returns the lowercase words of a subject worth counting, once each.
func words(subject string) []string {
	s := strings.TrimSpace(subject)
	if m := conventional.FindStringSubmatchIndex(s); m != nil && kindAliases[strings.ToLower(s[m[2]:m[3]])] != "" {
		s = s[m[1]:] // drop "feat(ui):" but keep "parser:" (a subsystem is a real word)
	}
	seen := map[string]bool{}
	var out []string
	for _, w := range strings.FieldsFunc(strings.ToLower(s), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '\''
	}) {
		w = strings.Trim(w, "'")
		if len([]rune(w)) < 3 || stopWords[w] || kindAliases[w] != "" || isNumberOrHash(w) || seen[w] {
			continue
		}
		seen[w] = true
		out = append(out, w)
	}
	return out
}

func isNumberOrHash(w string) bool {
	hex := true
	for _, r := range w {
		if unicode.IsLetter(r) && !strings.ContainsRune("abcdef", r) {
			hex = false
		}
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) {
			return false
		}
	}
	if hex && len(w) >= 7 {
		return true // looks like a commit hash
	}
	return strings.IndexFunc(w, func(r rune) bool { return !unicode.IsDigit(r) }) < 0
}

func topWords(counts map[string]int, n int) []WordCount {
	out := make([]WordCount, 0, len(counts))
	for w, c := range counts {
		out = append(out, WordCount{w, c})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Count != out[j].Count {
			return out[i].Count > out[j].Count
		}
		return out[i].Word < out[j].Word
	})
	if len(out) > n {
		out = out[:n]
	}
	return out
}

// stopWords are English and Spanish filler words (the two languages we expect
// in commit messages for v1).
var stopWords = func() map[string]bool {
	m := map[string]bool{}
	for _, w := range strings.Fields(`
the and for with from into onto that this these those then than when what which
are was were been being has have had not but all any can will just also more
some its it's use used using via per out off now too very only like make makes
made get gets got set sets via was you your our their there here again still
yet don't doesn't can't won't isn't should would could
del las los una uno unos unas por para con sin que como más pero sus ese esa
este esta esto estos estas sobre entre desde hasta cuando donde todo toda todos
todas otro otra ahora también solo muy hay ser son está están fue nos les
`) {
		m[w] = true
	}
	return m
}()
