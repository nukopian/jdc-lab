// Package errorrate draws the blind random samples roadmap 2026-0097
// judges, to say how often the chunks are wrong: lines the sieve embeds,
// lines it leaves out, and the facts it lists in the details, each drawn
// uniformly from every one there is in a run, with a seed, so a draw can
// be made again.
package errorrate

import (
	"fmt"
	"maps"
	"math/rand/v2"
	"slices"
	"strings"

	"github.com/nukopian/jdc-lab/internal/chunk"
	"github.com/nukopian/jdc-lab/internal/facts"
	"github.com/nukopian/jdc-lab/internal/judgepage"
)

// A Line is one of cmd/lines -sieve's records: a line of an ad, as the
// sieve placed it.
type Line struct {
	ID      string `json:"id"` // the ad's ID and the line's number in it: "225657272:3"
	Ad      string `json:"ad"`
	Title   string `json:"title"`
	Text    string `json:"text"`
	Heading string `json:"heading,omitempty"`
	Kind    string `json:"kind"`
	By      string `json:"by,omitempty"`
}

// The pools a line is drawn from, by what the sieve did with it.
const (
	Embedded = "embedded"
	LeftOut  = "left out"
)

// PoolOf returns the pool of a line of kind: Embedded for the kinds whose
// chunks are embedded, LeftOut for those left out, and "" for the
// details, kept as metadata, whose facts are drawn instead.
func PoolOf(kind string) string {
	switch kind {
	case "summary", "role", "responsibilities", "requirements", "desirable", "benefits":
		return Embedded
	case "boilerplate", "title again", "uncategorised":
		return LeftOut
	}
	return ""
}

// Draw returns n of items, or all of them if there are fewer, drawn
// uniformly without replacement, in the random order r drew them.
func Draw[T any](items []T, n int, r *rand.Rand) []T {
	n = min(n, len(items))
	// A partial Fisher-Yates shuffle of the indexes: each step swaps a
	// random one of those not yet drawn into place i.
	idx := make([]int, len(items))
	for i := range idx {
		idx[i] = i
	}
	out := make([]T, n)
	for i := range n {
		j := i + r.IntN(len(idx)-i)
		idx[i], idx[j] = idx[j], idx[i]
		out[i] = items[idx[i]]
	}
	return out
}

// A Drawn line is a line drawn to judge, with its pool, which the page
// doesn't show.
type Drawn struct {
	Line
	Pool string `json:"pool"`
}

// DrawLines draws n lines from each pool of lines, and returns them
// mixed in a random order, so that the page shows nothing of the pool a
// line came from.
func DrawLines(lines []Line, n int, r *rand.Rand) []Drawn {
	byPool := map[string][]Line{}
	for _, l := range lines {
		if p := PoolOf(l.Kind); p != "" {
			byPool[p] = append(byPool[p], l)
		}
	}
	var out []Drawn
	for _, p := range []string{Embedded, LeftOut} {
		for _, l := range Draw(byPool[p], n, r) {
			out = append(out, Drawn{l, p})
		}
	}
	r.Shuffle(len(out), func(i, j int) { out[i], out[j] = out[j], out[i] })
	return out
}

// A Fact is a fact an ad's details list, with where it's from.
type Fact struct {
	ID    string     `json:"id"` // the ad's ID and the fact's number in its details: "225657272:f3"
	Ad    string     `json:"ad"`
	Title string     `json:"title"`
	Fact  facts.Fact `json:"fact"`
	// Line is the ad's first line holding the fact's text, if any.
	Line string `json:"line,omitempty"`
}

// FactsOf returns every fact the ads' details list, each with the ad's
// first line in lines that holds its text, or else its first field that
// does, written "label: value", as a field isn't a line of its own.
func FactsOf(ads []chunk.Ad, lines []Line) []Fact {
	byAd := map[string][]string{}
	for _, l := range lines {
		byAd[l.Ad] = append(byAd[l.Ad], l.Text)
	}
	for _, a := range ads {
		for _, c := range a.Chunks {
			for _, f := range c.Fields {
				byAd[a.ID] = append(byAd[a.ID], f.Label+": "+f.Value)
			}
		}
	}
	var out []Fact
	for _, a := range ads {
		n := 0
		for _, c := range a.Chunks {
			for _, f := range c.Facts {
				n++
				fact := Fact{ID: fmt.Sprintf("%s:f%d", a.ID, n), Ad: a.ID, Title: a.Title, Fact: f}
				for _, t := range byAd[a.ID] {
					if strings.Contains(t, f.Text) {
						fact.Line = t
						break
					}
				}
				out = append(out, fact)
			}
		}
	}
	return out
}

// Values writes a fact's values as the page shows them, in their names'
// order: "max 32000, min 28000, per year".
func Values(f facts.Fact) string {
	var vs []string
	for _, k := range slices.Sorted(maps.Keys(f.Values)) {
		if v := f.Values[k]; v != "" {
			vs = append(vs, k+" "+v)
		} else {
			vs = append(vs, k)
		}
	}
	return strings.Join(vs, ", ")
}

// PageLine is what the judging page shows of a line: its ad's title, its
// heading and its text, nothing of how it was placed.
func (d Drawn) PageLine() judgepage.Line {
	return judgepage.Line{ID: d.ID, Title: d.Title, Heading: d.Heading, Text: d.Text}
}

// PageLine is what the judging page shows of a fact: its kind as the
// heading, the text it was read from and the values read, and the line
// it's in.
func (f Fact) PageLine() judgepage.Line {
	return judgepage.Line{
		ID:      f.ID,
		Title:   f.Title,
		Heading: f.Fact.Kind,
		Text:    fmt.Sprintf("%q read as %s", f.Fact.Text, Values(f.Fact)),
		Context: f.Line,
	}
}

// FactChoices are the verdicts on a fact.
var FactChoices = []judgepage.Choice{
	{Name: "right", Question: "A term of this job, its values read rightly?"},
	{Name: "not_the_jobs", Question: "Not a term of this job: another job's, a reward, a distance…?"},
	{Name: "misread", Question: "A term of this job, but a value read wrongly or missing?"},
	{Name: "cant_tell", Question: "Can't tell"},
}

// FactHelp is the line under the facts page's title.
const FactHelp = "Is each fact a term of the job, and are its values read rightly? The line it was read from is shown under it."
