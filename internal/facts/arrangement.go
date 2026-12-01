package facts

import (
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"
)

// An Arrangement is where a job is worked, as a sentence says it: a fact
// of kind "pattern", remote or hybrid.
type Arrangement struct {
	Fact
	// Choice is that the sentence offers remote or hybrid, either.
	Choice bool
	// Promise is that it only promises some home working.
	Promise bool
}

// What a sentence about where a job is worked is made of (roadmap
// 2026-0047). The other senses of remote and hybrid are endless, "remote
// support", "hybrid vehicles", so these are the job's.
var (
	// Wholly remote, whatever else the sentence says of flexibility.
	wholly = regexp.MustCompile(`(?i)\b(fully|100%|completely|entirely|permanently|purely|full[- ]time)[- ]remote(ly)?\b`)
	// Remote, of the job.
	remote = regexp.MustCompile(`(?i)\bremote[- ](uk[- ]based role|first|role|position|job|contract|opportunity|vacancy|based|basis|working|work\b)|\bwork(ing|s)? (fully |mainly |predominantly )?remotely from\b|\b(is|be|are|role:|working:|location:) (fully )?remote(ly)?\b|\bremote (or|and|&|/) (home|office|on-?site)`)
	// From home, of the job.
	fromHome = regexp.MustCompile(`(?i)\b(you can |you'll |you will |will |to |the |role )?work(ing)?[- ]from[- ]home\b|\bWFH\b|\bhome[- ]?working\b|\bhome[- ]based\b`)
	// Remote set apart, by bars, commas, brackets, dashes or a label: in a
	// line of terms, or after "Location:".
	setApart = regexp.MustCompile(`(?i)(^|[|,/(+;:]\s*|\s--?\s+)((uk|england|nationwide|uk wide|home|fully|flexible) ?[-/ ] ?)?(remote)( uk| \(uk[^)]*\)| working| based)?\s*($|[|,/)(+;!.]|\s--?\s|\s&\s|\swith\s)`)
	// Hybrid, of the job: before what it describes, set apart, or with days.
	hybrid         = regexp.MustCompile(`(?i)\bhybrid[- ](work(ing)?|role|position|model|basis|pattern|arrangements?|job|contract|schedule|policy|remote|office|opportunity|set-?up|flexible|approach|options?|available|home|split|based|week|from|flexib\w*)\b|\bhybrid ?(and|&|/|,|\+) ?flexible\b|\b\d\d% hybrid\b|\bhybrid \d\d[/-]\d\d\b|\boffice ?/ ?hybrid\b|\b(is|be|offers?|on a|location:?|working:?|role:?) (a )?hybrid\b|\bhybrid\b[^.]{0,25}\b(days?|office|home|on-?site|per week)\b`)
	hybridSetApart = regexp.MustCompile(`(?i)(^|[|,/(+;:]\s*|\s--?\s+)(([a-z]+|uk) ?[-/ ] ?)?hybrid( uk| working)?\s*($|[|,/)(+;!.]|\s--?\s|\s&\s|\sor\s|\swith\s|\sin\s)`)

	// Other senses, taken out of a sentence before it's read.
	otherSense = regexp.MustCompile(`(?i)\bremote and on-?site (monitor\w*|support|technical|commission\w*)|\bon-?site (and|or) remote (monitor\w*|support|technical|commission\w*)|\bremotely with our clients|\bremote (and|or) hybrid working technolog\w*|\bhome-based (sessions?|tuition)|\bremote(ly)? (support|access|monitor\w*|gp|doctors?|diagnos\w*|desktop|packs?|control\w*|sites?|locations?|areas?|technical|assist\w*|connect\w*|teams?|work technology|environments?|signal\w*|settings?|meetings?|consult\w*|learn\w*|teach\w*|handpiece|sensing|and pendant|healthcare|services?|access|deliver\w*|onboard\w*|training|handling|or logistic\w*)\b|#LI-\w+|\bhybrid (and|&|or|/) ?(electric|ev\b|plug|full)|\bhybrid[- ](vehicles?|cars?|electric|cloud|engines?|technolog\w*|infrastructure|identity|systems?|technicians?|training|bikes?|trucks?|hgv|heat|drives?|mobile|apps?|integration|projects?|solutions?|air|electrics?)\b|\b(electric|ev|bev|petrol|diesel|phev)s? ?(and|&|or|/|,) ?hybrids?\b|\bhome[- ]based (care|nursing|carers?|support|learning|therap\w*|visits?|services?|exercise|treatment|staff|teams?|workers|employees)\b|\btravel (advis\w*|agen\w*|consultan\w*|industry|compan\w*|expert\w*|insurance|sales|sector|specialist\w*|business|professional\w*)\b|\bwork(ing)? from home (equipment|allowance|set-?up)\b|\bPost Office\b|\b(Microsoft|MS) Office\b|\bOffice ?365\b`)

	// Not this job's.
	notThis = regexp.MustCompile(`(?i)\bno option for\b.*|\b(seeking|looking for|want)( a| an)?( fully)? (hybrid|remote|home).*\bnot\b|\b(no|not|non|don't|do not|doesn't|isn't|is n't|aren't|cannot|can't|never|without|unable)\b[^.;]{0,45}\b(remote|hybrid|wfh|from home|home[- ]?(based|working))|\b(remote|hybrid|from home|home[- ]?working)\b[^.;,]{0,30}\b(is|are|will|can)( not|n't) (be |currently )?(available|possible|offered|considered|an option)|\b(experience|experienced|comfortable|confident|ability|able|skills?|proficien\w*)( \w+){0,4} (in|of|with|to)?( \w+){0,3}( a| an)? ?\b(remote|hybrid|working from home)`)
	// Part of it, by the days, the share or the word.
	part = regexp.MustCompile(`(?i)\b(\d|one|two|three|four|five)( ?[-/]? ?(to |or )?(\d|two|three|four|five))? ?x? ?days?'?\b|\b(a|one|1|\d) days?\b|\bdays? (a|per) week\b|\b\d\d% (of )?(the )?(time |your time )?(is )?(remote|home|office|on-?site|from)|\b(predominantly|mainly|mostly|primarily|largely|partly|partially|part|semi|some|partial|occasional)[- ](remote|home|work(ing)? from home)|\b(mix|blend|combination|balance) of\b|\b(remote|home)( working)? ?(&|and|/|\+) ?(the )?(office|on-?site)|\b(office|on-?site) ?(&|and|/|\+|or) ?(remote|home|wfh)|\bsome (remote|home)`)
	// Visits or travel, however few.
	visits = regexp.MustCompile(`(?i)\btravel(l?ing)?\b|\bvisits?\b|\bon-?site\b|\bsite (work|attendance|inspections?)|\b(client|customer)s?'? (sites?|offices?|premises)|\boffices?\b|\bmeetings?\b|\b(once|twice) (a|per) (week|fortnight|month|quarter|year)|\bweekly\b|\bmonthly\b|\bquarterly\b|\bfield[- ]based\b|\bafter (a |your |the |initial )?(\w+ )?(training|probation|period)|\bcover(ing|s)\b|\bfield\b|\bterritor(y|ies)\b|\bregion(al|ally)?\b|\bpatch\b|\bface[- ]to[- ]face\b|\bin person\b`)
	// No visits: a sentence that says so isn't hybrid for naming them.
	noVisits = regexp.MustCompile(`(?i)\b(no|without|not|never|zero)\b[^.;,]{0,40}\b(travel|visits?|offices?|on-?site|commut\w*|attendance)|\b(office|travel)\b[^.;,]{0,20}\bnot (required|needed)|\baccess to [^.;,]{0,25}\boffices?|\boffices?( access| space)? (is )?(available|optional|if (required|needed|preferred|you))[^.;,]*`)
	// A choice of the two.
	choice = regexp.MustCompile(`(?i)\b(remote(ly)?|home[- ]based|wfh|home)( working| role)? ?(/|\||or|and|&|,|\+) ?hybrid\b|\bhybrid( working)? ?(/|\||or|and|&|,|\+) ?((flexible|fully|home|field[- ]based) ?(/|and|or|,)? ?)?(remote|wfh|home)\b|\bhybrid, flexible and remote\b`)
	// A promise of some of it.
	promise = regexp.MustCompile(`(?i)\b(options?|flexib\w*|opportunit\w+|possibility|potential|allowed|allows?|chance|ability)( \w+){0,6} (work(ing)? from home|remote(ly)?|wfh|home[- ]?working|hybrid)\b|\b(remote|home|from home|hybrid)([- ]working)? (options?|possible|considered|opportunities|flexibility|is available|available|days)\b|\bflexible[ /]+(remote|home)|\b(remote|home)[- ]?working\b[^.;]{0,25}\bopportunities|\bflexib\w*\b[^.;]{0,30}\binc\w*\.? (wfh|home|work)`)
)

// mayArrange reports whether lower, a text in lower case, has a word an
// arrangement needs.
func mayArrange(lower string) bool {
	return slices.ContainsFunc(arrangementWords, func(w string) bool { return strings.Contains(lower, w) })
}

var arrangementWords = []string{"remote", "hybrid", "wfh", "from home", "home-based", "home based", "home working", "home-working", "homeworking"}

// MayArrange reports whether a line may say where a job is worked, to
// spare one that can't being split into sentences.
func MayArrange(line string) bool { return !skipLines || mayArrange(strings.ToLower(line)) }

// Arrangements returns where a sentence says the job is worked. Remote is
// with nothing required on site; hybrid, some of each, remote with travel
// or visits, said by its "remote" value, or a promise of home working;
// and a choice of the two is both.
func Arrangements(sentence string) []Arrangement {
	if skipLines && !mayArrange(strings.ToLower(sentence)) {
		return nil
	}
	s := otherSense.ReplaceAllString(sentence, " ~ ")
	locOf := func(res ...*regexp.Regexp) []int {
		for _, re := range res {
			if loc := re.FindStringIndex(s); loc != nil {
				return loc
			}
		}
		return nil
	}
	away := locOf(wholly, remote, setApart, fromHome)
	both := locOf(hybrid, hybridSetApart)
	if pair := choice.FindStringIndex(s); pair != nil {
		both = pair
		if away == nil {
			away = pair
		}
	}
	if away == nil && both == nil && part.MatchString(s) {
		// "2 days' remote per week": the days make it the job's.
		away = locOf(remoteWord)
	}
	if away == nil && both == nil && promise.MatchString(s) {
		away = locOf(remoteWord)
	}
	if away == nil && both == nil || notThis.MatchString(s) {
		return nil
	}
	loc := away
	if loc == nil {
		loc = both
	}
	made := func(v map[string]string) Arrangement {
		text := strings.Trim(s[loc[0]:loc[1]], " |,/()+;:-!.&")
		return Arrangement{Fact: Fact{Kind: "pattern", Text: text, Values: v, From: utf8.RuneCountInString(s[:loc[0]])}}
	}
	isHybrid := func() []Arrangement { return []Arrangement{made(map[string]string{"value": "hybrid"})} }
	goes := visits.MatchString(visitless(s))
	switch {
	case part.MatchString(s):
		if fiveOnSite.MatchString(s) && both == nil {
			return nil
		}
		return isHybrid()
	case choice.MatchString(s) && !goes:
		a, b := made(map[string]string{"value": "remote"}), made(map[string]string{"value": "hybrid"})
		a.Choice, b.Choice = true, true
		return []Arrangement{a, b}
	case away != nil && promise.MatchString(s) && !wholly.MatchString(s):
		a := made(map[string]string{"value": "hybrid"})
		a.Promise = true
		return []Arrangement{a}
	case both != nil:
		return isHybrid()
	case goes:
		return []Arrangement{made(map[string]string{"value": "hybrid", "remote": "with visits"})}
	}
	return []Arrangement{made(map[string]string{"value": "remote"})}
}

// OnSite reports whether a sentence says the job needs its worker
// somewhere: travel, visits, customers' sites or homes, or on site. It's
// asked of the rest of an ad that says it's remote or home-based. days is
// that it gives the days of it, as a hybrid job does.
func OnSite(sentence string) (needed, days bool) {
	if officeDays.MatchString(sentence) {
		return true, true
	}
	s := visitless(otherSense.ReplaceAllString(sentence, " ~ "))
	return onSite.MatchString(notTravel.ReplaceAllString(s, " ")), false
}

// officeDays matches days in the office, or on site.
var officeDays = regexp.MustCompile(`(?i)\b(office|on-?site)\b[^.;]{0,25}\b(\d|one|two|three|four)( ?(-|to|or) ?\d)? days?\b|\b(\d|one|two|three|four)( ?(-|to|or) ?\d)? days?\b[^.;]{0,30}\b(office|on-?site)\b`)

var onSite = regexp.MustCompile(`(?i)\bfield[- ](sales|based|role)|\b(customers?|clients?|students?|patients?|properties)'?s? (sites?|homes?|premises|offices?)|\bsite[- ](visits?|inspections?|surveys?|work|meetings?)\b|\btravel(l?ing)?\b|\bvisit(s|ing)? (clients?|customers?|sites?|propert\w+|schools?|the office|hq)|\b(company )?van\b|\bbreakdowns?\b|\bterritory\b|\bon-?site\b|\bon site\b|\bface[- ]to[- ]face\b|\bin[- ]person\b|\b(own|access to a) (vehicle|car|transport)\b|\bmileage\b|\bHQ\b|\boperat(e|ing) (across|throughout)\b|\boffice[- ]based\b|\bcommut(e|able|ing)\b`)

// notTravel is travel that isn't the job's: a perk, a trade or a pass.
var notTravel = regexp.MustCompile(`(?i)\bon-?site (support|engineers?|teams?|gym|parking|staff|facilities|canteen)|\btravel (insurance|discounts?|loan|pass|scheme|perks?|benefits?|season|tickets?|cover|and (tourism|hospitality|leisure|shopping)|technology|tech|products?|bookings?)\b|\b(discounts?|offers?|savings|deals|free|money off|retail|shopping|leisure|gym|cinema|dining)\b[^.;]{0,60}\btravel\b|\b(season ticket|cycle to work|bike)\b[^.;]{0,40}\btravel\b|\b(no|without|less|avoid)( \w+){0,2} (commut\w*|travel\w*)`)

var (
	remoteWord = regexp.MustCompile(`(?i)\bremote(ly)?\b|\bfrom home\b|\bat home\b|\bWFH\b`)
	fiveOnSite = regexp.MustCompile(`(?i)\b(5|five) days?\b`)
)

// NotRemote reports whether a sentence says the job isn't remote.
func NotRemote(sentence string) bool {
	return (!skipLines || mayArrange(strings.ToLower(sentence))) && refusal.MatchString(otherSense.ReplaceAllString(sentence, " ~ ")) && !wholly.MatchString(sentence)
}

// refusal matches what says a job isn't remote, whoever else is.
var refusal = regexp.MustCompile(`(?i)\b(no|not|isn't|don't|without)\b[^.;]{0,45}\b(remote|from home|home[- ]?working)|\bno option for\b.*\bremote|\b(seeking|looking for|want)( a| an)?( fully)? (hybrid|remote).*\bnot\b`)

// visitless returns s without what it says isn't required of travel or
// the office.
func visitless(s string) string { return noVisits.ReplaceAllString(s, " ") }
