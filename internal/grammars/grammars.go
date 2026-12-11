// Package grammars holds the grammars for the facts ads state, pay,
// hours, work patterns, schedules and postcodes, written in Raku's
// grammar syntax: internal/facts reads their values with them, and
// internal/headings keeps lines holding them out of headings, so that
// both go by the same rules. It imports neither.
package grammars

import (
	"slices"
	"strconv"
	"strings"
	"unicode"

	"github.com/nukopian/grammar"
	"github.com/nukopian/scalar"
)

// Pay is a figure of money: with a currency sign, or a period, or both,
// as one or a range, "up to" it, or not. A figure with neither isn't
// pay ("5 years"), though facts.Find takes one after a pay label; nor is
// a bonus, a figure followed by "bonus", with at most a word between that
// isn't "plus", "with" or the like: "£30,000 plus bonus" is pay.
var Pay = grammar.MustCompile(`
grammar Pay {
    token TOP    { [ $<upto>=[ :i up \s+ to ] \s+ ]? <cur>? \s? <min=amount>
                   [ <.sep> <cur>? \s? <max=amount> ]? [ <salary> <period> | <period> ]? <?{ pay($/) }> <!before <.bonus>> }
    # "basic salary" or "pay" between a figure and its period: "£33,155.89
    # basic salary per year" (roadmap 2026-0108).
    token salary { \s+ :i [ [ [ basic | base ] \s+ ]? [ salary | pay | rate ] | gross | net ] >> }
    # A bonus isn't pay: "£30 bonus for cover", "£1,500 joining bonus";
    # but pay "plus bonus" or "with bonus" is pay, with a bonus besides.
    token bonus  { \s+ [ :i bonus >>
                       | <!before :i [ plus | with | and | or | including | incl | inc ] >> > <[a..zA..Z-]>+ \s+ :i bonus >> ] }
    # A sign typed twice is one: "££19.07" (roadmap 2026-0108).
    token cur    { '£' '£'? | '$' | '€' }
    token amount { <num> [ $<k>=[ :i k ] >> ]? }
    token num    { \d+ [ ',' \d ** 3 ]* [ '.' \d+ ]? }
    token sep    { \s* [ '-' | :i to ] \s* }
    # The dotted forms end in a point, not a letter, so >> isn't for them.
    token period { \s* :i [ 'p.a.' | 'p.h.' | 'p.w.'
                          | '/' \s+ [ hour | hr | day | week | annum | year ] >>
                          | [ 'p/a' | pa | per \s+ annum | per \s+ year | a \s+ year | annually
                            | per \s+ hour | per \s+ hr | an \s+ hour | 'p/hr' | 'p/h' | '/hr' | '/hour' | phr | ph | hourly
                            | per \s+ day | a \s+ day | daily
                            | pw | 'p/w' | per \s+ week | a \s+ week | weekly
                            | pcm | per \s+ month | a \s+ month | monthly ] >> ] }
}`, pay)

// pay says whether a match of Pay so far is pay: it has a currency sign
// or a period. cur is captured twice in the rule, before each amount, so
// it's an array, empty when there's none; period is one match, or missing.
// It names the captures it reads, so that grammar builds only those.
var pay = grammar.Assertion("pay", func(m *scalar.SV) bool {
	return len(m.At("cur").AV().Items()) > 0 || m.At("period").Defined()
}, "cur", "period")

// Hours is hours of work: "40hrs pw", "37.5 hours per week", "12 hours
// per day", "40 hours", "40 hour week", "a 40-hour working week". A bare
// "h", or "hour", is hours only with a period after it, as "24h support"
// and "a 3-hour training course" aren't; so is one with a hyphen, as in
// "a 40-hour week", as "48-hours notice" isn't.
var Hours = grammar.MustCompile(`
grammar Hours {
    token TOP  { <!after <[\d.]>> <num> :i [ \s* [ hours | hrs | hr ] >> [ [ \s+ [ of \s+ ]? work >> ]? \s* <per> ]? | [ '-' | \s* ] [ hours | hour | hrs | hr | h ] >> \s* <per> ] <!{ implausible($/) }> }
    token num  { \d+ [ '.' \d+ ]? }
    token per  { <week> | <day> }
    token week { :i [ per \s+ week | pw | 'p/w' | a \s+ week | weekly | [ working \s+ ]? week ] >> }
    token day  { :i [ per \s+ day | a \s+ day | daily | per \s+ shift ] >> }
}`, implausible)

// implausible says whether a match of Hours is more hours than its period
// holds: over 24 a day, over 168 a week, or, with no period, over 80, a
// long week's, as "272 hours" of annual leave, "2026 Hours" after a date
// or "0600hrs" are. It names the captures it reads, as pay does.
var implausible = grammar.Assertion("implausible", func(m *scalar.SV) bool {
	n, _ := Number(m.At("num.~").Str())
	switch {
	case m.At("per.day").Defined():
		return n > 24
	case m.At("per.week").Defined():
		return n > 168
	}
	return n > 80
}, "num", "per")

// Number reads a figure as the grammars match it: digits, any of
// Unicode's, as \d is, with commas between thousands and a point.
func Number(s string) (float64, bool) {
	ascii := strings.Map(func(r rune) rune {
		switch {
		case r == ',':
			return -1
		case r >= '0' && r <= '9' || !unicode.IsDigit(r):
			return r
		}
		zero := r // the first digit of r's run of ten
		for unicode.IsDigit(zero - 1) {
			zero--
		}
		return '0' + (r-zero)%10
	}, s)
	n, err := strconv.ParseFloat(ascii, 64)
	return n, err == nil
}

// patternRules are the work patterns and arrangements, each rule its
// canonical value first, then what ads write for it.
const patternRules = `
permanent, perm, permanent position, permanent role
temporary, temp, temporary role, temporary position
temp to perm, temp-to-perm, temporary to permanent
contract, fixed term, fixed-term, fixed term contract, ftc
full time, full-time
part time, part-time
hybrid, hybrid working
remote, fully remote, work from home, wfh
office based, office-based, site based, site-based
`

var patterns = func() *grammar.WordList {
	l := grammar.NewWordList("patterns", grammar.FoldCase(), grammar.LooseSpacing(), grammar.WholeWords())
	if err := l.AddRules(patternRules); err != nil {
		panic(err)
	}
	return l
}()

// Pattern is a work pattern or arrangement, its canonical value as the
// match's made: "Perm" is permanent. "Contract" as a field's label
// states nothing: before a colon, or "type", "length" or "duration", as
// in "Contract: Permanent" or "Contract type: Temp to Perm". Other words
// before a colon are values: "Part-Time: 25 hours per week". Nor is
// "temporary" before a thing that's temporary, not the job: "temporary
// fencing", "temporary works", "temporary accommodation" (roadmap
// 2026-0071).
var Pattern = grammar.MustCompile(`grammar Pattern {
    token TOP { <!before :i contract \s* [ ':' | :i [ type | length | duration ] >> ]> <!before <thing>> @patterns }
    token thing { :i [ temporary | temp ] \s+ :i [ fix | fixes | works | accommodation | fencing | traffic | repair | repairs
                                               | solutions | power | hoarding | barriers | structures | housing | lighting ] >> }
}`, patterns)

// Check names the checks a job can require, a rule for each, as a
// sentence can name several in the same words ("an enhanced child barred
// list DBS"): facts.Checks reads each rule on its own.
var Check = grammar.MustCompile(`
grammar Check {
    token TOP { <dbs> | <barred> | <work> | <references> | <clearance> | <age> | <overseas> | <drugs> | <sponsorship> }

    # A level can come before the scheme, with a few words between, or after.
    token dbs    { [ <lead=.level> [ \s+ <!before <.scheme>> <.word> ]**0..4 \s+ [ '(' \s* ]? ]? <scheme> [ \s* [ '-' | ':' | '(' ]? \s* <trail=.level> ]? }
    token level  { << :i [ enhanced | standard | basic ] >> }
    token word   { <[a..zA..Z'/-]>+ }
    token scheme { << :i [ $<dbs>=[ DBS | CRB | disclosure \s+ [ and | '&' ] \s+ barring ]
                         | $<pvg>=[ PVG | disclosure \s+ scotland ]
                         | $<ni>=[ access \s* NI ] ] >> }

    token barred { << :i barred \s+ lists? >> }

    token work   { << :i [ right \s+ to \s+ [ live \s+ and \s+ ]? work
                         | [ eligible | eligibility | entitled | entitlement | authorised | permitted | permission ] \s+ to \s+ [ live \s+ and \s+ ]? work
                         | work \s+ permit ] >> }

    token references { << :i [ [ reference | referencing ] \s+ checks?
                             | [ satisfactory | professional | suitable | recent | checkable | verifiable | employment | character | two | '2' | positive | excellent | strong ]
                               [ \s+ <!before references? > <.word> ]**0..4 \s+ references?
                             | references \s+ [ will \s+ be \s+ [ required | requested | sought | taken ] | are \s+ required | required ]
                             | [ satisfactory \s+ ]? referencing ] >> }

    token clearance { << :i [ $<level>=[ SC | DV | CTC | BPSS | NPPV ] \d? [ \s* [ '/' | or | and ] \s* [ SC | DV | CTC ] ]? \s+ [ level \s+ ]? [ security \s+ ]? [ clear | cleared | clearance | clearances | check | checks | vetting ]
                              | security \s+ [ clear | cleared | clearance | clearances | vetting ]
                              | $<level>=[ BPSS | NPPV ] \d?
                              | $<police>=[ police \s+ vetting ] ] >> }

    token age    { << :i [ [ aged? \s+ | over \s+ [ the \s+ age \s+ of \s+ ]? | at \s+ least \s+ | minimum \s+ age \s+ [ of \s+ | is \s+ ]? | be \s+ ] [ over \s+ | at \s+ least \s+ ]? <years>
                           [ \s* [ '+' | [ years | yrs ] [ \s+ [ old | of \s+ age ] ]? ] ]? [ \s+ [ or | and ] \s+ [ over | above | older ] ]?
                         | <years> \s* [ '+' | [ [ years | yrs ] \s+ [ [ old | of \s+ age ] \s+ ]? ]? [ or | and ] \s+ [ over | above | older ] ] ] }
    token years  { <!after <[\d.,£]>> [ '16' | '17' | '18' | '19' | '20' | '21' | '22' | '23' | '25' ] <!before <[.,]>? \d > }

    token overseas { << :i [ overseas \s+ [ police | criminal ] [ \s+ <.word> ]**0..2 | certificates? \s+ of \s+ good \s+ conduct ] }

    token drugs  { << :i drugs? [ \s* [ and | '&' | '/' | or ] \s* alcohol ]? \s+ [ test | tests | testing | tested | screen | screening | screenings ] >> }

    token sponsorship { << :i [ [ visa | visas ] \s+ sponsorship | sponsorship | sponsor >> ] }
}`)

// Schedule is days and times of work: a range of days, with times or
// not, a range of times on its own, or a rota. A bare range of hours,
// "8-4", is a time only after a range of days.
//
// Its other rules are for telling a line that states a schedule, as
// internal/headings does, rather than reading one: clock, a time of day;
// points, a range of times with points ("8.30-3.30"); span, a bare range
// of hours, with a unit after it if it's a count ("2-3 days"); and shift,
// days or nights, with any figure before them. A time starts at a figure
// that isn't inside another, so "Friday7:00am" is a time and "745am" none.
var Schedule = grammar.MustCompile(`
grammar Schedule {
    token TOP   { <days> [ \s* ','? \s* <times> ]? | <times=clocks> | <rota> | <week> }
    token day   { << :i [ monday | tuesday | wednesday | thursday | friday | saturday | sunday
                        | mon | tues | tue | weds | wed | thurs | thur | thu | fri | sat | sun ] >> '.'? }
    token to    { \s* [ '-' | :i to | :i till? | :i until ] \s* }
    token days  { <first=day> <.to> <last=day> | << $<mf>=[ M \s* '-' \s* F ] >> }
    token times { <a=time> <.to> <b=time> }
    token time  { \d ** 1..2 [ <[:.]> \d ** 2 ]? [ \s? :i [ am | pm ] >> ]? }
    token clock { <!after \d> [ \d ** 1..2 [ <[:.]> \d ** 2 ]? \s? :i [ am | pm ] >> | \d ** 1..2 ':' \d ** 2 >> ] }
    token clocks { <a=clock> <.to> <b=time> }
    token rota  { <!after \d> \d+ \s* [ :i [ days? | nights? ] \s* ]? :i on [ \s* <[,/&-]> ]? \s*
                  \d+ \s* [ :i [ days? | nights? ] \s* ]? :i off >> }
    token points { <!after \d> \d ** 1..2 '.' \d ** 2 <.to> \d ** 1..2 '.' \d ** 2 >> }
    token hour  { $<h>=[ 2 <[0..3]> | <[01]>? \d ] [ <[:.]> \d ** 2 ]? }
    token span  { <!after \d> <a=hour> <.to> <b=hour> >>
                  [ \s* $<unit>=[ :i [ hours? | hrs? | days? | nights? | weeks? | months? | years? | yrs
                                    | sessions? | mins? | minutes ] >> ] | $<unit>='%' ]? }
    token shift { [ $<count>=[ \d \s* ] ]? << :i [ days | nights ] >> }
    token week  { <!after <[\d.]>> [ $<n>=[ \d [ '.' 5 ]? ] | << $<n>=[ :i [ three | four | five | six | seven ] ] ]
                  [ '-' | \s+ ] :i days? [ '-' | \s+ ] [ :i working [ '-' | \s+ ] ]? :i week >>
                  <!before \s+ :i [ in | at | from ] \s+ [ :i the \s+ ]? :i office > }
}`)

// Figure is a long figure, three digits or more, as in a reference
// ("Ref 225682916") or a salary: not a fact itself, but nothing a heading
// has either.
var Figure = grammar.MustCompile(`grammar Figure { token TOP { \d ** 3 \d* } }`)

// Postcode is a UK postcode, as a location: "NE8 1AQ".
var Postcode = grammar.MustCompile(`
grammar Postcode {
    token TOP { << <[A..Z]> ** 1..2 \d [ <[A..Z]> | \d ]? \s* \d <[A..Z]> ** 2 >> }
}`)

// MayHold reports whether line could hold a match of g, one of the fact
// grammars here, by what every match of it has, so that a line that can't
// is skipped without running g: most of an ad's lines are prose with no
// fact in them. It errs towards true, and true for a grammar it doesn't
// know. Each check is kept in step with its grammar, and a test checks it
// never says false for a line g finds a match in:
//
//   - Pay, Hours, Postcode and Figure: a digit, as \d is, any of Unicode's.
//   - Schedule: a digit, a day's first three letters, in any case, or
//     "M" and "F" with a "-", for "M - F", or "day" and "week", for a
//     "four-day week".
//   - Pattern: the first word of one of its phrases, in any case.
func MayHold(g *grammar.Grammar, line string) bool {
	switch g {
	case Pay, Hours, Postcode, Figure:
		return hasDigit(line)
	case Schedule:
		if hasDigit(line) || strings.Contains(line, "M") && strings.Contains(line, "F") && strings.Contains(line, "-") {
			return true
		}
		f := folded(line)
		return containsAny(f, days) || strings.Contains(f, "day") && strings.Contains(f, "week")
	case Pattern:
		return containsAny(folded(line), patternStems)
	}
	return true
}

func hasDigit(s string) bool { return strings.ContainsFunc(s, unicode.IsDigit) }

// days are the first three letters of the days' names, which every name
// Schedule's day rule knows starts with.
var days = []string{"mon", "tue", "wed", "thu", "fri", "sat", "sun"}

// patternStems are the first words of patternRules' phrases, each the
// letters before its first space or hyphen: "temp" for "temp-to-perm".
// LooseSpacing can change what's between a phrase's words, but not its
// first word.
var patternStems = func() []string {
	var stems []string
	for _, phrase := range strings.FieldsFunc(patternRules, func(r rune) bool { return r == ',' || r == '\n' }) {
		stem, _, _ := strings.Cut(strings.TrimSpace(phrase), " ")
		stem, _, _ = strings.Cut(stem, "-")
		if stem != "" && !slices.Contains(stems, stem) {
			stems = append(stems, stem)
		}
	}
	return stems
}()

func containsAny(s string, subs []string) bool {
	return slices.ContainsFunc(subs, func(sub string) bool { return strings.Contains(s, sub) })
}

// folded returns s with each letter that grammar matches to an ASCII
// letter made that letter in lower case. A word list's FoldCase lowers a
// letter ("İ" is "i"), and :i folds it as Unicode's simple case folding
// does (the long s is "s"); the Kelvin sign is "k" either way. It errs
// towards true: the long s matches :i's days, but not the word list.
func folded(s string) string {
	return strings.Map(func(r rune) rune {
		if l := unicode.ToLower(r); l < unicode.MaxASCII {
			return l
		}
		for f := unicode.SimpleFold(r); f != r; f = unicode.SimpleFold(f) {
			if f < unicode.MaxASCII {
				return unicode.ToLower(f)
			}
		}
		return r
	}, s)
}
