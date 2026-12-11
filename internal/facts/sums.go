package facts

import (
	"regexp"
	"slices"
	"strings"
)

// Sums that aren't the job's pay (roadmap 2026-0090): a one-off, such as
// a golden hello or a relocation sum, a bonus or an allowance on top, or
// a project's value. Their lines are still the benefits' (or the
// summary's), embedded; only the sum isn't the job's pay, so it's no fact
// of the details (D1, D2).
var (
	// sumWords names a sum just before its figure, within its own term
	// (fill): "Sign-on bonus of £1,500", "Attendance allowance up to
	// £1,400", "project values typically £25,000". Not "worth" or
	// "receive", which say the job's pay too.
	sumWords = regexp.MustCompile(`(?i)\b(bonus(es)?|commission|allowance|overtime|voucher|incentive|reward|profit share|budget|turnover|revenue|pension|discount|golden hello|relocation|joining|project values?|contract values?|projects\s+(from|worth|valued|ranging))\b` + fill + `{0,25}$`)
	// laterRise names a rise to come, just before its figure: "increasing
	// to £28,000 after 12 months", the job's pay later, not now (roadmap
	// 2026-0108).
	laterRise = regexp.MustCompile(`(?i)\b(increasing|rising|rises|increases|going up|moving|progressing)\s+to\s+(up\s+to\s+)?$`)
	// moreAfter names a sum earned on top, just after its figure: "could
	// earn you £3,000 more per year" (roadmap 2026-0108).
	moreAfter = regexp.MustCompile(`(?i)^\s*(more|extra|additional|on top)\b[^:]{0,25}($|[^:\s])`)
	// labelAfter is a label just after a figure ("£28,000 Additional
	// benefits:"), which says nothing of the figure (the wash-up before
	// v0.13.0).
	labelAfter = regexp.MustCompile(`(?i)^\s*(\w+\s+){0,2}\w+\s*:`)
	// further names a sum earned on top, just before its figure: "earning
	// potential by up to a further £8,000".
	further = regexp.MustCompile(`(?i)\b(a\s+)?(further|additional|extra)\s+(up\s+to\s+)?$`)
	// jobsPay names the job's pay. In a line that doesn't, a sum's first
	// figure makes the rest the sum's too: "£1,500 joining bonus, paid in
	// two instalments (£750 at 6 months, £750 at 12 months)".
	jobsPay = regexp.MustCompile(`(?i)\b(salary|salaries|basic|base|pay rates?|rates? of pay|per annum|wages?|hourly rates?|ote|on[- ]target)\b`)
	// including names a figure that has the sum in it, so is the pay:
	// "Pay rates including shift allowance £16.64 - £19.61 per hour".
	including = regexp.MustCompile(`(?i)\b(including|inc\.?|incl\.?|inclusive of|with)\s+(\w+\s+){0,2}(bonus(es)?|allowances?|overtime|commission)\b`)
	// sumAny names a sum anywhere before a line's first pay.
	sumAny = regexp.MustCompile(`(?i)\b(bonus(es)?|allowance|golden hello|relocation|joining|sign[- ]?on)\b`)
	// sumNamed names a sum just after its figure: "£4,500 Golden Hello",
	// "£1000 Welcome Bonus", "£5m", "£5,000 relocation package".
	sumNamed = regexp.MustCompile(`(?i)^(m\b|mil|bn\b|\s*(m\b|million\b|billion\b)|\s*((annual|monthly|yearly|joining|welcome|sign|signing|on|up|retention|performance|referral|quarterly|car|travel|meal|tool|van|vehicle|shift|start|guaranteed|attendance|loyalty|regional|london|location|relocation|golden)[ -]){0,4}(bonus(es)?|allowance|commission|referral|voucher|incentive|profit share|hello|relocation|weighting|holiday pay)\b)`)
)

// NotTheJobs reports whether a pay fact is a sum that isn't the job's pay.
func NotTheJobs(f Fact) bool { return f.Values["sum"] != "" }

// markSums marks each pay fact of line that a sum's words name, before it
// or after.
func markSums(line string, fs []Fact) {
	if !slices.ContainsFunc(fs, func(f Fact) bool { return f.Kind == "pay" }) {
		return // most lines: no pay to mark (the wash-up of 2026-12-10)
	}
	all, first := false, true
	noPay := !jobsPay.MatchString(line)
	prev := 0 // where the fact before ends, in bytes
	for i := range fs {
		f := &fs[i]
		at := byteAt(line, f.From)
		if j := strings.Index(line[at:], f.Text); j >= 0 {
			at += j
		}
		end := min(at+len(f.Text), len(line))
		before, after := line[min(prev, at):at], line[end:]
		prev = end
		if f.Kind == "pay" && (further.MatchString(before) || laterRise.MatchString(before) || moreAfter.MatchString(after) && !labelAfter.MatchString(after)) {
			delete(f.Values, "basis")
			f.Values["sum"] = "yes"
			continue
		}
		if f.Kind != "pay" || f.Values["basis"] != "" {
			// What's earned on target, or a base, is said of the job's pay.
			continue
		}
		if all || first && noPay && sumAny.MatchString(before) || sumNamed.MatchString(after) || sumWords.MatchString(before) && !basicsBefore.MatchString(before) && !including.MatchString(before) {
			f.Values["sum"] = "yes"
			all = all || first && noPay
		}
		first = false
	}
}
