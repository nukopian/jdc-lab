package sieve

import (
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/nukopian/jdc-lab/internal/chunk"
	"github.com/nukopian/jdc-lab/internal/facts"
	"github.com/nukopian/jdc-lab/internal/grammars"
	"github.com/nukopian/jdc-lab/internal/sentences"
)

// The rules of the facts step, by which a line is placed or, for a
// recruiter's, left.
const (
	ByPay      = "pay"
	ByHours    = "hours"
	BySchedule = "schedule"
	ByPostcode = "postcode"
	ByPattern  = "work pattern"
	// ByRangeAtTop is a range of contracts near the ad's top: the job's
	// choice of them ("Temporary or Permanent"), not an agency's range.
	ByRangeAtTop = "contracts near the top"
	// ByRecruiter leaves a line uncategorised: its facts are in a
	// recruiter's notice or account of itself, or a range of contracts.
	ByRecruiter = "a recruiter's notice or range"
)

// ofOnePhrase returns a sentence's facts fs without a "contract" pattern
// that only ends another pattern's phrase, as the grammar reads
// "permanent contract" as two patterns, permanent and contract, which
// would make it a range of two (chunk.ContractKinds).
func ofOnePhrase(sentence string, fs []facts.Fact) []facts.Fact {
	runes := []rune(sentence)
	return slices.DeleteFunc(fs, func(f facts.Fact) bool {
		return f.Kind == "pattern" && strings.EqualFold(f.Values["value"], "contract") &&
			f.From <= len(runes) && grammars.Holds(grammars.CueQualified, string(runes[:f.From]))
	})
}

// placeByFacts places a line by the job's facts read in it, as D4 says:
// pay, hours, schedules and postcodes mark it the job's, but for money
// that's a referral reward or turnover, a company's legal address (see
// company), and hours or a schedule that are
// a time to reply or to call (the grammars' notTheJobs cue); a work pattern does,
// unless it names a range of contracts away from the ad's top (top), or
// is "contract" not said of the job (the grammars' ofTheJob cue); a
// permanent pattern only offered doesn't, nor any in a sentence of the
// right to work or sponsorship (D17), and "contract" ending another
// pattern's phrase is part of it (see ofOnePhrase). No fact of a line
// with a recruiter's notice or account of itself (chunk.AgencyNotice, and
// the grammars' flexibility cue) is the job's. A line of the job's facts is details if it's only
// facts (chunk.FactLine), and the job's otherwise, its kind for a later
// step.
func placeByFacts(l *Line, top bool) {
	var by []string
	recruiter := false
	ss := sentences.Split(l.Text)
	// The facts first: the cues are asked only of a line holding one,
	// which most don't, and they cost far more than reading facts.
	found := make([][]facts.Fact, len(ss))
	any := false
	for i, s := range ss {
		found[i] = facts.Find(s)
		any = any || len(found[i]) > 0
	}
	if !any {
		return
	}
	// A line that opens by framing the job ("We're looking for an
	// ambitious Recruitment Consultant to join our growing Temporary
	// Staffing Division…") is the job's, whatever recruiting it names in
	// passing (the maintainer, 2026-12-10).
	framing := framesTheJob.MatchString(l.Text)
	notice := !framing && slices.ContainsFunc(ss, func(s string) bool { return chunk.AgencyNotice(s) || grammars.Holds(grammars.CueFlexibility, s) })
	var all []facts.Fact
	for i, s := range ss {
		fs := found[i]
		if len(fs) == 0 {
			continue
		}
		fs = ofOnePhrase(s, chunk.WithoutOffered(s, fs))
		if aboutRightToWork(s) && (strings.Contains(strings.ToLower(s), "sponsor") || grammars.Holds(grammars.CueRightToWork, s)) {
			// Of the candidate's right to work, or sponsorship: its
			// "permanent" or "full" is the right's, not the job's (D17).
			fs = slices.DeleteFunc(fs, func(f facts.Fact) bool { return f.Kind == "pattern" })
		}
		// A pattern's word qualifying a career, training or a course, not
		// the job ("an office-based career", "hybrid training"), or naming
		// an agency ("Example Permanent Recruitment for…") (2026-0110).
		fs = slices.DeleteFunc(fs, func(f facts.Fact) bool {
			if f.Kind != "pattern" {
				return false
			}
			at := factAt(s, f)
			after := s[min(at+len(f.Text), len(s)):]
			return notThePattern.MatchString(after) && !titleAfter.MatchString(after) || agencyNamed.MatchString(s[at:])
		})
		if spans := agencyKind.FindAllStringIndex(s, -1); spans != nil {
			// "a temp education agency": the pattern names the agency's
			// kind, not the job's (roadmap 2026-0108).
			fs = slices.DeleteFunc(fs, func(f facts.Fact) bool {
				if f.Kind != "pattern" {
					return false
				}
				at := factAt(s, f)
				return slices.ContainsFunc(spans, func(sp []int) bool { return at >= sp[0] && at < sp[1] })
			})
		}
		if grammars.Holds(grammars.CueLaterPermanent, s) {
			fs = slices.DeleteFunc(fs, func(f facts.Fact) bool {
				return f.Kind == "pattern" && strings.EqualFold(f.Values["value"], "permanent")
			})
		}
		all = append(all, fs...)
		if notice && len(fs) > 0 {
			recruiter = true // a recruiter's notice or account of itself, in the line: none of its facts are the job's
			continue
		}
		contracts := chunk.ContractKinds(fs)
		if contracts == 1 && supplyRange.MatchString(s) {
			// "daily supply, long term and permanent opportunities": an
			// agency's range, though it names one kind of contract
			// (roadmap 2026-0101).
			contracts = 2
		}
		for _, f := range fs {
			rule := ""
			switch f.Kind {
			case "pay":
				if !chunk.NotPay(s) {
					rule = ByPay
				}
			case "hours":
				if !grammars.Holds(grammars.CueNotTheJobs, s) {
					rule = ByHours
				}
			case "schedule":
				if !grammars.Holds(grammars.CueNotTheJobs, s) {
					rule = BySchedule
				}
			case "location":
				if !grammars.Holds(grammars.CueCompany, s) {
					rule = ByPostcode
				}
			case "pattern":
				switch {
				case contracts >= 2 && !top && !framing:
					recruiter = true
				case contracts >= 2:
					rule = ByRangeAtTop
				case strings.EqualFold(f.Values["value"], "contract") && !grammars.Holds(grammars.CueOfTheJob, s):
					// "contract" not said of the job: a word of the duties
				default:
					rule = ByPattern
				}
			}
			if rule != "" {
				l.Facts = append(l.Facts, f)
				if !slices.Contains(by, rule) {
					by = append(by, rule)
				}
			}
		}
	}
	switch {
	case len(by) > 0:
		l.By = strings.Join(by, ", ")
		l.Kind = Job
		lineFacts := all
		if len(ss) > 1 {
			lineFacts = facts.Find(l.Text) // where they are in the line, which FactLine reads
		}
		if chunk.FactLine(l.Text, lineFacts) {
			l.Kind = "details"
		}
	case recruiter:
		l.By = ByRecruiter
	}
}

// supplyRange matches a list of the kinds of work an agency offers that
// names supply or a term beside permanent work, in the plural:
// "daily supply, long term and permanent opportunities", "short-term,
// long-term and permanent roles" (roadmap 2026-0101).
var supplyRange = regexp.MustCompile(`(?i)\b(?:supply|day[- ]to[- ]day|short[- ]term|long[- ]term)\b[^.;]{0,60}(?:,|\band\b|\bor\b|/)[^.;]{0,30}\bperm(?:anent)?\b[^.;]{0,20}\b(?:opportunities|roles|positions|posts|vacancies|placements|assignments|jobs|work)\b|\bperm(?:anent)?\b[^.;]{0,30}(?:,|\band\b|\bor\b|/)[^.;]{0,30}\b(?:supply|short[- ]term|long[- ]term)\b[^.;]{0,20}\b(?:opportunities|roles|positions|posts|vacancies|placements|assignments|jobs|work)\b`)

// framesTheJob matches a line that opens by framing the job: "We're
// looking for…", "We are recruiting…", "We are seeking…".
var framesTheJob = regexp.MustCompile(`(?i)^\W*we(?:'re| are) (?:looking (?:for|to (?:recruit|connect with|appoint))|recruiting|seeking|hiring)\b`)

// agencyKind is a work pattern's word naming the kind of an agency or a
// recruiter, not the job: "a temp education agency", "permanent
// recruitment specialists"; but "a permanent Recruitment Consultant" is
// the job's (roadmap 2026-0108).
var agencyKind = regexp.MustCompile(`(?i)\b(temp|temporary|permanent|perm|contract|interim)\s+([\w&-]+\s+){0,2}(agency|agencies|employment business|(recruitment|staffing)\s+(agency|agencies|specialists?|business|company|firm))\b`)

// factAt returns where a fact's text starts in s, in bytes: from its own
// place (From, in characters), as the same words can come twice ("a
// permanent recruitment agency. This post is permanent.").
func factAt(s string, f facts.Fact) int {
	at := 0
	for n := f.From; n > 0 && at < len(s); n-- {
		_, w := utf8.DecodeRuneInString(s[at:])
		at += w
	}
	if j := strings.Index(s[at:], f.Text); j >= 0 {
		at += j
	}
	return at
}

// notThePattern follows a pattern's word that qualifies something else
// than the job: a career, training, learning or a course (roadmap
// 2026-0110).
var notThePattern = regexp.MustCompile(`(?i)^[\s-]*(career|careers|training|learning|course|courses|programme|qualification|qualifications)\b`)

// titleAfter is a job's title or the job itself after such a word: "a
// full-time training role", "a part-time Course Leader", "a temporary
// programme coordinator post" (the mini wash-up before v0.13.1).
var titleAfter = regexp.MustCompile(`(?i)^[\s-]*\w+\s+(role|post|position|job|vacancy|coordinator|co-ordinator|assistant|tutor|leader|lead|officer|manager|administrator|instructor|advisor|adviser|consultant|specialist|support|assessor|developer|designer|partner|lecturer|teacher|facilitator|director|executive)s?\b`)

// agencyNamed is a pattern's word in an agency's name, a capital each:
// "Example Permanent Recruitment for Estate Agents", not "a permanent
// Recruitment Consultant" (roadmap 2026-0110).
var agencyNamed = regexp.MustCompile(`^(Permanent|Temporary|Temp|Contract|Interim)\s+(Recruitment|Staffing|Resourcing|Personnel|Appointments)\b\s+(Ltd|Limited|Group|Agency|Solutions|Services|for)\b`)
