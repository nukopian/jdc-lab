// Package wordcount is the cheapest classifier of a line's kind: naive
// Bayes on its words and pairs of words, and its heading's words. It's
// the baseline any model has to beat (roadmap 2026-0040, D4): if counting
// words places a line as well, the model isn't needed.
package wordcount

import (
	"math"
	"slices"
	"strings"
	"unicode"
)

// A Model counts, for each kind, the features of the lines it's been
// given. Its zero value is ready to use.
type Model struct {
	lines    map[string]int            // lines of each kind
	counts   map[string]map[string]int // each kind's count of each feature
	totals   map[string]int            // each kind's count of all features
	features map[string]bool           // every feature seen
	all      int                       // lines in all
}

// Add counts a line of a kind, with the heading of its section.
func (m *Model) Add(text, heading, kind string) {
	if m.lines == nil {
		m.lines, m.counts, m.totals, m.features = map[string]int{}, map[string]map[string]int{}, map[string]int{}, map[string]bool{}
	}
	if m.counts[kind] == nil {
		m.counts[kind] = map[string]int{}
	}
	m.lines[kind]++
	m.all++
	for _, f := range Features(text, heading) {
		m.counts[kind][f]++
		m.totals[kind]++
		m.features[f] = true
	}
}

// Predict returns the kind most likely to have a line, with its heading,
// by its features: each kind's share of the lines, times the chance of
// each feature in that kind's, counts smoothed by adding one, so that a
// feature a kind never had doesn't rule it out. A tie goes to the kind
// first in alphabetical order. An untrained model predicts "".
func (m *Model) Predict(text, heading string) string {
	fs := Features(text, heading)
	kinds := make([]string, 0, len(m.lines))
	for k := range m.lines {
		kinds = append(kinds, k)
	}
	slices.Sort(kinds)
	best, bestScore := "", math.Inf(-1)
	v := float64(len(m.features))
	for _, k := range kinds {
		score := math.Log(float64(m.lines[k]) / float64(m.all))
		for _, f := range fs {
			score += math.Log((float64(m.counts[k][f]) + 1) / (float64(m.totals[k]) + v))
		}
		if score > bestScore {
			best, bestScore = k, score
		}
	}
	return best
}

// Features returns a line's features: its words, in lower case, each pair
// of words next to each other, and its heading's words, marked as the
// heading's ("h:about").
func Features(text, heading string) []string {
	ws := words(text)
	fs := slices.Clone(ws)
	for i := 1; i < len(ws); i++ {
		fs = append(fs, ws[i-1]+" "+ws[i])
	}
	for _, w := range words(heading) {
		fs = append(fs, "h:"+w)
	}
	return fs
}

// words returns the words of s in lower case: runs of letters and figures,
// a pound sign kept, as pay's is telling.
func words(s string) []string {
	return strings.FieldsFunc(strings.ToLower(s), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '£'
	})
}
