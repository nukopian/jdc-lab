package facts

import (
	"cmp"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/nukopian/grammar"

	"github.com/nukopian/jdc-lab/internal/grammars"
)

// A checkRule reads one kind of check from a sentence: the rule of the
// Check grammar that names it, the words a sentence that names it holds
// one of, in lower case, the values of a match, or nil if it isn't one
// after all, and the words that mean this check is something else.
type checkRule struct {
	rule   string
	stems  []string
	values func(m grammar.Match, sentence string) map[string]string
	not    *regexp.Regexp
}

// checkRules are the checks a job can require (roadmap 2026-0062).
var checkRules = []checkRule{
	{"dbs", []string{"dbs", "crb", "disclosure", "pvg", "access ni", "accessni"}, dbsOf,
		regexp.MustCompile(`(?i)\bDBS compliance\W*$`)},
	{"barred", []string{"barred"}, named("barred list"), nil},
	{"work", []string{"right to", "eligib", "entitle", "permi", "authoris"}, named("right to work"), nil},
	{"references", []string{"referenc"}, named("references"),
		regexp.MustCompile(`(?i)cross[- ]referenc|for reference|reference number|references? (to|from) (customers|clients|suppliers)|tenant|landlord`)},
	{"clearance", []string{"clear", "bpss", "nppv", "vetting", "check"}, clearanceOf,
		regexp.MustCompile(`(?i)^\W*security clearance\W*$|\bclick\b|\blink\b`)},
	{"age", []string{"16", "17", "18", "19", "20", "21", "22", "23", "25"}, ageOf, nil},
	{"overseas", []string{"overseas", "good conduct"}, named("overseas police"), nil},
	{"drugs", []string{"drug"}, named("drug test"),
		regexp.MustCompile(`(?i)\b(patients?|prisoners?|clients?|service users?|laborator|pharma|clinical trial)`)},
	{"sponsorship", []string{"sponsor"}, sponsorshipOf, nil},
}

// named returns a checkRule's values for a check with a name and nothing
// more.
func named(check string) func(grammar.Match, string) map[string]string {
	return func(grammar.Match, string) map[string]string { return map[string]string{"check": check} }
}

func dbsOf(m grammar.Match, _ string) map[string]string {
	v := map[string]string{"check": "DBS"}
	switch {
	case m.Get("scheme").Get("pvg").Defined():
		v["check"] = "PVG"
	case m.Get("scheme").Get("ni").Defined():
		v["check"] = "AccessNI"
	}
	if l := cmp.Or(m.Get("lead").Text(), m.Get("trail").Text()); l != "" {
		v["level"] = strings.ToLower(l)
	}
	return v
}

func clearanceOf(m grammar.Match, _ string) map[string]string {
	v := map[string]string{"check": "security clearance"}
	if l := m.Get("level").Text(); l != "" {
		v["level"] = strings.ToUpper(l)
	}
	if m.Get("police").Defined() {
		v["level"] = "police"
	}
	return v
}

// notAge matches a sentence whose ages are someone else's, or whose years
// aren't an age: pupils, people cared for, experience, a firm's years.
var notAge = regexp.MustCompile(`(?i)household|famil(y|ies)|dependants?|pupil|student|child|young (people|person|adult)|resident|service user|individuals? (aged|over)|adults? aged|supporting|(years?|yrs)'?( of)?( \w+){0,3} (experience|service|trading|history|heritage|business|driving)|\b(for|of) over \d|established|team of|over (16|17|18|19|20|21|22|23|25) (years|countr|locations|sites|stores|offices|brands|employees|staff|people|different|days|hours|schools)|\b(days|hours|weeks|months|minutes|miles)\b|age range|discounts?`)

// askedOfYou matches a sentence that asks something of the candidate.
var askedOfYou = regexp.MustCompile(`(?i)\b(must|applicants?|candidates?|you|you'll|required|need|requirement|minimum age|essential|only|due to|drivers?|eligible|be (over|aged|at least|1[68]|2\d))\b`)

// beOver matches a sentence that opens by asking an age, whoever else it
// speaks of.
var beOver = regexp.MustCompile(`(?i)^\W*((you|applicants|candidates) )?(must )?be (over|aged|at least|\d\d)\b`)

func ageOf(m grammar.Match, sentence string) map[string]string {
	if notAge.MatchString(sentence) && !beOver.MatchString(sentence) {
		return nil
	}
	if !askedOfYou.MatchString(sentence) && len(strings.Fields(sentence)) > 6 {
		return nil
	}
	return map[string]string{"check": "minimum age", "min": m.Get("years").Text()}
}

// visa matches what makes a sentence about sponsorship about a visa's,
// not an event's; refused, that it isn't offered, or isn't to be needed.
var (
	visa    = regexp.MustCompile(`(?i)\bvisa|\bright to work|\bwork permit|\bskilled worker|\bapplicants?\b|\bcandidates?\b|\brole\b|\bposition\b|\bvacancy\b|\bimmigration|\blicen[cs]e|\b(offer|provide|available|consider|require|requiring|accept)`)
	refused = regexp.MustCompile(`(?i)\b(no|not|unable|cannot|can't|can not|don't|doesn't|without|unfortunately|unavailable|isn't|aren't)\b`)
)

func sponsorshipOf(_ grammar.Match, sentence string) map[string]string {
	if !visa.MatchString(sentence) && len(strings.Fields(sentence)) > 4 || !refused.MatchString(sentence) {
		return nil
	}
	return map[string]string{"check": "sponsorship", "offered": "no"}
}

// Words that make a sentence's checks something other than what the job
// requires (roadmap 2026-0062's D2).
var (
	// The job's work: what it carries out or manages for others.
	theWork = regexp.MustCompile(`(?i)^\W*(to )?(assist|support|help)?(ing)?( with| in)?( the)? ?(carry(ing)? out|conduct(ing)?|manag(e|ing)|process(ing)?|administer(ing)?|coordinat(e|ing)|co-ordinat(e|ing)|complet(e|ing) (all )?(pre|right|reference|compliance|onboard)|ensur(e|ing)|maintain(ing)?|monitor(ing)?|oversee(ing)?|review(ing)?|verify(ing)?|track(ing)?|perform(ing)?|undertak(e|ing) (pre|right|reference|compliance|vetting)|request(ing)?|chas(e|ing)|collect(ing)?|obtain(ing)? (and|references)|handl(e|ing)|updat(e|ing)|creat(e|ing)|prepar(e|ing)|organis(e|ing)|arrang(e|ing)|check(ing)?|deliver(ing)?|lead(ing)?|screen(ing)?)\b`)
	// A benefit: a check that's paid for.
	aBenefit = regexp.MustCompile(`(?i)\b(free|paid|funded|discounted|complimentary|reimburs\w+|cost of|fee|refund\w*|cover\w* the|pay for)\b[^.]{0,30}\b(DBS|CRB|PVG|checks?|medical)|\b(DBS|CRB|PVG)\b[^.]{0,25}\b(paid|funded|free|reimburs\w+|refund\w*|covered|costs?)\b`)
	// Required all the same, whoever pays for it, or however little it's
	// asked for at the start.
	asRequired = regexp.MustCompile(`(?i)\brequired\b|\bmust\b|\bsubject to\b|\bconditional (up)?on\b`)
	// Knowledge, or experience, of a check.
	knowing = regexp.MustCompile(`(?i)\b(knowledge|understanding|awareness|experience|familiar\w*|training) (of|in|with|around|on)\b[^.,;]{0,40}\b(DBS|right to work|referenc\w*|vetting|security clearance|BPSS|drug|sponsorship|safeguarding)`)
	// Only desirable.
	desirable = regexp.MustCompile(`(?i)\b(desirable|advantage\w*|advantageous|preferred|preferable|preferably|beneficial|ideally|a plus|a bonus|nice to have|would be helpful|not essential)\b`)
	// Not required.
	notRequired = regexp.MustCompile(`(?i)\b(no|not|without)( an?| any| the)?( enhanced| basic| valid| current)? (DBS|CRB|PVG|security clearance|references?|checks?)\b|\b(DBS|CRB|PVG|clearance|references?|checks?)( check)?s?( is| are)? not (required|needed|necessary)`)
	// Perhaps, for every check of the sentence: "may" in lower case, as
	// "May" is a month.
	perhaps = regexp.MustCompile(`\bmay (also )?(be|involve|include|need|require|have|apply)\b|\bmight\b|(?i:\bdepend(ing|ent) (up)?on\b|\b(some|certain) (roles|positions|placements|posts|jobs)\b|\bwhere required by|\bcould be (required|asked|subject))`)
	// Perhaps, for the check just before: "overseas police clearance (if
	// applicable)"; or just after: "where applicable, overseas …".
	ifSo = regexp.MustCompile(`(?i)\(?\b(if|where|when|as) (applicable|appropriate|relevant|necessary|required|needed|requested)\b( by [\w ]{1,20})?\)?`)
)

// Checks returns the checks a sentence says the job requires, each a fact
// of kind "check", in the order they come in it. It's for a sentence,
// not a line, as what the rest of it says can make a check the job's own
// work, a benefit, or only perhaps required.
func Checks(sentence string) []Fact {
	if !CheckedLine(sentence) {
		return nil
	}
	return checksIn(sentence, strings.ToLower(sentence))
}

// CheckedLine reports whether a line may hold a check, by the words its
// rules need, to spare a line that can't being split into sentences.
func CheckedLine(line string) bool {
	if !skipLines {
		return true
	}
	if !opens(line) {
		return false
	}
	lower := strings.ToLower(line)
	return slices.ContainsFunc(checkRules, func(r checkRule) bool { return r.may(lower) })
}

// opens reports whether a word of line opens as one a check needs does,
// in one pass over it: most lines have none, and looking for each of the
// rules' words in each of those took most of the time checks take.
func opens(line string) bool {
	var key uint32 // the first four letters or figures of the word, in lower case
	n := 0         // how many of them
	for i := range len(line) + 1 {
		var b byte
		if i < len(line) {
			b = line[i]
		}
		if b >= 'A' && b <= 'Z' {
			b += 'a' - 'A'
		}
		if letter := b >= 'a' && b <= 'z'; letter || b >= '0' && b <= '9' {
			// A figure ends where letters start: "25yrs".
			if letter && n == 2 && line[i-1] <= '9' && openings[key] {
				return true
			}
			if n < 4 {
				key = key<<8 | uint32(b)
			}
			n++
			if n == 4 && openings[key] {
				return true
			}
			continue
		}
		if n > 0 && n < 4 && openings[key] {
			return true
		}
		key, n = 0, 0
	}
	return false
}

// openings are the first letters, four at most, of the checkRules' stems,
// and of the ages, as opens makes them a key. "Conduct" is for "good
// conduct", as "good" opens too many lines, and "check" for "SC check".
var openings = func() map[uint32]bool {
	m := map[uint32]bool{}
	for _, w := range []string{"dbs", "crb", "pvg", "disc", "acce", "barr", "righ", "elig", "enti", "perm", "auth",
		"refe", "clea", "chec", "bpss", "nppv", "vett", "over", "cond", "drug", "spon",
		"16", "17", "18", "19", "20", "21", "22", "23", "25"} {
		var key uint32
		for i := range len(w) {
			key = key<<8 | uint32(w[i])
		}
		m[key] = true
	}
	return m
}()

// may reports whether lower, a text in lower case, has a word r needs;
// for an age, whose word is a figure, what makes the figure one, too.
func (r checkRule) may(lower string) bool {
	has := func(words []string) bool {
		return slices.ContainsFunc(words, func(s string) bool { return strings.Contains(lower, s) })
	}
	return has(r.stems) && (r.rule != "age" || has(ageWords))
}

var ageWords = []string{"over", "age", "least", "older", "above", "+", "be 1", "be 2"}

// checksIn returns the checks of a sentence, and lower, it in lower case.
func checksIn(sentence, lower string) []Fact {
	var fs []Fact
	asked := false // the sentence's cues are looked for once, if it names a check
	for _, r := range checkRules {
		if skipLines && !r.may(lower) {
			continue
		}
		ms := grammars.Check.FindAllNative(sentence, grammar.Rule(r.rule), grammar.Outermost())
		if len(ms) == 0 {
			continue
		}
		if !asked {
			asked = true
			if theWork.MatchString(sentence) || knowing.MatchString(sentence) ||
				!asRequired.MatchString(sentence) && (aBenefit.MatchString(sentence) || desirable.MatchString(sentence)) || notRequired.MatchString(sentence) || perhaps.MatchString(sentence) {
				return nil
			}
		}
		if r.not != nil && r.not.MatchString(sentence) {
			continue
		}
		for _, m := range ms {
			v := r.values(m, sentence)
			if v == nil {
				continue
			}
			f := fact("check", m, v)
			if !conditional(sentence, f) {
				fs = append(fs, f)
			}
		}
	}
	slices.SortStableFunc(fs, func(a, b Fact) int { return cmp.Compare(a.From, b.From) })
	return fs
}

// joined matches what's between a check and an "if applicable" that starts
// on the next ("references and if requested, a DBS check").
var joined = regexp.MustCompile(`(?i)\b(and|or|plus)\W*$`)

// conditional reports whether the check f, in sentence, is required only
// if it applies: an "if applicable" just after it, or just before it and
// after a comma.
func conditional(sentence string, f Fact) bool {
	runes := []rune(sentence)
	after := string(runes[min(len(runes), f.From+utf8.RuneCountInString(f.Text)):])
	if loc := ifSo.FindStringIndex(after); loc != nil && loc[0] <= 20 && !strings.ContainsAny(after[:loc[0]], ",;") && !joined.MatchString(after[:loc[0]]) {
		return true
	}
	before := string(runes[:f.From])
	if locs := ifSo.FindAllStringIndex(before, -1); len(locs) > 0 {
		last := locs[len(locs)-1]
		return len(before)-last[1] <= 20
	}
	return false
}
