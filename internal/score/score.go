// Package score scores kinds given to lines against kinds judged by hand,
// as roadmap 2026-0040's test set is scored: each flag's judged lines
// weighted back to all the flagged lines of the held-back ads.
//
// The test set was drawn per flag, part from lines where the rules and
// the word-count classifier disagreed, part at random, so a flag's lines
// aren't a fair sample of it. Each flag's score is the share right on
// its disagreeing lines and on its agreeing lines, weighted by how often
// the two disagree over all its lines; the flags are then weighted by
// how many lines each has.
//
// Kinds are compared in eight kinds, docs/KINDS.md's, or in six, with
// the role taking in the responsibilities and the requirements the
// desirable (Six).
package score

import "slices"

// CantTell is the judgement of a line that can't be placed; such lines
// aren't scored.
const CantTell = "cant_tell"

// Six returns kind in six kinds: the role for the responsibilities, the
// requirements for the desirable, and any other kind as it is.
func Six(kind string) string {
	switch kind {
	case "responsibilities":
		return "role"
	case "desirable":
		return "requirements"
	}
	return kind
}

// A Line is a line of the test set as it was drawn.
type Line struct {
	ID        string `json:"id"`
	Flag      string `json:"flag"`
	Section   string `json:"section"`
	Kind      string `json:"kind"`      // the rules' kind when drawn
	Wordcount string `json:"wordcount"` // the word-count classifier's
}

// Disagreed says whether the rules and the word-count classifier
// disagreed on the line when it was drawn.
func (l Line) Disagreed() bool { return l.Kind != l.Wordcount }

// Options say how kinds are compared.
type Options struct {
	// Six compares kinds in six (see Six).
	Six bool
	// D11 counts the role or the responsibilities as right for a line
	// judged either, placed by its wording in a section of the role:
	// roadmap 2026-0040's D11, a task under a role heading.
	D11 bool
}

// Right says whether given is right for the line judged judged.
func (o Options) Right(l Line, judged, given string) bool {
	if o.Six {
		judged, given = Six(judged), Six(given)
	}
	if judged == given {
		return true
	}
	pair := func(k string) bool { return k == "role" || k == "responsibilities" }
	return o.D11 && l.Flag == "wording" && l.Section == "role" && pair(judged) && pair(given)
}

// A Flag is how one flag scored.
type Flag struct {
	Judged   int     // lines judged a kind
	Disagree int     // of those, lines where the rules and the word-count classifier disagreed
	Right    int     // lines given the judged kind
	Score    float64 // the share right, weighted back to the flag's lines
}

// Score scores the kinds given to the test set's lines, by line ID,
// against the kinds judged. share is, for each flag, the share of all
// its lines on which the rules and the word-count classifier disagreed
// when the set was drawn, and size how many lines each flag has. A line
// with no kind given isn't scored.
//
// It returns each flag's score, and all of them weighted by size.
func Score(lines []Line, judged, given map[string]string, share map[string]float64, size map[string]int, o Options) (map[string]Flag, float64) {
	type tally struct{ d, a, rd, ra int }
	t := map[string]*tally{}
	for _, l := range lines {
		j, ok := judged[l.ID]
		if !ok || j == CantTell {
			continue
		}
		g, ok := given[l.ID]
		if !ok {
			continue
		}
		c := t[l.Flag]
		if c == nil {
			c = &tally{}
			t[l.Flag] = c
		}
		right := 0
		if o.Right(l, j, g) {
			right = 1
		}
		if l.Disagreed() {
			c.d++
			c.rd += right
		} else {
			c.a++
			c.ra += right
		}
	}
	flags := map[string]Flag{}
	total := 0
	for f := range t {
		total += size[f]
	}
	var all float64
	keys := make([]string, 0, len(t))
	for f := range t {
		keys = append(keys, f)
	}
	slices.Sort(keys) // sum in one order, so the result doesn't vary by a rounding
	for _, f := range keys {
		c := t[f]
		s := share[f]*frac(c.rd, c.d) + (1-share[f])*frac(c.ra, c.a)
		flags[f] = Flag{Judged: c.d + c.a, Disagree: c.d, Right: c.rd + c.ra, Score: s}
		if total > 0 {
			all += float64(size[f]) / float64(total) * s
		}
	}
	return flags, all
}

func frac(a, b int) float64 {
	if b == 0 {
		return 0
	}
	return float64(a) / float64(b)
}
