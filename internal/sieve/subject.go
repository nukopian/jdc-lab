package sieve

import (
	"regexp"
	"slices"
	"strings"
	"unicode"

	bp "github.com/nukopian/jdc-lab/internal/boilerplate"
	"github.com/nukopian/jdc-lab/internal/chunk"
	"github.com/nukopian/jdc-lab/internal/clean"
	"github.com/nukopian/jdc-lab/internal/grammars"
	"github.com/nukopian/jdc-lab/internal/sections"
	"github.com/nukopian/jdc-lab/internal/wording"
)

// The rules of the subject step, by what a line of the recruiter's is.
const (
	ByApplying = "the recruiter's: applying"
	ByNotice   = "the recruiter's: a notice"
	ByPitch    = "the client's: its pitch"
	// ByJobRef places a job's reference, in a short line or one asking
	// for it to be quoted, in the boilerplate, wherever it is.
	ByJobRef = "the recruiter's: a job's reference"
	// ByJobCode places a job board's code on a line of its own
	// ("INDPSAL", "#LI-KC1") (roadmap 2026-0042, D2).
	ByJobCode = "the recruiter's: a job board's code"
	// ByWhoSuits places a line saying who'd suit, then calling them to
	// apply, in the requirements (D13).
	ByWhoSuits = "who'd suit, then a call to apply (D13)"
)

// placeBySubject places a line opening by saying who'd suit the job, a
// call to apply after it or not, in the requirements (D13), under an
// applying heading too (roadmap 2026-0105); and leaves a
// line that's the recruiter's or the client's, not the job's (D12): applying, by its opening (internal/wording) or a
// call to apply within it, though it says who's sought first ("If
// you're an experienced welder…, please apply"); a notice, by its opening,
// or within it, an agency's notice of itself or a notice to applicants
// (the grammars' notice cue), or in prose a statement of policy (the grammars' policy cue); a line
// the facts step found the recruiter's (ByRecruiter); and in prose the
// employer's pitch (see employersPitch). They're
// boilerplate, as surely as their words say (D8). It comes after the
// facts and the header, before the headings, and takes the lines no step
// placed and the job's lines the facts step left without a kind, as a
// line about applying can name a salary.
func placeBySubject(l *Line, title string) {
	if l.Kind == Uncategorised && l.By == ByRecruiter {
		l.Kind = chunk.Boilerplate
		return
	}
	if jobRef(l) {
		// Its facts kept, as a line of terms can carry the reference.
		l.Kind, l.By = chunk.Boilerplate, ByJobRef
		return
	}
	// Figures alone in a list are an item of it ("2391", a qualification),
	// a code only as a paragraph of their own (the wash-up of 2026-12-10).
	if l.Kind == Uncategorised && l.By == "" && clean.JobCode(l.Text) && !(l.item && figures.MatchString(l.Text)) {
		l.Kind, l.By = chunk.Boilerplate, ByJobCode
		return
	}
	if !(l.Kind == Uncategorised && l.By == "" || l.Kind == Job) {
		return
	}
	if grammars.Holds(grammars.CueWhoSuits, l.Text) && !grammars.Holds(grammars.CueInterested, l.Text) && !introducesWelcomed(l.Text) && !rewardingPlace.MatchString(l.Text) &&
		(l.Section != sections.Apply || specificSuit(l.Text, title)) {
		l.Kind = sections.Requirements // its facts kept: "a permanent role in Croydon"
		if l.By == "" {
			l.By = ByWhoSuits
		} else {
			l.By += ", " + ByWhoSuits
		}
		return
	}
	by := ""
	if kind, _, ok := wording.Of(l.Text); ok {
		switch kind {
		case sections.Apply:
			by = ByApplying
		case sections.Legal:
			by = ByNotice
		}
	}
	prose := !l.item && len(strings.Fields(l.Text)) >= chunk.MinProseWords
	switch {
	case by != "":
	case grammars.Holds(grammars.CueApplying, l.Text):
		by = ByApplying
	case grammars.Holds(grammars.CueNotice, l.Text),
		prose && grammars.Holds(grammars.CuePolicy, l.Text),
		prose && grammars.Holds(grammars.CueInclusion, l.Text) && employerSpeaks(l.Text) && !grammars.Holds(grammars.CueSought, l.Text) && !desirable(l.Text) && !setting.MatchString(l.Text),
		grammars.Holds(grammars.CueRecruiterItself, l.Text) && !grammars.Holds(grammars.CueSought, l.Text):
		// A recruiter saying what it is, unless the line says who's
		// sought too: an agency's own job, or the job's summary.
		by = ByNotice
	case prose && employersPitch(l.Text):
		by = ByPitch
	default:
		return
	}
	l.Kind, l.By, l.Facts = chunk.Boilerplate, by, nil
}

// figures matches a line of figures alone.
var figures = regexp.MustCompile(`^[0-9]+$`)

// employersPitch reports whether a line of prose is the client's account
// of itself (D12): speaking of itself, in words of pride, awards,
// history, values or standing (the grammars' pitch cue); not its setting, what it is
// and whom it serves (boilerplate.SettingLine, roadmap 2026-0053), which
// is the summary; nor a line saying who's sought (the grammars' sought cue), which is
// the job's; nor a perk, worded as one or offered to the reader.
func employersPitch(line string) bool {
	if !grammars.Holds(grammars.CueSpeaksOfItself, line) || !grammars.Holds(grammars.CuePitch, line) || bp.SettingLine(line) || grammars.Holds(grammars.CueSought, line) || grammars.Holds(grammars.CueOffered, line) {
		return false
	}
	kind, _, ok := wording.Of(line)
	return !ok || kind != sections.Benefits
}

// jobRefWords is the most words a line naming a job's reference may have
// and still be only that, the reference and the recruiter's code or
// contact beside it.
const jobRefWords = 15

// jobRef reports whether a line no step but the facts placed is a job's
// reference ("JOB REF - 5464", "Vacancy Reference: 62471 AB"): short, or
// asking for it to be quoted ("please contact…, quoting job reference
// 54183"). The recruiter's, not the job's, whatever its heading.
func jobRef(l *Line) bool {
	open := l.Kind == Uncategorised && l.By == "" || l.Kind == Job || l.Kind == sections.Details && l.By != ByPlace
	if !open || !grammars.Holds(grammars.CueJobRef, l.Text) {
		return false
	}
	return len(strings.Fields(l.Text)) <= jobRefWords || grammars.Holds(grammars.CueQuoteRef, l.Text)
}

// employerSpeaks reports whether the employer speaks of itself in a line,
// so that an inclusion statement is its own, not a requirement of the
// candidate's ("Commitment to and knowledge of advancing equality,
// diversity and inclusion") nor a task (roadmap 2026-0085, D1).
func employerSpeaks(line string) bool {
	return grammars.Holds(grammars.CueSpeaksOfItself, line) || employerCommitted.MatchString(line)
}

// setting marks a line about those the job serves, a school's pupils, a
// home's residents: an inclusive learning environment is the setting,
// not the employer's inclusion statement (roadmap 2026-0085, D1).
var setting = regexp.MustCompile(`(?i)\b(?:pupils?|students?|children|learners?|learning|education|classrooms?|residents|patients|young people|service users)\b`)

var employerCommitted = regexp.MustCompile(`(?i)\b(?:is|are) (?:actively |deeply |fully )?committed to\b|\b(?:is|are) central to\b`)

// rewardingPlace matches an employer's closing invitation, who'd suit only
// in form: "If you are looking to work with an organisation that provides
// the quality of care…, [Employer] is a rewarding and empowering place to
// be" is its pitch, not who'd suit the job (the maintainer, 2026-12-10).
var rewardingPlace = regexp.MustCompile(`(?i)\bis a rewarding(?: and \w+)? place to (?:be|work)\b`)

// specific names what would suit the job: experience, a qualification, a
// licence or years of work.
var specific = regexp.MustCompile(`(?i)\b(experienced|qualified|experience\s+(in|of|with|as)|background\s+in|licen[cs]e[ds]?|degree|certified|accredited|chartered|registered|\d+\+?\s+years?)\b`)

// specificSuit reports whether a line saying who'd suit names something
// specific, or the job's title: under an applying heading, "If you're
// passionate about making a difference…, we'd love to hear from you"
// is a call to apply, "If you are a qualified electrician looking for…"
// who'd suit (the maintainer, 2026-12-11, roadmap 2026-0105, D3).
func specificSuit(text, title string) bool {
	if specific.MatchString(text) {
		return true
	}
	notLetter := func(r rune) bool { return !unicode.IsLetter(r) }
	words := strings.FieldsFunc(strings.ToLower(text), notLetter)
	for _, w := range strings.FieldsFunc(strings.ToLower(title), notLetter) {
		if len(w) > 3 && slices.Contains(words, w) {
			return true
		}
	}
	return false
}
