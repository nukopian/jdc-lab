package sieve

import (
	"regexp"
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
	// ByApplyWording places a line under an applying heading worded as
	// what's required in the requirements: a heading the stages took for
	// applying can head them ("Still interested, does this sound like
	// you?") (roadmap 2026-0105).
	ByApplyWording = "under an applying heading, by its wording (2026-0105)"
	BySetting      = "the employer's setting or the job, under its heading (2026-0053)"
	ByEmployerJob  = "under the employer's heading, by its wording"
	ByEmployer     = "the employer's own text, under its heading (D8)"
	// ByItIsOrDoes places, under the employer's heading, what it is,
	// does, whom it serves or where it is: its setting, the summary
	// (roadmap 2026-0106).
	ByItIsOrDoes = "what the employer is or does, under its heading (2026-0106)"
	ByUnmapped   = "an unmapped heading, by its lines' wording (D6)"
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
// likewise; under an applying heading, a line worded as what's required
// the requirements (roadmap 2026-0105), and under it or a legal heading
// otherwise, boilerplate; under the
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
			case s.Kind == sections.Apply && w == sections.Requirements:
				// Only what's required, or desirable, in six kinds the
				// requirements: under an applying heading a duty's wording
				// is as often an instruction to applicants ("Provide two
				// professional references"), and an offer a referral
				// scheme's ("You will receive £250 for every candidate…").
				set(l, w, ByApplyWording)
			case s.Kind == sections.Apply, s.Kind == sections.Legal:
				set(l, chunk.Boilerplate, ByNoticeHead)
			case s.Kind == sections.Company && w != "":
				set(l, w, ByEmployerJob)
			case s.Kind == sections.Company && (bp.SettingLine(l.Text) || l.Kind == Job || grammars.Holds(grammars.CueSought, l.Text)):
				set(l, sections.Summary, BySetting)
			case s.Kind == sections.Company && itIsOrDoes(l.Text):
				set(l, sections.Summary, ByItIsOrDoes)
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

// pitchWords are the employer's pitch beyond the pitch cue's: what it
// prides itself on, is committed to or passionate about, strives for.
var pitchWords = regexp.MustCompile(`(?i)\b(pride|prides|proud|committed|commitment|passion|passionate|strive|strives|striving|ethos|dedicated|leading|leader|excellence|exciting|journey|thrive|successful|values|valued|friendly|deserve|deserves|trust|ftse)\b`)

// agencyOwn are an agency's words: its account of itself isn't the
// employer's setting.
var agencyOwn = regexp.MustCompile(`(?i)\b(agency|agencies|recruit\w*|candidates?|placements?|employment business)\b`)

// itIsOrDoes reports whether a line under the employer's heading says
// what it is, does, whom it serves or where it is, its setting, as
// KINDS.md has it, and not its pitch, its policy or an agency's account
// of itself (the maintainer, 2026-12-11, roadmap 2026-0106).
func itIsOrDoes(line string) bool {
	return grammars.Holds(grammars.CueItIsOrDoes, line) &&
		!grammars.Holds(grammars.CuePitch, line) && !grammars.Holds(grammars.CueInclusion, line) &&
		!grammars.Holds(grammars.CuePolicy, line) && !grammars.Holds(grammars.CueRecruiterItself, line) &&
		!grammars.Holds(grammars.CueApplying, line) && !pitchWords.MatchString(line) && !agencyOwn.MatchString(line) &&
		!aboutTheJob.MatchString(line)
}

// aboutTheJob are words of the job or the reader, not the employer's
// setting ("This Senior Policy Manager role will be based in…"), or of a
// legal notice ("a genuine occupational requirement").
var aboutTheJob = regexp.MustCompile(`(?i)\b(this|the)\s+([\w-]+\s+){0,5}(role|position|post|job|vacancy|opportunity)\b|\byou('ll|\s+will|\s+would)?\b|\boccupational requirement|\bequality act\b`)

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
		if l.Section == sections.Benefits && w == sections.Role {
			// An offer worded as a duty stays an offer, at the end as
			// in the middle (the wash-up before v0.13.0).
			if _, phrase, _ := wording.Of(l.Text); offerAsDuty(l.Text, phrase) {
				break
			}
		}
		l.Kind = w
		l.By += ", " + ByReplaced
		n++
	}
	return n
}
