package sieve

import (
	"strings"

	bp "github.com/nukopian/jdc-lab/internal/boilerplate"
	"github.com/nukopian/jdc-lab/internal/chunk"
	"github.com/nukopian/jdc-lab/internal/grammars"
	"github.com/nukopian/jdc-lab/internal/score"
	"github.com/nukopian/jdc-lab/internal/sections"
	"github.com/nukopian/jdc-lab/internal/wording"
)

// The rules of the order step.
const (
	ByOpening      = "the ad's opening, the summary (D6)"
	ByOpeningWord  = "the ad's opening, then its wording (D6)"
	ByDetailsProse = "prose under a details heading (2026-0070)"
	ByNoticeHead   = "an applying or legal heading (D8)"
	BySetting      = "the employer's setting or the job, under its heading (2026-0053)"
	ByEmployerJob  = "under the employer's heading, by its wording"
	ByEmployer     = "the employer's own text, under its heading (D8)"
	ByUnmapped     = "an unmapped heading, by its lines' wording (D6)"
	// ByReplaced is added to a line's rule when the order step places it
	// again: a line closing a section, a heading's kind given it, whose
	// opening says another kind.
	ByReplaced = "placed again, at its section's end, by its wording"
	// ByJobLine is a line of the job's facts among other words that no
	// step gave a kind: the summary.
	ByJobLine = "the job's, with no other kind, the summary"
)

// placeJobLines places in the summary each line the facts step found the
// job's (D4) that no later step gave a kind, when there's no classifier
// to place them. They're in the ad's opening,
// or under a heading no rule knows, and are its account of the job: the
// classifier, asked, put 87% of them (9,677 of 11,097) in the summary,
// and most of the rest it called boilerplate, which their facts rule out.
func placeJobLines(ls []Line) {
	for i := range ls {
		if ls[i].Kind == Job {
			set(&ls[i], sections.Summary, ByJobLine)
		}
	}
}

// unplaced says whether no step has given a line its kind yet: it's
// uncategorised and no step said whose it isn't, or the job's without a
// kind.
func unplaced(l Line) bool {
	return l.Kind == Uncategorised && l.By == "" || l.Kind == Job
}

// wordingKind returns the job's kind, in six, that a line's opening gives
// (internal/wording), or "".
func wordingKind(text string) sections.Kind {
	if k, _, ok := wording.Of(text); ok && jobKinds[k] {
		return sections.Kind(score.Six(string(k)))
	}
	return ""
}

// placeByOrder places, section by section, the lines no earlier step
// did (D6): the ad's opening, before any heading, is the summary until a
// list begins, but for a line whose opening gives another kind, placed
// so at once, and a line of the job's facts, which waits for the
// classifier, as an ad with
// no headings sets its terms and perks out after its summary; prose under a details heading
// likewise; under an applying or legal heading, boilerplate; under the
// company's, a line worded as a kind that kind, its setting, a line of
// the job's facts or saying who's sought the summary (bp.SettingLine),
// its own prose, speaking of itself, boilerplate (D8), and anything else,
// a list's item or a line of terms under a heading the stages took for
// the company's, for the classifier; and under an unmapped heading, the kind most
// of its lines' openings give, if at least half of them give one. What's
// left waits for the classifier (D10).
//
// It also places again a line closing a section, given the heading's
// kind, whose opening says another ("We offer 25 days' holiday" closing
// the requirements): the run of such lines at the section's end. It
// returns how many lines it placed again.
func placeByOrder(ls []Line, ss []sections.Section) (replaced int) {
	at := 0
	for i, s := range ss {
		n := linesOf(ls[at:], i)
		sec := ls[at : at+n]
		at += n
		opening := i == 0 && s.Heading == ""
		listed := false // a list has begun in the opening: its summary has ended (D6)
		var majority sections.Kind
		if s.Kind == sections.Unmapped && s.Heading != "" {
			majority = mostSaid(sec)
		}
		for j := range sec {
			l := &sec[j]
			if !unplaced(*l) {
				continue
			}
			w := wordingKind(l.Text)
			if opening && l.item {
				listed = true
			}
			switch {
			case opening && w != "":
				set(l, w, ByOpeningWord)
			case opening && !listed && l.Kind != Job:
				set(l, sections.Summary, ByOpening)
			case opening:
			case !l.headed:
			case s.Kind == sections.Details && w != "":
				set(l, w, ByDetailsProse)
			case s.Kind == sections.Details:
				set(l, sections.Summary, ByDetailsProse)
			case s.Kind == sections.Apply, s.Kind == sections.Legal:
				set(l, chunk.Boilerplate, ByNoticeHead)
			case s.Kind == sections.Company && w != "":
				set(l, w, ByEmployerJob)
			case s.Kind == sections.Company && (bp.SettingLine(l.Text) || l.Kind == Job || grammars.Holds(grammars.CueSought, l.Text)):
				set(l, sections.Summary, BySetting)
			case s.Kind == sections.Company && !l.item && len(strings.Fields(l.Text)) >= chunk.MinProseWords && grammars.Holds(grammars.CueSpeaksOfItself, l.Text):
				set(l, chunk.Boilerplate, ByEmployer)
			case majority != "" && w != "":
				set(l, w, ByUnmapped)
			case majority != "":
				set(l, majority, ByUnmapped)
			}
		}
		replaced += placeAgain(sec)
	}
	return replaced
}

// set gives a line its kind, adding rule to whatever placed it before.
func set(l *Line, kind sections.Kind, rule string) {
	l.Kind = kind
	if l.By == "" {
		l.By = rule
	} else {
		l.By += ", " + rule
	}
}

// mostSaid returns the kind most of a section's unplaced lines' openings
// give, if at least half of them give one and it's the commonest, or "".
func mostSaid(sec []Line) sections.Kind {
	counts := map[sections.Kind]int{}
	n := 0
	for _, l := range sec {
		if !unplaced(l) {
			continue
		}
		n++
		if w := wordingKind(l.Text); w != "" {
			counts[w]++
		}
	}
	best, most := sections.Kind(""), 0
	for k, c := range counts {
		if c > most || c == most && k < best {
			best, most = k, c
		}
	}
	if n == 0 || 2*most < n {
		return ""
	}
	return best
}

// placeAgain places again, by its opening, each line of the run closing
// a section whose heading gave it a kind its opening contradicts, past
// any line the heading didn't place, and returns how many.
func placeAgain(sec []Line) int {
	n := 0
	for j := len(sec) - 1; j >= 0; j-- {
		l := &sec[j]
		if l.By != ByHeading && l.By != ByRoleHeading {
			continue // the footer and the like, placed by what they say: step past
		}
		w := wordingKind(l.Text)
		if w == "" || w == l.Kind {
			break
		}
		l.Kind = w
		l.By += ", " + ByReplaced
		n++
	}
	return n
}
