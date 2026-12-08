package sieve

import (
	"github.com/nukopian/jdc-lab/internal/grammars"
	"github.com/nukopian/jdc-lab/internal/sections"
)

// The rules of the step that places a line by what it says, whatever
// its heading.
const (
	BySafeguarding = "a statement of safeguarding, a requirement (D15)"
	ByEnhancedPay  = "pay above the job's rate, a benefit (D16)"
)

// placeByWhatItSays places a line whose kind its words settle, wherever
// it is and whatever its heading: a statement of safeguarding, and the
// checks it brings, in the requirements (D15); pay above the job's rate,
// for overtime or unsocial hours, in the benefits (D16). It comes after
// the facts and the header, before the subject step, whose cues would
// take a safeguarding statement for a notice, and takes the lines no
// step placed, the job's lines the facts step left, the facts step's
// details, which enhanced pay isn't, and the facts step's recruiter's
// lines, as a safeguarding statement can name the agency.
func placeByWhatItSays(l *Line) {
	open := l.Kind == Uncategorised && (l.By == "" || l.By == ByRecruiter) ||
		l.Kind == Job || l.Kind == sections.Details && l.By != ByPlace
	switch {
	case !open:
	case grammars.Holds(grammars.CueSafeguarding, l.Text):
		set(l, sections.Requirements, BySafeguarding)
	case grammars.Holds(grammars.CueEnhancedPay, l.Text):
		set(l, sections.Benefits, ByEnhancedPay)
	}
}
