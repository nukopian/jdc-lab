package sieve

import (
	"regexp"
	"strings"

	"github.com/nukopian/jdc-lab/internal/chunk"
	"github.com/nukopian/jdc-lab/internal/facts"
	"github.com/nukopian/jdc-lab/internal/grammars"
	"github.com/nukopian/jdc-lab/internal/headings"
	"github.com/nukopian/jdc-lab/internal/score"
	"github.com/nukopian/jdc-lab/internal/sections"
	"github.com/nukopian/jdc-lab/internal/wording"
)

// headsTheRole are the keys of headings the shared stages map to the
// summary whose lines are the role: "The Opportunity" (the maintainer,
// on 2026-12-08: 17 of 23 lines judged under it were the role). The
// sieve's own, so the chunker is unchanged.
var headsTheRole = map[string]bool{"the opportunity": true}

// The rules of the headings step.
const (
	ByHeading = "its heading"
	// ByNotOffered leaves out a line under a benefits heading that offers
	// nothing: a call to apply, or the employer's pitch about itself
	// (roadmap 2026-0109).
	ByNotOffered = "under a benefits heading, a call to apply or the pitch (2026-0109)"
	// ByBenefitsWording places a line under a benefits heading worded as
	// a duty or a requirement by its wording (roadmap 2026-0109).
	ByBenefitsWording = "under a benefits heading, by its wording (2026-0109)"
	ByRoleHeading     = "its heading, which heads the role"
	// ByWording places a line under a summary heading, or an item under
	// a role heading, by how it opens (internal/wording).
	ByWording = "its heading, then its wording"
)

// jobKinds are the kinds of heading whose lines the headings step gives
// their kind: the job's, and the candidate's. The employer's, applying
// and legal headings are left for later steps (D8, D12).
var jobKinds = map[sections.Kind]bool{
	sections.Summary: true, sections.Role: true, sections.Responsibilities: true,
	sections.Requirements: true, sections.Desirable: true, sections.Benefits: true,
	sections.Details: true,
}

// placeByHeading gives a line under a heading of a job's kind that kind,
// in six (D1): the responsibilities are the role's, the desirable the
// requirements'. It places the lines no earlier step did, and the job's
// lines the facts step left without a kind, whatever the ads repeat
// (D5); not the details, the title again, nor a recruiter's lines; nor
// prose under a details heading (chunk.Prose), which says what the job
// is. A heading's kind is the one the shared stages read, so every
// heading they learn to map, the sieve places by too.
func placeByHeading(l *Line, headed bool) {
	switch {
	case !headed || !jobKinds[l.Section]:
	case l.Section == sections.Details && chunk.Prose(l.Text, facts.Find(l.Text)):
		// Prose under a details heading says what the job is, not a term
		// to filter on (roadmap 2026-0070): for the later steps.
	case l.Kind == Job, l.Kind == Uncategorised && l.By == "":
		kind, rule := l.Section, ByHeading
		if l.Section == sections.Summary && headsTheRole[headings.Key(l.Heading)] {
			kind, rule = sections.Role, ByRoleHeading
		}
		// Under a summary heading, a line, or under a role heading, a
		// list's item, that opens as a task, a requirement or a benefit
		// is that, as the chunker reads it ("Overview", then "Manage
		// customer orders…").
		if l.Section == sections.Summary || l.Section == sections.Role && l.item {
			if k, _, ok := wording.Of(l.Text); ok && jobKinds[k] {
				kind, rule = k, ByWording
			}
		}
		// Under a benefits heading, what offers nothing leaves, and a duty
		// or a requirement takes its kind (roadmap 2026-0109).
		if l.Section == sections.Benefits {
			if notOffered(l.Text) {
				kind, rule = chunk.Boilerplate, ByNotOffered
			} else if k, phrase, ok := wording.Of(l.Text); ok && (k == sections.Requirements && !strings.EqualFold(phrase, "minimum") || k == sections.Desirable ||
				k == sections.Responsibilities && !offerAsDuty(l.Text, phrase)) {
				kind, rule = k, ByBenefitsWording
			}
		}
		l.Kind = sections.Kind(score.Six(string(kind)))
		if l.By == "" {
			l.By = rule
		} else {
			l.By += ", " + rule
		}
	}
}

// joinOpening is a line opening by asking the reader to join the
// employer: its pitch, when the pitch cue is in it too.
var joinOpening = regexp.MustCompile(`(?i)^\W*(join|be part of|become part of)\b`)

// notOffered reports whether a line under a benefits heading offers
// nothing: a call to apply ("Ready to Join Us?", "Apply now"), or the
// employer's pitch about itself, speaking of itself or asking the reader
// to join it ("Join one of the UK's most established…"), with nothing
// offered in it; "Award-winning training programme" is an offer (the
// maintainer, 2026-12-11, roadmap 2026-0109).
func notOffered(line string) bool {
	if k, _, ok := wording.Of(line); ok && k == sections.Apply || readyToJoin.MatchString(line) || grammars.Holds(grammars.CueApplying, line) {
		return true
	}
	return grammars.Holds(grammars.CuePitch, line) && !grammars.Holds(grammars.CueOffered, line) && !offerWords.MatchString(line) && !labelledPerk.MatchString(line) &&
		(joinOpening.MatchString(line) || grammars.Holds(grammars.CueSpeaksOfItself, line))
}

// offerOpening are a duty's openings that open an offer as often, under
// a benefits heading: "Support from an education-led consultant",
// "Development opportunities" (2026-0109).
var offerOpening = map[string]bool{
	"support": true, "supporting": true, "provide": true, "providing": true,
	"develop": true, "developing": true, "deliver": true, "delivering": true,
	"lead": true, "plan": true, "planning": true, "review": true, "reviewing": true,
}

// offerWords are an offer's, which keep a line that speaks of the
// employer among the benefits: "we support and encourage development by
// offering ongoing professional training".
var offerWords = regexp.MustCompile(`(?i)\b(offer|offers|offering|offered|training|development|progression|opportunit(y|ies)|discounts?|pension|holiday|leave|bonus|wellbeing|flexib\w*|work-life)\b`)

// labelledPerk is a perk named before its description, the name at most
// five words: "A true team culture - A collaborative…", "Lively culture:
// We believe work should be exciting…" (2026-0109).
var labelledPerk = regexp.MustCompile(`^\W*(\S+\s+){0,4}\S+\s*(-|–|—|:)\s+\S`)

// offerAsDuty reports whether a line under a benefits heading worded as
// a duty, by its opening phrase, is an offer: it opens as offers do
// ("Support from…") or speaks of the reader's own ("Manage your
// shifts…") (2026-0109).
func offerAsDuty(text, phrase string) bool {
	return offerOpening[strings.ToLower(phrase)] && (offerShape.MatchString(text) || offering.MatchString(text)) || yours.MatchString(text)
}

// offerShape is a duty's word followed by what's given, not done: "Support
// from experienced consultants", "Support towards professional
// membership", "Support and mentoring from…", "Support with professional
// memberships", "Develop new skills"; "Lead continuous improvement
// initiatives" and "Supporting with building compliance" are duties (the
// wash-up before v0.13.0).
var offerShape = regexp.MustCompile(`(?i)^\W*(support|development|develop|provide|lead|plan|review)(\s+and\s+\w+)?\s+(from|for|towards|throughout|with|provided|available|to help|when|in the workplace|opportunit)|^\W*develop\s+(\w+\s+)?skills`)

// offering is a line that says it offers or trains: "…by offering ongoing
// professional training".
var offering = regexp.MustCompile(`(?i)\b(offer|offers|offering|offered|training)\b`)

// yours is the reader's own, which makes a duty's wording an offer under
// a benefits heading: "Manage your shifts and timesheets on the go".
var yours = regexp.MustCompile(`(?i)\byour\b`)

// readyToJoin is a closing question asking the reader to join: a call to
// apply.
var readyToJoin = regexp.MustCompile(`(?i)^\W*(are you )?(ready|want|keen|interested) to join (us|our team|the team)\W*$`)
