package facts

import (
	"cmp"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Pay's basis (roadmap 2026-0066): what's paid, or what can be earned with
// commission, bonus or overtime on top.
const (
	base     = "base"
	onTarget = "on target"
)

// The words that say a figure's basis are just before it or just after,
// in the text between it and the figures either side. fill is what may
// stand between them: not what ends a term in a list of them.
const (
	fill = `[^.;|,+&/£$€]`
	// earnings names what can be earned.
	earnings = `(O\.?T\.?E\b\.?|on[- ]target([- ](earnings?|salary|pay|income))?\b|(earnings?|income|salary) potential\b|potential (to earn|earnings?|income|salary)\b|(realistic|total|expected|estimated|achievable|average|annual|uncapped|potential|possible) (first[- ]year |annual |yearly )?(earnings?|income)\b)`
	// basics names the base. "Based" and "basic skills" don't.
	basics = `\b(basic|base)\b`
)

var (
	earningsWords  = regexp.MustCompile(`(?i)\b` + earnings)
	earningsBefore = regexp.MustCompile(`(?i)\b` + earnings + `(` + fill + `|approx\.|c\.){0,30}$`)
	earningsAfter  = regexp.MustCompile(`(?i)^\s?\+?\s?(pa\b|per annum|p/a)?[\s(-]*(circa |realistic |expected |estimated |achievable |uncapped )?` + earnings)
	// A total over what's in it: "£60,000 (£30,000 basic + …".
	total = regexp.MustCompile(`^\s*\(\s*$`)
	// "£30,000 + OTE": the figure is what the OTE is on top of.
	plusEarnings = regexp.MustCompile(`(?i)^\s(\+|plus|and|&)\s*(an? )?(\w+ )?` + earnings)
	basicsBefore = regexp.MustCompile(`(?i)` + basics + `(` + fill + `|approx\.){0,35}$`)
	basicsAfter  = regexp.MustCompile(`(?i)^\+?\s*\(?(pa\b|per annum|per hour|p/a|pro rata)?` + fill + `{0,12}?` + basics)
	// "earn up to" is what can be earned only where something's on top.
	earnBefore = regexp.MustCompile(`(?i)\b(earn|earning)s?( \w+)?( up to| in excess of| over| upwards of| between| of)?\s*$`)
	onTop      = regexp.MustCompile(`(?i)\b(commission|bonus(es)?|overtime|uncapped|incentives?)\b`)
	// A total that says what's in it.
	withOnTop = regexp.MustCompile(`(?i)^\s*\(?\s*(this )?(inc\.?|incl\.?|including|includes|inclusive of) (\w+,? ){0,4}(overtime|commission|bonus(es)?)\b`)
	// The chance to earn more than a figure makes it the base: "Earn
	// £35,517 annually, with the opportunity to boost your earnings".
	boost = regexp.MustCompile(`(?i)\b(opportunity|chance|ability|option|scope)\s+to\s+(boost|increase|top up|enhance|earn more|add to)\b`)
	// What's earned besides pay.
	extra = regexp.MustCompile(`(?i)\b(extra|on top|additional)\b`)
	// What's paid, with more besides; and what someone else earns.
	plus   = regexp.MustCompile(`(?i)^\s*(\+|plus\b)`)
	others = regexp.MustCompile(`(?i)\btop (performer|earner|seller|consultant)`)
	// A bonus, though it's called earnings.
	alone   = regexp.MustCompile(`(?i)\b(additional|extra)\s*$`)
	asBonus = regexp.MustCompile(`(?i)^[^.;|,+]{0,15}\bas (an? )?(\w+ )?(bonus|commission)\b`)
	// A figure with no sign: "OTE 35k".
	bare = regexp.MustCompile(`(?i)^[\s:-]*(of |up to |circa )?\d\d`)
	// Another sum, not pay: before its figure, and after.
	sumBefore = regexp.MustCompile(`(?i)\b(bonus(es)?|commission|allowance|overtime|voucher|incentive|reward|profit share|worth|budget|turnover|revenue|pension|fees?|discount|receive)\b` + fill + `{0,25}$`)
	sumAfter  = regexp.MustCompile(`(?i)^(m\b|mil|bn\b|\s*(per mile\b|m\b|million\b|billion\b)|\s*((annual|monthly|yearly|joining|welcome|sign|signing|on|up|retention|performance|referral|quarterly|car|travel|meal|tool|van|vehicle|shift|start|guaranteed|live|lodge|lodging|fuel|on-call|call|overtime|profit|sales|daily|weekly|per|annum|year)[ -]){0,4}(bonus(es)?|allowance|commission|referral|voucher|overtime|incentive|profit share|turnover|revenue|budget)\b)`)
	// A reward for referring someone isn't earnings.
	referring = regexp.MustCompile(`(?i)\brefer|\brecommend`)
	// What a figure goes on from: "£35,000 and £45,000", "£90,000, year 2 £100,000".
	goesOn = regexp.MustCompile(`(?i)^\s*(and|to|-|or)\s*(up to )?\s*$|^[\s)(,]*(in |for |rising to )*((your |the )?(first |1st )?(yr|year)\.? ?(1|one)?)?[\s)(,]*(and |rising to )?((your |the )?(yr|year)\.? ?(2|3|two|three)|(second|third|2nd|3rd) (yr|year)|rising to|then)[\s):,]*$`)
	// A floor: "£60,000+", "in excess of £60,000".
	floorAfter  = regexp.MustCompile(`^(\+|\s\+\s*($|[),.;|])|\s(&|and) (over|above)\b)`)
	floorBefore = regexp.MustCompile(`(?i)\b(in excess of|over|more than|upwards of|from|at least|minimum( of)?|exceed(ing|s)?|above|starting at)\s*$`)
	// near joins words to a figure with nothing else between: "OTE of £40,000".
	near     = regexp.MustCompile(`(?i)^[\s:=~>-]*((is|are|an?|of|up to|in excess of|over|circa|c\.?|approx(\.|imately)?|around|about|between|from|typically|potentially)\b\.?[\s~]*)*[\s:=~-]*$`)
	uncapped = regexp.MustCompile(`(?i)\buncapped\b`)
	// A sentence's end, in a line of them.
	sentenceEnd = regexp.MustCompile(`[.!?]\s+[A-Z]`)
)

// basisWords are those a line has if it says the basis of any of its pay.
var basisWords = []string{"ote", "o.t.e", "target", "potential", "earn", "income", "basic", "base", "inc", "overtime"}

// payBasis says, in the values of the pay facts fs of line, the basis of
// each, where its words say. A plain figure beside one on target, in the
// same sentence, is the base. A lone figure on target is the most that's
// earned, not the least, unless it's said to be a floor.
func payBasis(line string, fs []Fact) {
	lower := strings.ToLower(line)
	if len(fs) == 0 || !slices.ContainsFunc(basisWords, func(w string) bool { return strings.Contains(lower, w) }) {
		return
	}
	// Where each fact is, in bytes, and what's before and after it, up to
	// the facts either side.
	from, to := make([]int, len(fs)), make([]int, len(fs))
	for i, f := range fs {
		from[i] = byteAt(line, f.From)
		to[i] = min(from[i]+len(f.Text), len(line))
		// Find trims the space around a match.
		if at := strings.Index(line[from[i]:], f.Text); at >= 0 {
			from[i] += at
			to[i] = from[i] + len(f.Text)
		}
	}
	before := func(i int) string {
		if i == 0 {
			return line[:from[0]]
		}
		return line[min(to[i-1], from[i]):from[i]]
	}
	after := func(i int) string {
		if i == len(fs)-1 {
			return line[to[i]:]
		}
		return line[to[i]:max(to[i], from[i+1])]
	}
	// own returns the words just after a figure that are its own, not the
	// next one's: "OTE" is the second's in "£15 - £17 OTE £40,000", but the
	// first's in "£40,000 OTE - £27,500 basic", where the second has words
	// after it too.
	last := len(fs) - 1
	var own func(i int, re *regexp.Regexp) []int
	own = func(i int, re *regexp.Regexp) []int {
		a := after(i)
		loc := re.FindStringIndex(a)
		switch {
		case loc == nil, bare.MatchString(a[loc[1]:]):
			return nil
		case i < last && near.MatchString(a[loc[1]:]) && own(i+1, earningsAfter) == nil && own(i+1, basicsAfter) == nil:
			return nil
		}
		return loc
	}
	basis := make([]string, len(fs))
	taken := 0 // how much of what's before a figure is the one before's
	for i := range fs {
		b, a := before(i)[taken:], after(i)
		taken = 0
		eb, bb := earningsBefore.FindStringIndex(b), basicsBefore.FindStringIndex(b)
		ea, ba := own(i, earningsAfter), own(i, basicsAfter)
		take := func(what string, loc []int) {
			basis[i] = what
			if i < last {
				taken = loc[1]
			}
		}
		switch {
		case sumAfter.MatchString(a) && eb == nil:
		case eb == nil && plusEarnings.MatchString(a) && !floorAfter.MatchString(a):
			basis[i] = base
		case withOnTop.MatchString(a) && yearly(fs[i].Values):
			basis[i] = onTarget
		case eb != nil && (bb == nil || eb[0] > bb[0]):
			basis[i] = onTarget
		case ea != nil:
			take(onTarget, ea)
		case ba != nil:
			take(base, ba)
		case bb == nil && sumBefore.MatchString(b), bb != nil && sumBefore.MatchString(b[bb[1]:]):
		case bb != nil:
			basis[i] = base
		case earnBefore.MatchString(b) && boost.MatchString(line) && yearly(fs[i].Values):
			basis[i] = base
		case earnBefore.MatchString(b) && onTop.MatchString(line) && !extra.MatchString(line) &&
			!earningsWords.MatchString(line) && !plus.MatchString(a) && !others.MatchString(line) && yearly(fs[i].Values):
			basis[i] = onTarget
		}
		if basis[i] == onTarget && (referring.MatchString(line) || alone.MatchString(b) || asBonus.MatchString(a) || withOvertime.MatchString(b)) {
			basis[i] = ""
		}
	}
	spread(basis, before)
	for i := range last {
		if basis[i] == "" && basis[i+1] == base && total.MatchString(after(i)) && yearly(fs[i].Values) && most(fs[i].Values) > most(fs[i+1].Values) {
			basis[i] = onTarget
		}
	}
	// A plain figure beside one on target.
	if !slices.Contains(basis, base) {
		t := slices.Index(basis, onTarget)
		if t < 0 && len(BareOnTarget(line)) > 0 && len(fs) == 1 && !sumBefore.MatchString(before(0)) && !sumAfter.MatchString(after(0)) {
			basis[0] = base
		}
		if t >= 0 {
			for i := range fs {
				lo, hi := min(to[i], to[t]), max(from[i], from[t])
				if basis[i] != "" || most(fs[i].Values) > most(fs[t].Values) || i > t && earningsWords.MatchString(before(i)) || sumBefore.MatchString(before(i)) || sumAfter.MatchString(after(i)) ||
					lo < hi && sentenceEnd.MatchString(line[lo:min(hi+1, len(line))]) {
					continue
				}
				basis[i] = base
				break
			}
		}
		spread(basis, before)
	}
	for i := range fs {
		v := fs[i].Values
		if basis[i] == "" {
			continue
		}
		v["basis"] = basis[i]
		if basis[i] != onTarget {
			continue
		}
		if uncapped.MatchString(line) {
			v["uncapped"] = "yes"
		}
		if v["max"] == "" && !floorAfter.MatchString(after(i)) && !floorBefore.MatchString(before(i)) {
			v["max"] = v["min"]
			delete(v, "min")
		}
	}
}

// yearly reports whether pay is a year's, or as much as one.
func yearly(v map[string]string) bool {
	return most(v) >= 10000 && (v["period"] == "" || v["period"] == "year")
}

// spread gives a figure that goes on from another, or that another goes on
// from, the other's basis.
func spread(basis []string, before func(int) string) {
	for i := 1; i < len(basis); i++ {
		if basis[i] == "" && basis[i-1] != "" && goesOn.MatchString(before(i)) {
			basis[i] = basis[i-1]
		}
	}
	for i := len(basis) - 1; i > 0; i-- {
		if basis[i-1] == "" && basis[i] != "" && goesOn.MatchString(before(i)) {
			basis[i-1] = basis[i]
		}
	}
}

// most returns the most of a pay fact's figures.
func most(v map[string]string) float64 {
	n, _ := strconv.ParseFloat(cmp.Or(v["max"], v["min"]), 64)
	return n
}

// bareTarget matches an on-target figure with no currency sign, its words
// before it or after: "OTE circa 44,000", "40K OTE".
// withOvertime names earnings with overtime, which aren't on target
// earnings, a reward for meeting a target ("Realistic earnings with
// overtime: about £40,000-£44,000", roadmap 2026-0108).
var withOvertime = regexp.MustCompile(`(?i)\b(earnings?|income|earn)\s+(\w+\s+){0,2}(with|including|inc\.?|incl\.?)\s+overtime\b`)

var bareTarget = regexp.MustCompile(`(?i)\b(?:OTE|on[- ]target earnings)\b(?:[\s:=(-]|of|up to|is|will be|circa|c\.|around|approx\.?|approximately)*?\b(\d{2,3}(?:,\d{3}|\s?k\b))(?:\s*-\s*(\d{2,3}(?:,\d{3}|\s?k\b)))?(\+)?|(?:^|[\s|,(/-])(\d{2,3}(?:,\d{3}|\s?k))(\+)?\s+OTE\b`)

// BareOnTarget returns the on-target pay a line gives with no currency
// sign, "OTE 45k", which Find doesn't read: there it could make the line
// one of facts, and move it.
func BareOnTarget(line string) []Fact {
	if !strings.Contains(line, "OTE") && !strings.Contains(strings.ToLower(line), "target") {
		return nil
	}
	var out []Fact
	for _, loc := range bareTarget.FindAllStringSubmatchIndex(line, -1) {
		group := func(n int) string {
			if loc[2*n] < 0 {
				return ""
			}
			return line[loc[2*n]:loc[2*n+1]]
		}
		low, high, plus := group(1), group(2), group(3)+group(5)
		if low == "" {
			low = group(4)
			if before := strings.TrimRight(line[:loc[8]], " -"); strings.HasSuffix(before, "k") || endsInFigure.MatchString(before) {
				continue // the top of a range, or a figure's own
			}
		}
		v := map[string]string{"basis": onTarget}
		switch {
		case high != "":
			v["min"], v["max"] = plain(low), plain(high)
		case plus != "":
			v["min"] = plain(low)
		default:
			v["max"] = plain(low)
		}
		if uncapped.MatchString(line) {
			v["uncapped"] = "yes"
		}
		out = append(out, Fact{Kind: "pay", Text: strings.TrimSpace(strings.Trim(line[loc[0]:loc[1]], " |,(/-")), Values: v, From: utf8.RuneCountInString(line[:loc[0]])})
	}
	return out
}

var endsInFigure = regexp.MustCompile(`\d[kK]?$`)

// plain returns a figure as a plain number: "45k" as 45000.
func plain(s string) string {
	n := strings.TrimSpace(strings.TrimRight(strings.ReplaceAll(s, ",", ""), "kK"))
	if strings.ContainsAny(s, "kK") {
		n += "000"
	}
	return n
}

// byteAt returns where the nth character of s starts, in bytes, counting
// a byte that isn't valid UTF-8 as a character, as []rune does; or len(s).
func byteAt(s string, n int) int {
	at := 0
	for ; n > 0 && at < len(s); n-- {
		_, w := utf8.DecodeRuneInString(s[at:])
		at += w
	}
	return at
}
