// Package errorrate draws the blind random samples roadmap 2026-0097
// judges, to say how often the chunks are wrong: lines the sieve embeds,
// lines it leaves out, and the facts it lists in the details, each drawn
// uniformly from every one there is in a run, with a seed, so a draw can
// be made again.
package errorrate

import (
	"fmt"
	"maps"
	"math"
	"math/rand/v2"
	"regexp"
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
	Item    bool   `json:"item,omitempty"` // a list's item, not prose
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
	n = max(min(n, len(items)), 0)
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
		Label:   "Read from",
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

// byKnownHeading matches the rules by which a known heading of a job's
// kind placed a line (the sieve's step 4), after any facts read in it:
// "its heading", "pay, its heading", "its heading, which heads the
// role". Not those by its wording, nor a learned heading's, which came
// from the classifier's own labels.
var byKnownHeading = regexp.MustCompile(`(^|, )its heading(, which heads the role)?$`)

// Headed reports whether the classifier's second opinion is asked of a
// line (roadmap 2026-0097, step 5): one a known heading placed in an
// embedded chunk, prose or a list's item, which the classifier never sees
// when the sieve places lines. The plan asked it of prose alone; the
// maintainer widened it to list items, where the sample's misses were.
func Headed(l Line) bool {
	return PoolOf(l.Kind) == Embedded && byKnownHeading.MatchString(l.By)
}

// Around returns the lines around lines[i] in its ad, up to n before and
// n after, one a line, a list's item marked "- ", and lines[i] itself
// marked ">> ", for a judging page to show the line in its place.
func Around(lines []Line, i, n int) string {
	var b strings.Builder
	for j := max(i-n, 0); j <= min(i+n, len(lines)-1); j++ {
		if lines[j].Ad != lines[i].Ad {
			continue
		}
		if b.Len() > 0 {
			b.WriteByte('\n')
		}
		if j == i {
			b.WriteString(">> ")
		}
		if lines[j].Item {
			b.WriteString("- ")
		}
		b.WriteString(lines[j].Text)
	}
	return b.String()
}

// Probs turns logits into probabilities, by softmax: each the share of
// exp(logit), less the largest first so that none overflows.
func Probs(logits []float32) []float64 {
	if len(logits) == 0 {
		return nil
	}
	top := slices.Max(logits)
	ps := make([]float64, len(logits))
	sum := 0.0
	for i, l := range logits {
		ps[i] = math.Exp(float64(l - top))
		sum += ps[i]
	}
	for i := range ps {
		ps[i] /= sum
	}
	return ps
}

// An Opinion is the classifier's second opinion of a line: how likely it
// finds the line boilerplate, and its likeliest kind.
type Opinion struct {
	Line
	Boilerplate float64 `json:"p_boilerplate"`
	Likeliest   string  `json:"likeliest"`
	// Around is the line in its place in the ad (see Around).
	Around string `json:"around,omitempty"`
}

// Spread counts opinions by their probability of boilerplate, in tenths:
// Spread(os)[9] is how many are 0.9 or more.
func Spread(os []Opinion) [10]int {
	var n [10]int
	for _, o := range os {
		n[min(int(o.Boilerplate*10), 9)]++
	}
	return n
}

// Above returns the opinions whose probability of boilerplate is cut or
// more.
func Above(os []Opinion, cut float64) []Opinion {
	var out []Opinion
	for _, o := range os {
		if o.Boilerplate >= cut {
			out = append(out, o)
		}
	}
	return out
}

// A Verdict is a judgement downloaded from a judging page, or the
// Claude judge's: a line's id, the kind or choice picked, and a note.
type Verdict struct {
	ID   string `json:"id"`
	Kind string `json:"kind"`
	Note string `json:"note,omitempty"`
}

// Embeds reports whether a verdict on a line says it should be embedded,
// and false for its second result if it can't tell. A note naming the
// title marks the title said again, left out, whatever kind was picked.
func (v Verdict) Embeds() (embeds, told bool) {
	if v.Kind == "cant_tell" {
		return false, false
	}
	if titleAgain.MatchString(v.Note) {
		return false, true
	}
	return PoolOf(v.Kind) == Embedded, true
}

// titleAgain is a note saying a line only says the title again: "Title
// again", "Title restated", "restates the job title".
var titleAgain = regexp.MustCompile(`(?i)\btitle\b.*\b(again|restat\w*|repeat\w*)|\b(restat|repeat)\w*\b.*\btitle\b`)

// Disagreements returns the lines of a page on which two judges differ
// over whether to embed them, each to judge again with both verdicts
// shown above its context: the maintainer's and the Claude judge's, so
// that neither is taken as right (roadmap 2026-0097). A can't-tell
// against a verdict either way differs too: the line is worth a second
// look.
func Disagreements(page []judgepage.Line, mine, theirs map[string]Verdict) []judgepage.Line {
	var out []judgepage.Line
	for _, l := range page {
		m, ok1 := mine[l.ID]
		t, ok2 := theirs[l.ID]
		if !ok1 || !ok2 {
			continue
		}
		me, toldMe := m.Embeds()
		th, toldThem := t.Embeds()
		if me == th && toldMe == toldThem {
			continue
		}
		r := l
		r.Context = fmt.Sprintf("Your verdict: %s. The Claude judge's: %s.", said(m), said(t))
		if l.Context != "" {
			r.Context += "\n\n" + l.Context
		}
		r.Label = "Judged before"
		if l.Label != "" {
			r.Label += "; then " + strings.ToLower(l.Label[:1]) + l.Label[1:]
		}
		out = append(out, r)
	}
	return out
}

// said writes a verdict for the page: its kind, and its note in brackets.
func said(v Verdict) string {
	k := strings.ReplaceAll(v.Kind, "_", " ")
	if v.Note != "" {
		return k + " (" + v.Note + ")"
	}
	return k
}

// AroundLabel names the context PageLines gives a line.
const AroundLabel = "Around it in the ad, the line marked >>"

// PageLines returns what the judging page shows of each drawn line, with
// the three lines before and after it in its ad as its context, as a
// line alone can be too little to judge by (the maintainer, 2026-12-11).
func PageLines(lines []Line, drawn []Drawn) []judgepage.Line {
	at := make(map[string]int, len(lines))
	for i, l := range lines {
		at[l.ID] = i
	}
	page := make([]judgepage.Line, len(drawn))
	for i, d := range drawn {
		page[i] = d.PageLine()
		if j, ok := at[d.ID]; ok {
			page[i].Context, page[i].Label = Around(lines, j, 3), AroundLabel
		}
	}
	return page
}
