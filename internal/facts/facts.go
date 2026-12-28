// Package facts reads the facts ads state in lines of their own, with the
// lab's grammar package: pay, with its basis, hours, work pattern,
// schedule and location, each with its values. Remote and hybrid
// (Arrangements), the checks a job requires (Checks) and on-target pay with
// no currency sign (BareOnTarget) are read apart, of a sentence.
// "50,000pa + excellent bonus" is pay of 50,000 a year, "Mon-Fri
// 07:00-15:30" a schedule, "NE8 1AQ" a location.
//
// Each fact has a grammar of its own, in internal/grammars, written in
// Raku's grammar syntax, which reads much as the text it matches; Find
// runs them all over a line. A fact found means the line holds one, not that the line is only
// facts: whether it is, the sieve decides (chunk.FactLine).
package facts

import (
	"cmp"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/nukopian/grammar"

	"github.com/nukopian/jdc-lab/internal/grammars"
	"github.com/nukopian/jdc-lab/internal/headings"
)

// A Fact is a fact found in a line: its kind, the text that states it,
// and its values, such as pay's min, max, currency, period
// and basis.
type Fact struct {
	Kind   string            `json:"kind" yaml:"kind"`
	Text   string            `json:"text" yaml:"text"`
	Values map[string]string `json:"values" yaml:"values"`
	// From is where in the line the text starts, in characters.
	From int `json:"-" yaml:"-"`
}

// Find returns the facts in line, in the order they come in it.
func Find(line string) []Fact {
	var fs []Fact
	for _, m := range all(grammars.Pay, line) {
		f := payOf(m)
		if f.Values["currency"] == "" && hoursLabel.MatchString(line[:byteAt(line, f.From)]) {
			// "Hours: 40 Per week" is hours, not pay.
			if p := f.Values["period"]; p == "week" || p == "day" {
				f = fact("hours", m, map[string]string{"per_" + p: f.Values["min"]})
				fs = append(fs, f)
			}
			continue
		}
		fs = append(fs, f)
	}
	if !slices.ContainsFunc(fs, func(f Fact) bool { return f.Kind == "pay" }) && may(grammars.Figure, line) {
		if f, ok := labelledPay(line); ok {
			fs = append(fs, f)
		}
	}
	fs = mergeBetween(line, fs)
	fs = mergeDashed(line, fs)
	labelPeriod(line, fs)
	payBasis(line, fs) // only pay so far
	markSums(line, fs)
	for _, m := range all(grammars.Hours, line) {
		if end := byteAt(line, m.From()) + len(m.Text()); away.MatchString(line[min(end, len(line)):]) {
			continue // "2 hours away" is a distance
		}
		n := number(m.Get("num").Text())
		v := map[string]string{"hours": n} // with no period, just hours
		switch {
		case m.Get("per").Get("week").Defined():
			v = map[string]string{"per_week": n}
		case m.Get("per").Get("day").Defined():
			v = map[string]string{"per_day": n}
		}
		fs = append(fs, fact("hours", m, v))
	}
	for _, m := range all(grammars.Pattern, line) {
		// The word list's canonical value is the match's made.
		fs = append(fs, fact("pattern", m, map[string]string{"value": m.Made().(string)}))
	}
	for _, m := range all(grammars.Schedule, line) {
		fs = append(fs, fact("schedule", m, scheduleOf(m)))
	}
	for _, m := range all(grammars.Postcode, line) {
		fs = append(fs, fact("location", m, map[string]string{"postcode": m.Text()}))
	}
	fs = withoutPostcodePay(fs)
	slices.SortStableFunc(fs, func(a, b Fact) int { return cmp.Compare(a.From, b.From) })
	return fs
}

var (
	// hoursLabel is a label of hours just before a figure.
	hoursLabel = regexp.MustCompile(`(?i)\b(hours|hrs)\s*[:-]?\s*$`)
	// away follows hours that are a distance: "2 hours away".
	away = regexp.MustCompile(`(?i)^\s*(away|drive|commute|travel|by car|from)\b`)
)

// withoutPostcodePay returns fs without a pay fact with no currency inside
// a postcode: the "0PA" of "G2 0PA" isn't per annum.
func withoutPostcodePay(fs []Fact) []Fact {
	var locs []Fact
	for _, f := range fs {
		if f.Kind == "location" {
			locs = append(locs, f)
		}
	}
	if len(locs) == 0 {
		return fs
	}
	return slices.DeleteFunc(fs, func(f Fact) bool {
		return f.Kind == "pay" && f.Values["currency"] == "" && slices.ContainsFunc(locs, func(l Fact) bool {
			return f.From >= l.From && f.From < l.From+utf8.RuneCountInString(l.Text)
		})
	})
}

// all returns the matches of g in line, none inside another.
func all(g *grammar.Grammar, line string) []grammar.Match {
	if !may(g, line) {
		return nil
	}
	return g.FindAllNative(line, grammar.Outermost())
}

// skipLines turns on skipping a grammar for a line that can't hold a match
// of it (see grammars.MayHold): most lines are prose, and skipping them is
// most of what reading facts saves. Tests turn it off to check it changes
// nothing.
var skipLines = true

// may reports whether g is worth running over line.
func may(g *grammar.Grammar, line string) bool {
	return !skipLines || grammars.MayHold(g, line)
}

// fact returns a fact of kind, from the match m, with values.
func fact(kind string, m grammar.Match, values map[string]string) Fact {
	return Fact{Kind: kind, Text: strings.TrimSpace(m.Text()), Values: values, From: m.From()}
}

// payOf reads a pay match. The grammar has made sure it's pay, with a
// currency or a period.
func payOf(m grammar.Match) Fact {
	// cur is captured twice in the rule, before each amount, so it's an
	// array, empty when there's none; period is one match, or missing.
	curs := m.All("cur")
	cur, period := len(curs) > 0, m.Get("period").Defined()
	v := map[string]string{"min": amount(m.Get("min"))}
	if m.Get("max").Defined() {
		v["max"] = amount(m.Get("max"))
		// "£25-28k": the k of the top figure is the bottom's too; and
		// "£42-48,000" is from £42,000, its thousands on the top alone.
		if lo, hi := num(v["min"]), num(v["max"]); m.Get("max").Get("k").Defined() && !m.Get("min").Get("k").Defined() || !m.Get("min").Get("k").Defined() && lo < 1000 && lo*1000 <= hi && lo*1000*3 >= hi {
			n, _ := strconv.ParseFloat(v["min"], 64)
			v["min"] = strconv.FormatFloat(n*1000, 'f', -1, 64)
		}
	}
	if m.Get("upto").Defined() && !m.Get("max").Defined() {
		v["max"], v["min"] = v["min"], "" // "up to £30k" is a most, not a least
		delete(v, "min")
	}
	if cur {
		sign, _ := utf8.DecodeRuneInString(curs[0].Text()) // "££" is "£"
		v["currency"] = map[rune]string{'£': "GBP", '$': "USD", '€': "EUR"}[sign]
	}
	if period {
		v["period"] = periodOf(m.Get("period").Text())
	}
	if s := strings.ToLower(m.Get("salary").Text()); strings.Contains(s, "basic") || strings.Contains(s, "base") {
		v["basis"] = "base" // "£33,155.89 basic salary per year"
	}
	return fact("pay", m, v)
}

// num returns a figure as a number, or 0.
func num(s string) float64 {
	n, _ := strconv.ParseFloat(s, 64)
	return n
}

// amount returns an amount's figure, "45k" as 45000, commas gone.
func amount(m grammar.Match) string {
	s := m.Get("num").Text()
	n, ok := grammars.Number(s)
	if !ok {
		return s
	}
	if m.Get("k").Defined() {
		n *= 1000
	}
	return strconv.FormatFloat(n, 'f', -1, 64)
}

// number returns a figure as written, as a plain number.
func number(s string) string {
	n, ok := grammars.Number(s)
	if !ok {
		return s
	}
	return strconv.FormatFloat(n, 'f', -1, 64)
}

// periodOf names a pay period: year, hour, day, week or month.
func periodOf(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	switch {
	case strings.Contains(s, "hour"), strings.HasSuffix(s, "hr"), s == "ph", s == "p/h", s == "p.h.":
		return "hour"
	case strings.Contains(s, "day") || strings.Contains(s, "daily"):
		return "day"
	case strings.Contains(s, "week"), s == "pw", s == "p/w", s == "p.w.":
		return "week"
	case strings.Contains(s, "month"), s == "pcm":
		return "month"
	}
	return "year"
}

// payLabels are the labels after which a bare figure is pay.
var payLabels = map[string]bool{
	"pay": true, "pay rate": true, "rate": true, "rate of pay": true, "hourly rate": true,
	"salary": true, "wage": true, "wages": true, "day rate": true,
}

// figure finds a figure in text.
var figure = regexp.MustCompile(`\d+(?:,\d{3})*(?:\.\d+)?`)

// labelledPay reads "Pay Rate - 13.10": a pay label, then " - " or ":",
// then a figure with no currency or period.
func labelledPay(line string) (Fact, bool) {
	label, rest, ok := strings.Cut(line, ":")
	if !ok {
		label, rest, ok = strings.Cut(line, " - ")
	}
	if !ok || !payLabels[headings.Key(label)] {
		return Fact{}, false
	}
	loc := figure.FindStringIndex(rest)
	if loc == nil {
		return Fact{}, false
	}
	text := rest[loc[0]:loc[1]]
	return Fact{Kind: "pay", Text: text, Values: map[string]string{"min": number(text)}, From: utf8.RuneCountInString(line[:len(line)-len(rest)+loc[0]])}, true
}

// scheduleOf reads a schedule match's days, times and rota.
func scheduleOf(m grammar.Match) map[string]string {
	v := map[string]string{}
	trim := func(s string) string { return strings.Join(strings.Fields(s), "") }
	switch {
	case m.Get("days").Get("mf").Defined():
		v["days"] = "M-F"
	case m.Get("days").Defined():
		// A day's stop ("Mon.", "Friday." ending a sentence) isn't its name.
		day := func(s string) string { return strings.TrimSuffix(strings.TrimSpace(s), ".") }
		v["days"] = day(m.Get("days").Get("first").Text()) + "-" + day(m.Get("days").Get("last").Text())
	}
	if m.Get("times").Defined() {
		v["times"] = trim(m.Get("times").Get("a").Text()) + "-" + trim(m.Get("times").Get("b").Text())
	}
	if m.Get("rota").Defined() {
		v["rota"] = strings.Join(strings.Fields(m.Get("rota").Text()), " ")
	}
	if m.Get("week").Defined() {
		// "a four-day week": its days a week, as a figure.
		v["days_a_week"] = map[string]string{"three": "3", "four": "4", "five": "5", "six": "6", "seven": "7"}[strings.ToLower(m.Get("week").Get("n").Text())]
		if v["days_a_week"] == "" {
			v["days_a_week"] = m.Get("week").Get("n").Text()
		}
	}
	return v
}

// between names a range's opening, just before its first figure, and
// betweenAnd its middle: "between £170 and £280 a day" (roadmap 2026-0108).
var (
	between    = regexp.MustCompile(`(?i)\bbetween\s+$`)
	betweenAnd = regexp.MustCompile(`(?i)^\s+(and|&)\s+$`)
)

// mergeBetween makes one range of two figures of pay said "between" one
// "and" the other, the period either has: "between £50,000 and £60,000"
// is from £50,000 to £60,000, not two salaries.
func mergeBetween(line string, fs []Fact) []Fact {
	var out []Fact
	for i := 0; i < len(fs); i++ {
		f := fs[i]
		if i+1 < len(fs) && f.Kind == "pay" && fs[i+1].Kind == "pay" && f.Values["max"] == "" && fs[i+1].Values["max"] == "" && f.Values["min"] != "" {
			g := fs[i+1]
			at, gat := textAt(line, f), textAt(line, g)
			if end := at + len(f.Text); end <= gat && between.MatchString(line[:at]) && betweenAnd.MatchString(line[end:gat]) &&
				(f.Values["period"] == "" || g.Values["period"] == "" || f.Values["period"] == g.Values["period"]) {
				open := between.FindStringIndex(line[:at])[0]
				v := maps.Clone(g.Values)
				v["min"], v["max"] = f.Values["min"], g.Values["min"]
				if v["period"] == "" && f.Values["period"] != "" {
					v["period"] = f.Values["period"]
				}
				if v["currency"] == "" {
					v["currency"] = f.Values["currency"]
				}
				out = append(out, Fact{Kind: "pay", Text: line[open : gat+len(g.Text)], Values: v, From: utf8.RuneCountInString(line[:open])})
				i++
				continue
			}
		}
		out = append(out, f)
	}
	return out
}

// textAt returns where a fact's text starts in line, in bytes.
func textAt(line string, f Fact) int {
	at := byteAt(line, f.From)
	if j := strings.Index(line[at:], f.Text); j >= 0 {
		at += j
	}
	return at
}

// rateLabel names a period in the label before a figure of pay: "Day
// Rate: £320-345", "Hourly rate £14" (roadmap 2026-0108).
var rateLabel = regexp.MustCompile(`(?i)\b(day|daily|hourly|annual)\s+(rates?|salary|pay)\b[^£$€\d]{0,12}$`)

// labelPeriod gives a figure of pay with no period the one its label
// names.
func labelPeriod(line string, fs []Fact) {
	for i := range fs {
		f := &fs[i]
		if f.Kind != "pay" || f.Values["period"] != "" {
			continue
		}
		if m := rateLabel.FindStringSubmatch(line[:textAt(line, *f)]); m != nil {
			f.Values["period"] = map[string]string{"day": "day", "daily": "day", "hourly": "hour", "annual": "year"}[strings.ToLower(m[1])]
		}
	}
}

// dashed is the dash between two figures of pay that each have their
// period: "£16.50p/hr-£17.50 p/hr" (roadmap 2026-0110).
var dashed = regexp.MustCompile(`^\s*(-|–|to)\s*$`)

// mergeDashed makes one range of two figures of pay of the same period
// with only a dash between them, which the grammar reads apart as the
// first has its period before the dash.
func mergeDashed(line string, fs []Fact) []Fact {
	var out []Fact
	for i := 0; i < len(fs); i++ {
		f := fs[i]
		if i+1 < len(fs) && f.Kind == "pay" && fs[i+1].Kind == "pay" && f.Values["max"] == "" && fs[i+1].Values["max"] == "" &&
			f.Values["period"] != "" && f.Values["period"] == fs[i+1].Values["period"] && f.Values["min"] != "" &&
			(fs[i+1].Values["currency"] == "" || fs[i+1].Values["currency"] == f.Values["currency"]) &&
			num(f.Values["min"]) <= num(fs[i+1].Values["min"]) {
			g := fs[i+1]
			at, gat := textAt(line, f), textAt(line, g)
			if end := at + len(f.Text); end <= gat && dashed.MatchString(line[end:gat]) {
				v := maps.Clone(g.Values)
				v["min"], v["max"] = f.Values["min"], g.Values["min"]
				if c := f.Values["currency"]; c != "" {
					v["currency"] = c // "£16.50p/hr-17.50 p/hr"
				}
				out = append(out, Fact{Kind: "pay", Text: line[at : gat+len(g.Text)], Values: v, From: f.From})
				i++
				continue
			}
		}
		out = append(out, f)
	}
	return out
}
