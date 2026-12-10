package sieve

import (
	"regexp"
	"slices"
	"strings"

	"github.com/nukopian/jdc-lab/internal/chunk"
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
	// ByPerkSum is a line whose only sums are a one-off or a bonus, a
	// golden hello or a joining bonus: a benefit, whatever its heading.
	ByPerkSum = "a one-off or bonus, a benefit (roadmap 2026-0090)"
	ByBarePay = "pay alone, a benefit (roadmap 2026-0088)"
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
// visa sponsorship offered a benefit (D17), in the same way. Every line
// of the details that states pay is the benefits (roadmap 2026-0087,
// 2026-0088).
func placeByWhatItSays(l *Line, title string) {
	open := l.Kind == Uncategorised && (l.By == "" || l.By == ByRecruiter) ||
		l.Kind == Job || l.Kind == sections.Details && l.By != ByPlace
	switch {
	case perkSum(l):
		set(l, sections.Benefits, ByPerkSum)
	case !open:
	case grammars.Holds(grammars.CueSafeguarding, l.Text):
		set(l, sections.Requirements, BySafeguarding)
	case grammars.Holds(grammars.CueEnhancedPay, l.Text):
		set(l, sections.Benefits, ByEnhancedPay)
	case l.Kind == sections.Details && hasPay(l.Facts) && grammars.Holds(grammars.CueDescribedPay, withoutTitleWords(l.Text, title)):
		// A line of terms whose pay is described as a perk, commission,
		// a car, an allowance: the benefits, to be embedded, its facts
		// still the details' (roadmap 2026-0087).
		set(l, sections.Benefits, ByDescribedPay)
	case l.Kind == sections.Details && hasPay(l.Facts) && !jobRef(l):
		// Any other line of pay, a bare figure too: remuneration is
		// the benefits, embedded, its facts still the details'
		// (roadmap 2026-0088). Kept apart from described pay by its
		// rule, to weigh the two apart. A line of terms naming the
		// job's reference stays the recruiter's, as before.
		set(l, sections.Benefits, ByBarePay)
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

// withoutTitleWords returns text with the job's title blanked where the
// line opens with it, two or more of the title's words in a row, so that
// a cue's phrase in the title isn't read in the line: "Vehicle
// Technician £32,000 per annum" names no vehicle on offer, nor "Training
// Coordinator: £28,000" training (the wash-up's find). Only the opening:
// a title that names its perks ("Trainee Recruitment Consultant -
// Uncapped Commission") still has them read after the pay, as in
// "£28,000 + Commission".
func withoutTitleWords(text, title string) string {
	words := chunk.ContentWords(title)
	if len(words) == 0 {
		return text
	}
	f := strings.Fields(text)
	n := 0
	for n < len(f) {
		core := strings.TrimFunc(strings.ToLower(f[n]), func(r rune) bool { return r < 'a' || r > 'z' })
		if !words[strings.TrimSuffix(core, "s")] {
			break
		}
		n++
	}
	if n < 2 {
		return text
	}
	for i := range n {
		f[i] = "_"
	}
	return strings.Join(f, " ")
}

// perkWords name a one-off or a bonus on top of pay.
var perkWords = regexp.MustCompile(`(?i)\bgolden hello\b|\b(?:joining|welcome|sign[- ]?(?:on|up)|signing|retention|loyalty|attendance|performance|referral) (?:bonus|payment|reward)\b|\brelocation (?:package|allowance|support|bonus)\b`)

// perkSum reports whether a line of the job's, of any kind but the
// details', has pay and all of it is a sum that isn't the job's pay,
// named a one-off or a bonus: "A £500 Golden Hello is just one of the ways
// we'll reward you…", under a role heading, is the benefits (the
// maintainer, 2026-12-10). A project's value, a sum too, isn't.
func perkSum(l *Line) bool {
	switch l.Kind {
	case sections.Summary, sections.Role, sections.Responsibilities, sections.Requirements, Job:
	default:
		return false
	}
	return hasPay(l.Facts) && !slices.ContainsFunc(l.Facts, func(f facts.Fact) bool { return f.Kind == "pay" && !facts.NotTheJobs(f) }) && perkWords.MatchString(l.Text)
}
