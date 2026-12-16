// Package sieve places an ad's lines in chunks (roadmap 2026-0079): it
// takes out first what's surely the job's, the facts, the header block
// and the lines under known headings, reads the rest in order, and leaves
// what's left as boilerplate where that's sure, and uncategorised
// otherwise. It takes an ad's sections from the stages before
// (chunk.SectionsOf), and gives its chunks as internal/chunk holds them.
// It replaced the chunker, the lab's first way of placing lines, retired
// by roadmap 2026-0111.
//
// Its steps so far:
//
//  1. Facts (D4): a line stating a fact of the job is the job's, details
//     if it's only facts (see facts.go).
//  2. The header block (D7): a line atop the ad only of places is the
//     job's location, and the title again is left out (see header.go).
//  3. What a line says, whatever its heading: a statement of
//     safeguarding a requirement (D15), pay above the job's rate a
//     benefit (D16) (see kinds.go).
//  4. Who a line is about (D12): the recruiter's, applying and notices,
//     and the client's, its pitch, are boilerplate (see subject.go).
//  5. Known headings: a line under a heading of a job's kind takes it, in
//     six kinds, or, under a summary heading, the kind its wording gives
//     (see headings.go).
//  6. Order (D6): the opening is the summary, the company's and the
//     notices' headings' lines are placed, an unmapped heading's by its
//     lines' openings, and a line closing a section that isn't of its
//     kind is placed again (see order.go).
//  7. With Options.Classify, the classifier places the lines no step
//     placed and the job's lines no step gave a kind; without it, those
//     job's lines are the summary (see placeJobLines).
//
// Every other line is uncategorised, in one chunk, left out and counted
// as what's left to place.
package sieve

import (
	"fmt"
	"iter"
	"regexp"
	"slices"
	"strings"

	"github.com/nukopian/jdc-lab/internal/ads"
	"github.com/nukopian/jdc-lab/internal/chunk"
	"github.com/nukopian/jdc-lab/internal/clean"
	"github.com/nukopian/jdc-lab/internal/facts"
	"github.com/nukopian/jdc-lab/internal/headings"
	"github.com/nukopian/jdc-lab/internal/score"
	"github.com/nukopian/jdc-lab/internal/sections"
	"github.com/nukopian/jdc-lab/internal/sentences"
)

// The kinds the sieve gives beyond the sections' own.
const (
	// Uncategorised is the kind of a line no step of the sieve could place.
	Uncategorised sections.Kind = "uncategorised"
	// Job is the kind of a line surely the job's, whose kind no step has
	// given yet: a sentence stating a term of the job among other words.
	// It's held between the steps; those no step places are the summary
	// (see placeJobLines).
	Job sections.Kind = "job"
)

// A Line is one line of text of an ad, in the ad's order: each text part
// of each section, with the kind the sieve gave it and the rule that did.
type Line struct {
	Text    string        `json:"text"`
	Heading string        `json:"heading,omitempty"`
	Section sections.Kind `json:"section"` // the section's kind, as the shared stages divided it
	Kind    sections.Kind `json:"kind"`
	// By names the rule that placed the line, or for an uncategorised
	// line, the one that said whose it isn't.
	By string `json:"by,omitempty"`
	// Sentence is the line's place among its paragraph's sentences, from
	// 1, where it's a sentence taken out of its paragraph
	// (Options.Sentences, D14), or 0 where it's the paragraph, or what's
	// left of it.
	Sentence int `json:"sentence,omitempty"`
	// Facts are the job's facts read in the line.
	Facts  []facts.Fact `json:"-"`
	item   bool
	headed bool // its section has a heading
	// pastList is true for a line that isn't a list's item and comes
	// after the last item of its section's list: a recruiter's sign-off
	// runs on there, with no heading between, which the heading doesn't
	// place (see pastLists).
	pastList bool
	piece    bool // a piece of a strapline, a line of its own (roadmap 2026-0089)
	// afterTitle is true for what followed the ad's title in its block,
	// the headings stage having split the title off.
	afterTitle bool
	// strapline is true for a line of pieces between bars that had label
	// symbols among them, or was all in bold, split wherever it is
	// (roadmap 2026-0027, D1; 2026-0042).
	strapline bool
	part      int // the paragraph it is or was split from, by its place in the ad's lines of text
	sec       int // its section, by its place in the ad's sections
}

// Part returns the place of the paragraph a line is or was split from,
// among an ad's lines of text, from 0, whether or not the sieve split
// them.
func (l Line) Part() int { return l.part }

// Item reports whether a line is a list's item, not prose: roadmap
// 2026-0097 asks the classifier's second opinion of prose alone.
func (l Line) Item() bool { return l.item }

// Options say how the sieve places an ad's lines; its functions are
// Options{}'s.
type Options struct {
	// Sentences takes out of a job's paragraph of more than one sentence
	// any sentence that's the recruiter's or the client's by itself, as
	// boilerplate, the rest keeping the paragraph's kind; a paragraph
	// placed boilerplate stays whole (D14, as amended: placed sentence by
	// sentence, a boilerplate paragraph's sentences lost the cue that
	// marked it, and came out the job's).
	Sentences bool
	// Classify, if set, places the lines no step placed, and the job's
	// lines no step gave a kind, each read with its heading: it returns
	// for each the six kinds, the likeliest first (roadmap 2026-0040's
	// classifier, as classifier.Classifier.Ranked gives them).
	Classify func(headings, texts []string) ([][]string, error)
	// Learned, if set, places a line under a heading the sieve has
	// learned from the classifier's labels, kept in review, before the
	// classifier is asked: each heading's key and its kind (roadmap
	// 2026-0081, see learn.go and LoadLearned).
	Learned map[string]sections.Kind
	// Places are the places the sieve knows; nil, those chunk.UsePlaces
	// set, as the lab's programs have them.
	Places chunk.Places
}

// places are the places the sieve knows, as o has them.
func (o Options) places() chunk.Places {
	if o.Places == nil {
		return chunk.UsedPlaces()
	}
	return o.Places
}

// ByClassifier is the rule of a line the classifier placed.
const ByClassifier = "the classifier (2026-0040)"

// OfAd returns an ad's chunks, from its HTML, as the sieve places them.
func OfAd(a ads.Ad) chunk.Ad {
	c, _ := Options{}.OfAd(a) // with no classifier, it can't fail
	return c
}

// OfAd returns an ad's chunks, from its HTML, as the sieve places them
// with o; only its classifier can fail.
func (o Options) OfAd(a ads.Ad) (chunk.Ad, error) {
	return o.AdOf(a.ID, a.Title, chunk.SectionsOf(a))
}

// AdOf returns an ad's chunks from its sections, as the sieve places
// them, with its title first and its totals.
func AdOf(id, title string, ss []sections.Section) chunk.Ad {
	c, _ := Options{}.AdOf(id, title, ss)
	return c
}

// AdOf returns an ad's chunks from its sections, as the sieve places
// them with o.
func (o Options) AdOf(id, title string, ss []sections.Section) (chunk.Ad, error) {
	cs, err := o.Of(ss, title)
	if err != nil {
		return chunk.Ad{}, err
	}
	return chunk.Titled(id, title, ss, cs), nil
}

// Lines returns an ad's lines of text, from its sections and its title,
// each with the kind the sieve gave it, in the ad's order.
func Lines(ss []sections.Section, title string) []Line {
	ls, _ := Options{}.Lines(ss, title)
	return ls
}

// Lines returns an ad's lines as the sieve places them with o: with
// Sentences, a job paragraph's boilerplate sentences as lines of their
// own (see takeOut); with Classify, what no step placed placed by it.
func (o Options) Lines(ss []sections.Section, title string) ([]Line, error) {
	lss, err := o.ManyLines([]Sectioned{{Title: title, Sections: ss}})
	if err != nil {
		return nil, err
	}
	return lss[0], nil
}

// A Sectioned is an ad's title and its sections, as chunk.SectionsOf
// gives them: what the sieve places.
type Sectioned struct {
	Title    string
	Sections []sections.Section
}

// ManyLines returns the lines of many ads, as Lines places each, but asks
// Classify of all their lines left at once, so that it can batch them
// well: an ad has a few, and the classifier is quickest given many,
// sorted by length (classifier.Classifier.Logits).
func (o Options) ManyLines(as []Sectioned) ([][]Line, error) {
	lss := make([][]Line, len(as))
	for i, a := range as {
		lss[i] = placed(a.Sections, a.Title, o.places())
		if o.Learned != nil {
			for j := range lss[i] {
				placeByLearned(&lss[i][j], o.Learned)
			}
		}
	}
	if o.Classify != nil {
		if err := classify(lss, o.Classify); err != nil {
			return nil, err
		}
	}
	for i := range lss {
		if o.Classify == nil {
			placeJobLines(lss[i])
		}
		if o.Sentences {
			lss[i] = takeOut(lss[i], as[i].Title)
		}
	}
	return lss, nil
}

// placed returns an ad's lines as the sieve's steps place them, before
// the classifier, knowing places.
func placed(ss []sections.Section, title string, places chunk.Places) []Line {
	var ls []Line
	part := 0
	for si, s := range ss {
		for _, p := range s.Parts {
			if p.Role != headings.Text {
				continue
			}
			ls = append(ls, Line{Text: p.Text, Heading: s.Heading, Section: s.Kind, Kind: Uncategorised, item: p.Item, headed: s.Heading != "", part: part, sec: si, afterTitle: p.AfterTitle, strapline: p.Strapline})
			part++
		}
	}
	ls = splitStraplines(ls, title, places)
	pastLists(ls)
	top, header := atTop(ss, part), atHeader(ss)
	for i := range ls {
		if ls[i].piece && ls[i].By != "" {
			continue // placed as a strapline's piece, its facts read (roadmap 2026-0089)
		}
		placeByFacts(&ls[i], top[ls[i].part])
		if header[ls[i].part] {
			placeByHeader(&ls[i], title, places)
		}
		placeByWhatItSays(&ls[i], title)
		placeBySubject(&ls[i], title)
		placeByHeading(&ls[i], ls[i].headed && !ls[i].pastList)
	}
	placeByOrder(ls, ss)
	return ls
}

// classify places with f the lines no step placed, and the job's lines
// no step gave a kind, whose facts keep them from the boilerplate (D4):
// such a line takes the likeliest kind that isn't. On the test lines it
// places them better than placeJobLines does, 81% to 79% of all six
// kinds, as it finds a line of pay terms the details. It asks f of every
// ad's lines in one call.
func classify(lss [][]Line, f func(headings, texts []string) ([][]string, error)) error {
	var hs, ts []string
	var which []*Line
	for i := range lss {
		for j := range lss[i] {
			if l := &lss[i][j]; l.Kind == Uncategorised || l.Kind == Job {
				which = append(which, l)
				hs = append(hs, l.Heading)
				ts = append(ts, l.Text)
			}
		}
	}
	if len(which) == 0 {
		return nil
	}
	ranked, err := f(hs, ts)
	if err != nil {
		return err
	}
	if len(ranked) != len(which) {
		return fmt.Errorf("sieve: the classifier ranked %d lines of %d", len(ranked), len(which))
	}
	for n, r := range ranked {
		if len(r) < 2 {
			return fmt.Errorf("sieve: the classifier ranked %d kinds for line %d, want them all", len(r), n)
		}
	}
	for n, l := range which {
		k := sections.Kind(ranked[n][0])
		if l.Kind == Job && k == chunk.Boilerplate {
			k = sections.Kind(ranked[n][1])
		}
		set(l, k, ByClassifier)
	}
	return nil
}

// atTop says, for each of an ad's n lines, whether it's near the ad's
// top: in its first three tenths, or before its first heading.
func atTop(ss []sections.Section, n int) []bool {
	top := make([]bool, 0, n)
	for i, s := range ss {
		for _, p := range s.Parts {
			if p.Role == headings.Text {
				at := len(top)
				top = append(top, 10*at < 3*n || i == 0 && s.Heading == "")
			}
		}
	}
	return top
}

// Of places an ad's sections' lines in chunks, in this order: what's
// embedded, the summary, role, requirements and benefits; then the
// details, the lines only of facts, with the ad's fields, the places atop
// it as its location, and the job's facts listed; then what's left out,
// the boilerplate, the title again, and the uncategorised, with the
// sections' headings no lines of theirs took.
func Of(ss []sections.Section, title string) []chunk.Chunk {
	cs, _ := Options{}.Of(ss, title)
	return cs
}

// Of places an ad's sections' lines in chunks as the sieve does with o: a
// paragraph's sentences of one kind, one after another, joined again;
// statements of safeguarding and the right to work at the end of their
// kind's chunk (see goesLast).
func (o Options) Of(ss []sections.Section, title string) ([]chunk.Chunk, error) {
	ls, err := o.Lines(ss, title)
	if err != nil {
		return nil, err
	}
	return chunksOf(ss, ls, o.Learned), nil
}

// ManyAds returns many ads' chunks, each with its title first and its
// totals, as AdOf gives one, the classifier asked of all their lines
// left at once (see ManyLines). ids are the ads' IDs, in as's order.
func (o Options) ManyAds(ids []string, as []Sectioned) ([]chunk.Ad, error) {
	lss, err := o.ManyLines(as)
	if err != nil {
		return nil, err
	}
	out := make([]chunk.Ad, len(as))
	for i, a := range as {
		out[i] = chunk.Titled(ids[i], a.Title, a.Sections, chunksOf(a.Sections, lss[i], o.Learned))
	}
	return out, nil
}

// BlockSize is how many ads Blocks places at once: enough for the
// classifier to batch their lines well, few enough to hold.
const BlockSize = 2000

// Blocks yields the chunks of n ads, in order, as ManyAds places them,
// BlockSize at a time; at gives the i'th ad's ID and sections, asked for
// only as its block is reached, so a caller needn't hold every ad's
// sections at once. If the classifier fails, Blocks yields its error and
// stops.
func (o Options) Blocks(n int, at func(i int) (string, Sectioned)) iter.Seq2[chunk.Ad, error] {
	return func(yield func(chunk.Ad, error) bool) {
		for start := 0; start < n; start += BlockSize {
			end := min(start+BlockSize, n)
			ids := make([]string, end-start)
			ss := make([]Sectioned, end-start)
			for i := start; i < end; i++ {
				ids[i-start], ss[i-start] = at(i)
			}
			cs, err := o.ManyAds(ids, ss)
			if err != nil {
				yield(chunk.Ad{}, err)
				return
			}
			for _, c := range cs {
				if !yield(c, nil) {
					return
				}
			}
		}
	}
}

// chunksOf places an ad's sections' lines, ls as Lines gives them, in
// chunks (see Of).
func chunksOf(ss []sections.Section, ls []Line, learned map[string]sections.Kind) []chunk.Chunk {
	byKind := map[sections.Kind][]entry{}
	last := map[sections.Kind][]entry{} // what goes after the rest of its kind (see goesLast)
	var fs []facts.Fact
	var fields []chunk.Field
	at := 0 // the first of ls not yet taken
	for si, s := range ss {
		work := false // the section's heading names the work, its role lines the responsibilities
		if s.Heading != "" {
			// A heading goes over its lines, in the chunk its kind gave
			// them (see headingKind); or, if none took it, with the
			// uncategorised.
			k := headingKind(s, ls[at:at+linesOf(ls[at:], si)])
			// A heading that only names its chunk's kind ("Job
			// Responsibilities:" over the role) needn't be said again in
			// its text (chunk.Standard); it's kept unsaid, as it marks
			// where the responsibilities or the desirable begin (see
			// subheaded).
			e := entry{text: s.Heading, heading: true, sub: subKind(k, s.Kind)}
			if k != Uncategorised && (chunk.Standard(s) || onlyNamesKind(s, k, learned) || aboutAdvertiser(s.Heading)) {
				e.advertiser = aboutAdvertiser(s.Heading)
				e.text = ""
				// One that names the work ("Your Day-to-Day", "Duties
				// will include:") heads the responsibilities, prose or
				// list (roadmap 2026-0091, from idea 2026-0095).
				if k == sections.Role && namesWork(s) {
					work, e.sub = true, true
				}
			}
			byKind[k] = append(byKind[k], e)
		}
		for _, p := range s.Parts {
			switch {
			case p.Role == headings.Field:
				fields = append(fields, chunk.Field{Label: p.Key, Value: p.Value})
				// Its facts too, as the details list them: a salary
				// written as a field is pay still; and a field of pay is
				// the benefits as well, embedded, as a line of pay is
				// (roadmap 2026-0088).
				ffs := chunk.FieldFacts(s.Kind, p.Text)
				fs = append(fs, ffs...)
				if hasPay(ffs) {
					t := p.Text
					if p.Item {
						t = "- " + t
					}
					byKind[sections.Benefits] = append(byKind[sections.Benefits], entry{text: t})
				}
			case p.Role == headings.Text:
				// The paragraph's lines: one, or a line for each sentence,
				// those of one kind in a row joined again.
				part, prev, prevLast := ls[at].part, sections.Kind(""), false
				for ; at < len(ls) && ls[at].part == part; at++ {
					l := ls[at]
					to := byKind
					if goesLast(l) {
						to = last
					}
					switch {
					case l.By == ByPlace:
						fields = append(fields, chunk.Field{Label: "location", Value: l.Text})
					case l.Kind == prev && l.Sentence > 1 && !l.piece && goesLast(l) == prevLast:
						n := len(to[l.Kind]) - 1
						to[l.Kind][n].text += " " + l.Text
					default:
						to[l.Kind] = append(to[l.Kind], entry{text: text(l), line: l.Text, item: l.item, sub: subKind(l.Kind, l.Section) || work && l.Kind == sections.Role})
					}
					fs = append(fs, l.Facts...)
					prev, prevLast = l.Kind, goesLast(l)
				}
			default:
				byKind[Uncategorised] = append(byKind[Uncategorised], entry{text: p.Text})
			}
		}
	}
	// Moves between chunks, only once every line is placed, in an order a
	// second pass leaves unchanged (the wash-up of 2026-12-10): the
	// advertiser's own lines out (2026-0103); other kinds out of the role
	// and summary (2026-0099, 2026-0104); training to the benefits; the
	// role's prose found in the summary (2026-0098); a "Benefits:" line out
	// of the summary; and the summary found in the role (2026-0100).
	advertisersOwnLines(byKind)
	othersFromRoleAndSummary(byKind) // first: a line of another kind in a role of a list alone would keep rolesProseFromSummary from it
	trainingFromRole(byKind)         // first, for the same reason
	rolesProseFromSummary(byKind)
	benefitsFromSummary(byKind) // after: its line may be the summary's first, which rolesProseFromSummary never moves
	opened := summaryFromRole(byKind)
	texts := map[sections.Kind][]string{}
	for k, es := range byKind {
		switch k {
		case sections.Role:
			if listFirst(es) || opened && allSub(es) {
				// "Responsibilities" over a role that opens with a list,
				// what follows staying after it as a closer, or one all of
				// the responsibilities' part, as when its opening went to
				// make the summary (the maintainer, 2026-12-10; roadmap
				// 2026-0100).
				texts[k] = append([]string{"Responsibilities"}, plain(es)...)
			} else {
				texts[k] = subheaded(es, "Responsibilities", false)
			}
		case sections.Requirements:
			texts[k] = nakedEssential(subheaded(essential(es), "Desirable", true))
		default:
			texts[k] = plain(es)
		}
	}
	for k, es := range last {
		if k == sections.Requirements {
			// The right to work, and safeguarding, are the requirements'
			// last paragraph, prose (roadmap 2026-0080, D3).
			var ps []string
			for _, e := range es {
				ps = append(ps, strings.TrimPrefix(e.text, "- "))
			}
			texts[k] = append(texts[k], strings.Join(ps, " "))
			continue
		}
		texts[k] = append(texts[k], plain(es)...)
	}
	for i := range fs {
		fs[i].From = 0
	}
	saidOnce(texts)
	var cs []chunk.Chunk
	for _, k := range []sections.Kind{sections.Summary, sections.Role, sections.Requirements, sections.Benefits} {
		if ls := texts[k]; len(ls) > 0 {
			ls = spaced(ls)
			cs = append(cs, made(k, chunk.Embed, "the sieve, each line by its step's rule (cmd/lines gives them)", ls, nil))
		}
	}
	// The details list the lines' and fields' facts, and those read from
	// the whole ad: remote or hybrid, the checks, bare on-target pay
	// (chunk.Listed, roadmap 2026-0119).
	listed := chunk.Listed(ss, jobsFacts(fs))
	if d := texts[sections.Details]; len(d) > 0 || len(fields) > 0 || len(listed) > 0 {
		cs = append(cs, made(sections.Details, chunk.Metadata, "the sieve: lines only of the job's facts (D4); and, read from all the ad's sentences, remote or hybrid, the checks the job requires, and on-target pay with no currency sign", d, func(c *chunk.Chunk) {
			c.Fields, c.Facts = fields, listed
		}))
	}
	if b := texts[chunk.Boilerplate]; len(b) > 0 {
		cs = append(cs, made(chunk.Boilerplate, chunk.LeaveOut, "the sieve: the recruiter's and the client's, by what they say or under whose heading (D8, D12)", b, nil))
	}
	if t := texts[TitleAgain]; len(t) > 0 {
		cs = append(cs, made(TitleAgain, chunk.LeaveOut, "the sieve: the title again, atop the ad (D7)", t, nil))
	}
	if u := texts[Uncategorised]; len(u) > 0 {
		cs = append(cs, made(Uncategorised, chunk.LeaveOut, "the sieve: no step placed it", u, func(c *chunk.Chunk) { c.Unmapped = c.Tokens }))
	}
	return cs
}

// headingKind returns the chunk a section's heading goes in: the kind
// its heading gave a line; or the kind all its lines were given, by
// whatever rule, a learned heading's, a company's pitch as boilerplate,
// the classifier's; or, over fields alone, the details'; or, its lines
// placed apart, the uncategorised, as what's left to place.
func headingKind(s sections.Section, sec []Line) sections.Kind {
	six := sections.Kind(score.Six(string(s.Kind)))
	if slices.ContainsFunc(sec, func(l Line) bool { return l.Kind == six && strings.Contains(l.By, ByHeading) }) {
		return six
	}
	if len(sec) == 0 {
		if slices.ContainsFunc(s.Parts, func(p headings.Part) bool { return p.Role == headings.Field }) {
			return sections.Details
		}
		return Uncategorised
	}
	k := sec[0].Kind
	for _, l := range sec[1:] {
		if l.Kind != k {
			return Uncategorised
		}
	}
	if k == Job || k == TitleAgain {
		return Uncategorised
	}
	return k
}

// goesLast reports whether a line goes at the end of its kind's chunk:
// a statement of safeguarding (D15), a check to pass (roadmap 2026-0107)
// or the right to work (D17), which
// a search should find but which says less of the job than the rest of
// its section, so it weighs least in the chunk's vector (the
// maintainer's choice, on 2026-12-08).
func goesLast(l Line) bool {
	return strings.Contains(l.By, BySafeguarding) || strings.Contains(l.By, ByChecks) || strings.Contains(l.By, ByRightToWork)
}

// made returns a chunk of kind, its lines joined, and set as more says.
// An item that opens with its own number or letter shows it alone, not
// after the "- " of an item too: "1. Right to work", not "- 1. Right to
// work" (record 2026-0121).
func made(kind sections.Kind, use, by string, lines []string, more func(*chunk.Chunk)) chunk.Chunk {
	shown := make([]string, len(lines))
	for i, l := range lines {
		if rest, ok := strings.CutPrefix(l, "- "); ok && clean.Numbered(rest) {
			l = rest
		}
		shown[i] = l
	}
	t := strings.Join(shown, "\n")
	c := chunk.Chunk{Kind: kind, PlacedBy: by, Use: use, Text: t, Tokens: chunk.Tokens(t)}
	if more != nil {
		more(&c)
	}
	return c
}

// text returns a line as a chunk's line: a list's item as an entry.
func text(l Line) string {
	if l.item {
		return "- " + l.Text
	}
	return l.Text
}

// linesOf returns how many of ls, from its first, are of the section at
// sec.
func linesOf(ls []Line, sec int) int {
	n := 0
	for n < len(ls) && ls[n].sec == sec {
		n++
	}
	return n
}

// ByTakenOut is added to the rule of a sentence taken out of its
// paragraph.
const ByTakenOut = "a sentence taken out of a job's paragraph (D14)"

// takeOut takes out of each job's paragraph of more than one sentence the
// sentences that are the recruiter's or the client's by themselves, by
// the steps that say so of a paragraph (placeByWhatItSays, then
// placeBySubject), as lines of their own, boilerplate, after what's left
// of the paragraph, which keeps its kind; but not a sentence of the
// summary that's the employer's pitch, as the employer introducing itself
// there is the summary (judged so, 12 of 14). It runs after the
// classifier, so a paragraph the classifier placed is a job's like any
// other. A paragraph placed boilerplate, left without a kind (as without
// a classifier), or the title again stays whole, and so does one all of
// whose sentences are the recruiter's.
func takeOut(ls []Line, title string) []Line {
	out := make([]Line, 0, len(ls))
	for _, l := range ls {
		if l.Kind == chunk.Boilerplate || l.Kind == Uncategorised || l.Kind == TitleAgain || l.By == ByPlace {
			out = append(out, l)
			continue
		}
		ws := sentences.Split(l.Text)
		if len(ws) < 2 {
			out = append(out, l)
			continue
		}
		var keep []string
		var taken []Line
		for k, w := range ws {
			t := Line{Text: w, Heading: l.Heading, Section: l.Section, Kind: Uncategorised, item: l.item, headed: l.headed, pastList: l.pastList, part: l.part, sec: l.sec}
			placeByWhatItSays(&t, title)
			placeBySubject(&t, title)
			if t.Kind != chunk.Boilerplate || l.Kind == sections.Summary && t.By == ByPitch {
				keep = append(keep, w) // in the summary, the employer introducing itself is the summary
				continue
			}
			t.Sentence, t.By = k+1, t.By+", "+ByTakenOut
			taken = append(taken, t)
		}
		if len(taken) == 0 || len(keep) == 0 {
			out = append(out, l)
			continue
		}
		rest := l
		rest.Text = strings.Join(keep, " ")
		out = append(out, rest)
		out = append(out, taken...)
	}
	return out
}

// pastLists marks the lines past each section's list: prose, not items,
// after its last item. Under a known heading, a list is what the heading
// heads; the prose after it, at the section's end, is as often the
// recruiter's sign-off ("Please visit our website to view other
// positions…"), which the heading would otherwise place as its kind. A
// short line there is still the heading's ("Experience in a similar role
// required"), and so is every line under a details heading, whose terms
// and contacts are short.
func pastLists(ls []Line) {
	last := map[int]int{} // each section's last item, by its index in ls
	for i, l := range ls {
		if l.item {
			last[l.sec] = i
		}
	}
	for i := range ls {
		l := &ls[i]
		if j, ok := last[l.sec]; ok && i > j && !l.item && l.Section != sections.Details && len(strings.Fields(l.Text)) >= chunk.MinProseWords {
			l.pastList = true
		}
	}
}

// An entry is a heading or a line of a chunk being made: its text, as
// the chunk has it; the line's own, without the "- " of an item; whether
// it's a heading, or a list's item; and whether it's of the part the role
// or the requirements are subheaded for, the responsibilities or the
// desirable, by its section (see subKind).
type entry struct {
	text, line    string
	heading, item bool
	sub           bool
	advertiser    bool // a heading naming only the advertiser, left unsaid (roadmap 2026-0103)
}

// subKind reports whether what a section of kind sec gave a chunk of kind
// k is of its subheaded part: the responsibilities in the role, the
// desirable in the requirements (roadmap 2026-0080).
func subKind(k, sec sections.Kind) bool {
	return k == sections.Role && sec == sections.Responsibilities || k == sections.Requirements && sec == sections.Desirable
}

// plain returns entries' texts, but for the headings left unsaid.
func plain(es []entry) []string {
	var out []string
	for _, e := range es {
		if e.text != "" {
			out = append(out, e.text)
		}
	}
	return out
}

// listOnly reports whether every line entries say is an item of a list:
// a role that is its responsibilities alone, its heading, if any, left
// unsaid.
func listOnly(es []entry) bool {
	said := false
	for _, e := range es {
		if e.text == "" {
			continue
		}
		if e.heading || !e.item {
			return false
		}
		said = true
	}
	return said
}

// subheaded returns a role's or requirements' entries as their chunk's
// lines, the part after a clear boundary under the subheading head, in
// place of any heading it had (roadmap 2026-0080, D1 and D2): the role's
// prose, then its responsibilities, lines under their heading or a list
// after the prose; the essential requirements, then the desirable, lines
// under their heading or, with worded, those at the end that say so
// ("would be an advantage"). Where the part isn't all after the rest,
// either is empty, or the role has a list before its responsibilities,
// the boundary isn't clear, and the entries are as they were.
func subheaded(es []entry, head string, worded bool) []string {
	isSub := make([]bool, len(es))
	for i, e := range es {
		isSub[i] = e.sub
	}
	if worded {
		// The desirable by their words, working back from the end.
		for i := len(es) - 1; i >= 0 && !es[i].heading && desirable(es[i].line); i-- {
			isSub[i] = true
		}
	}
	// The boundary: the first entry of the part, a heading or a line.
	b := slices.Index(isSub, true)
	if b < 0 && !worded {
		// A list after the role's prose: the items that end it.
		b = len(es)
		for b > 0 && es[b-1].item {
			b--
		}
	}
	if b <= 0 || b >= len(es) {
		return plain(es)
	}
	before, after := es[:b], es[b:]
	if !worded && (!slices.ContainsFunc(before, func(e entry) bool { return !e.heading && !e.item && e.text != "" }) ||
		slices.ContainsFunc(before, func(e entry) bool { return e.item })) {
		return plain(es) // the role's part before isn't prose alone
	}
	if !slices.ContainsFunc(before, func(e entry) bool { return !e.heading && e.text != "" }) {
		return plain(es)
	}
	// A heading of the part itself heads all after it, prose too; its
	// boundary is the ad's, not a guess (roadmap 2026-0091).
	headed := es[b].heading && es[b].sub && !worded
	for _, e := range after {
		if !headed && !e.heading && !e.sub && !(e.item && !worded) && !(worded && desirable(e.line)) {
			return plain(es) // the part isn't all after the rest
		}
	}
	for len(after) > 0 && after[0].heading {
		after = after[1:] // the part's own heading, which head replaces
	}
	if len(after) == 0 {
		return plain(es)
	}
	if worded {
		before = essentialListed(before)
	}
	out := plain(before)
	if worded || len(out) == 0 || !endsColon(out[len(out)-1]) {
		// A line of the role's prose that introduces its responsibilities
		// ("The role of the Project Manager will involve:") heads them
		// itself (the maintainer, 2026-12-10).
		out = append(out, head)
	}
	for _, e := range after {
		if !(e.heading && e.sub) && e.text != "" {
			out = append(out, e.text)
		}
	}
	return out
}

// desirable reports whether a line says it's desirable, by the desirable
// phrases of the sections' headings ("would be an advantage", "ideally").
func desirable(line string) bool {
	if welcomesExperience(line) {
		return true // a welcome naming the experience it would welcome (roadmap 2026-0085, D2)
	}
	if line == "" {
		return false
	}
	if slices.Contains(sections.All(headings.Key(bareVerdict.ReplaceAllString(line, " "))), sections.Desirable) {
		return true
	}
	return desirableVerdict.MatchString(line) && !needed.MatchString(notNeeded.ReplaceAllString(line, " "))
}

// notNeeded finds a need denied, which makes a line no requirement:
// "Retail experience is a plus but not essential".
var notNeeded = regexp.MustCompile(`(?i)\b(?:not|isn't|aren't|none\s+(?:is|are))\s+(?:essential|required|a\s+must|necessary)\b`)

// bareVerdict finds the phrases of the desirable that headings.txt has
// for a heading, which ends with them ("Familiarisation of the following
// systems an advantage:"), and that a line has as a verdict only where
// desirableVerdict finds it.
var bareVerdict = regexp.MustCompile(`(?i)\b(?:an\s+asset|a\s+plus|an\s+advantage)\b`)

// needed finds a line marked as needed, a requirement whatever aside it
// has: "7 years' experience required (Inventor an advantage)".
var needed = regexp.MustCompile(`(?i)\b(?:required|essential|must)\b`)

// desirableVerdict finds "an asset", "a plus" or "an advantage" said of
// what a line names, as a verdict, after "is", "would be" or "as",
// closing the line, or before a "but": "Forklift licence an advantage",
// "Xero (a plus)", "CAD an advantage but training provided". Not
// where the words only come up: "maintain an asset register", "a plus
// attitude" (the wash-up of 2026-12-10).
var desirableVerdict = regexp.MustCompile(`(?i)\b(?:(?:is|are|be|as)\s+(?:also\s+|definitely\s+|always\s+)?(?:a\s+(?:real\s+|big\s+|huge\s+)?plus|an\s+(?:real\s+|added\s+)?(?:asset|advantage))\b|(?:a\s+plus|an\s+(?:asset|advantage))(?:\s*\)?\s*[.!]?\s*$|\s*[,;]?\s+(?:but|though|although)\b))`)

// jobsFacts returns fs with each fact listed once, the first time it comes:
// the same kind, text and values said twice in an ad ("Monday to Friday"
// atop it and under "Hours") is one fact of the job (the wash-up of
// 2026-12-10). The same text read otherwise, "£48,000" plain and then as
// a basic salary, is kept twice, for chunk.Listed to keep the fuller
// (roadmap 2026-0119).
// A sum that isn't the job's pay, a golden hello or a bonus on top, isn't
// one at all (roadmap 2026-0090).
func jobsFacts(fs []facts.Fact) []facts.Fact {
	seen := map[string]bool{}
	var out []facts.Fact
	for _, f := range fs {
		if facts.NotTheJobs(f) {
			continue
		}
		key := f.Text + "\x00" + chunk.FactKey(f)
		if !seen[key] {
			seen[key] = true
			out = append(out, f)
		}
	}
	return out
}

// essentialHeading reports whether an entry is a heading of the
// essential: "Essential criteria:", "Essential Experience & Skills".
func essentialHeading(e entry) bool {
	return e.heading && e.text != "" && strings.HasPrefix(headings.Key(e.text), "essential")
}

// essential returns the requirements' entries with each heading of the
// desirable said "Desirable" only ("Desirable Experience"), boundary or
// not (D2), and the heading that marks the essential ("Essential
// criteria:") made the standard "Essential": always, if it has no
// closing colon, and otherwise if and only if the chunk begins with
// prose (roadmap 2026-0080, D5).
func essential(es []entry) []entry {
	out := slices.Clone(es)
	for i, e := range out {
		if e.heading && e.sub && e.text != "" {
			out[i].text = "Desirable"
		}
	}
	first := slices.IndexFunc(out, func(e entry) bool { return e.text != "" })
	prose := first >= 0 && !out[first].heading && !out[first].item
	for i, e := range out {
		// A heading ending with a colon reads as prose introducing its
		// list ("Essential criteria:"), made "Essential" only after prose;
		// one without is a heading ("Essential Experience & Skills"),
		// made "Essential" wherever it is (D5, revised).
		colon := endsColon(e.text)
		if essentialHeading(e) && (prose || !colon) {
			out[i].text = "Essential"
		}
	}
	return out
}

// essentialListed returns the essential requirements, where the
// desirable follow them, with "Essential" over their list: the ad's own
// essential heading made so, whatever its punctuation, or, with none,
// "Essential" put before the list's first item, after any prose that
// opens them (roadmap 2026-0080, D5 revised again).
func essentialListed(es []entry) []entry {
	out := slices.Clone(es)
	found := false
	for i, e := range out {
		if essentialHeading(e) {
			out[i].text, found = "Essential", true
		}
		if e.text == "Essential" {
			found = true
		}
	}
	if found {
		return out
	}
	if i := slices.IndexFunc(out, func(e entry) bool { return e.item }); i >= 0 {
		out = slices.Insert(out, i, entry{text: "Essential", heading: true})
	}
	return out
}

// listFirst reports whether a role opens with a list, its first line
// an item, not a heading or prose.
func listFirst(es []entry) bool {
	for _, e := range es {
		if e.text == "" {
			continue
		}
		return e.item && !e.heading
	}
	return false
}
