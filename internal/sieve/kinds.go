package sieve

import (
	"slices"
	"strings"

	"github.com/nukopian/jdc-lab/internal/facts"
	"github.com/nukopian/jdc-lab/internal/grammars"
	"github.com/nukopian/jdc-lab/internal/sections"
)

// The rules of the step that places a line by what it says, whatever
// its heading.
const (
	BySafeguarding = "a statement of safeguarding, a requirement (D15)"
	ByEnhancedPay  = "pay above the job's rate, a benefit (D16)"
	ByRightToWork  = "the right to work needed, or sponsorship not offered, a requirement (D17)"
	BySponsorship  = "visa sponsorship offered, a benefit (D17)"
	ByDescribedPay = "pay described as a perk, a benefit (roadmap 2026-0087)"
)

// aboutRightToWork reports whether s may speak of the right to work or
// sponsorship, to ask the cues of it (D17): a cheap test first, as most
// lines don't.
func aboutRightToWork(s string) bool {
	l := strings.ToLower(s)
	for _, w := range []string{"right", "sponsor", "visa", "permit", "eligib", "permission", "entitle", "authori"} {
		if strings.Contains(l, w) {
			return true
		}
	}
	return false
}

// placeByWhatItSays places a line whose kind its words settle, wherever
// it is and whatever its heading: a statement of safeguarding, and the
// checks it brings, in the requirements (D15); pay above the job's rate,
// for overtime or unsocial hours, in the benefits (D16). It comes after
// the facts and the header, before the subject step, whose cues would
// take a safeguarding statement for a notice, and takes the lines no
// step placed, the job's lines the facts step left, the facts step's
// details, which enhanced pay isn't, and the facts step's recruiter's
// lines, as a safeguarding statement can name the agency. The right to
// work needed, or visa sponsorship not offered, is a requirement, and
// visa sponsorship offered a benefit (D17), in the same way.
func placeByWhatItSays(l *Line) {
	open := l.Kind == Uncategorised && (l.By == "" || l.By == ByRecruiter) ||
		l.Kind == Job || l.Kind == sections.Details && l.By != ByPlace
	switch {
	case !open:
	case grammars.Holds(grammars.CueSafeguarding, l.Text):
		set(l, sections.Requirements, BySafeguarding)
	case grammars.Holds(grammars.CueEnhancedPay, l.Text):
		set(l, sections.Benefits, ByEnhancedPay)
	case l.Kind == sections.Details && hasPay(l.Facts) && grammars.Holds(grammars.CueDescribedPay, l.Text):
		// A line of terms whose pay is described as a perk, commission,
		// a car, an allowance: the benefits, to be embedded, its facts
		// still the details' (roadmap 2026-0087).
		set(l, sections.Benefits, ByDescribedPay)
	case !aboutRightToWork(l.Text):
	case grammars.Holds(grammars.CueRightToWork, l.Text):
		set(l, sections.Requirements, ByRightToWork)
	case grammars.Holds(grammars.CueSponsorship, l.Text):
		set(l, sections.Benefits, BySponsorship)
	}
}

// hasPay reports whether fs hold pay.
func hasPay(fs []facts.Fact) bool {
	return slices.ContainsFunc(fs, func(f facts.Fact) bool { return f.Kind == "pay" })
}
