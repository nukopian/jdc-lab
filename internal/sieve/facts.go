package sieve

import (
	"regexp"
	"slices"
	"strings"

	"github.com/nukopian/jdc-lab/internal/chunk"
	"github.com/nukopian/jdc-lab/internal/facts"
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

// notTheJobs matches a sentence whose hours or schedule aren't the job's:
// a time to reply or be paid in ("within 48 hours"), a business open all
// day, or the hours to telephone or contact the recruiter.
var notTheJobs = regexp.MustCompile(`(?i)\bwithin\s+\d+\s*(hours|hrs|working days)\b|\b24\s*(hours|hrs)\s*(a|per)\s*day\b|\b24/7\b|\b(telephone|phone|ring) (us|me|our|the office)\b|\b(call|contact|email) (us|me|our|the office|the team)\b|\btelephone\b.{0,40}\bbetween\b`)

// laterPermanent matches permanence only perhaps offered later, in words
// chunk.WithoutOffered's cue doesn't know ("an opportunity to move to a
// permanent contract", "would look at offering a permanent position").
var laterPermanent = regexp.MustCompile(`(?i)\b(opportunity|chance|option|possibility)\b.{0,30}\b(move|moving|go|going|transfer|convert)\b.{0,20}\bpermanent\b|\boffer(ing|ed)?\b.{0,20}\bpermanent (position|contract|role|post|job)\b|\bnot guaranteed\b`)

// flexibility matches a recruiter offering the range of work it has
// ("Whether you're looking for part-time or full-time work", "We
// specialise in permanent, long-term and day-to-day roles").
var flexibility = regexp.MustCompile(`(?i)\bwhether you\b|\bwe specialise\b|\bwe have (over |more than )?\d+ years\b|\bpick your\b|\bwhatever (your|you)\b`)

// qualified matches the words that make "contract" part of another work
// pattern's phrase: "permanent contract", "fixed-term contract".
var qualified = regexp.MustCompile(`(?i)\b(permanent|temporary|temp|fixed[- ]term|short[- ]term|long[- ]term|rolling|ongoing|full[- ]time|part[- ]time)\s+$`)

// ofOnePhrase returns a sentence's facts fs without a "contract" pattern
// that only ends another pattern's phrase, as the grammar reads
// "permanent contract" as two patterns, permanent and contract, which
// would make it a range of two (chunk.ContractKinds).
func ofOnePhrase(sentence string, fs []facts.Fact) []facts.Fact {
	runes := []rune(sentence)
	return slices.DeleteFunc(fs, func(f facts.Fact) bool {
		return f.Kind == "pattern" && strings.EqualFold(f.Values["value"], "contract") &&
			f.From <= len(runes) && qualified.MatchString(string(runes[:f.From]))
	})
}

// ofTheJob matches a sentence that says "contract" of the job, as a work
// pattern: "a contract role", "on a contract basis", "Contract | 6
// months", where the grammar alone reads "contract renewals" and "a
// newly mobilised contract" as one too.
var ofTheJob = regexp.MustCompile(`(?i)\bcontract(or)?\s+(role|position|basis|job|post|assignment|opportunity|vacancy|worker|length|duration|period|until|of\s+\d|for\s+\d)\b|\b(on|via|under)\s+(a|an|this)?\s*contract\b|\bcontract\s*[|/,:(–-]|^\W*contract\W*$|\b(month|week|year|day)s?\b.{0,15}\bcontract\b|\bcontract\b.{0,15}\b\d+\s*(months?|weeks?|years?)\b|\bthis (is a|is an|role is a)\b.{0,20}\bcontract\b`)

// company matches a postcode's sentence that's a company's legal address,
// not the place of work: its registered office, or a company's legal
// name beside it.
var company = regexp.MustCompile(`(?i)\bregistered (office|address)\b|\b(limited|ltd|llp|plc)\b|\btrading (division|name|as)\b|\bt/a\b`)

// placeByFacts places a line by the job's facts read in it, as D4 says:
// pay, hours, schedules and postcodes mark it the job's, but for money
// that's a referral reward or turnover, a company's legal address (see
// company), and hours or a schedule that are
// a time to reply or to call (see notTheJobs); a work pattern does,
// unless it names a range of contracts away from the ad's top (top), or
// is "contract" not said of the job (see ofTheJob); a
// permanent pattern only offered doesn't, and "contract" ending another
// pattern's phrase is part of it (see ofOnePhrase). No fact of a line
// with a recruiter's notice or account of itself (chunk.AgencyNotice, and
// see flexibility) is the job's. A line of the job's facts is details if it's only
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
	notice := slices.ContainsFunc(ss, func(s string) bool { return chunk.AgencyNotice(s) || flexibility.MatchString(s) })
	var all []facts.Fact
	for i, s := range ss {
		fs := found[i]
		if len(fs) == 0 {
			continue
		}
		fs = ofOnePhrase(s, chunk.WithoutOffered(s, fs))
		if laterPermanent.MatchString(s) {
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
		for _, f := range fs {
			rule := ""
			switch f.Kind {
			case "pay":
				if !chunk.NotPay(s) {
					rule = ByPay
				}
			case "hours":
				if !notTheJobs.MatchString(s) {
					rule = ByHours
				}
			case "schedule":
				if !notTheJobs.MatchString(s) {
					rule = BySchedule
				}
			case "location":
				if !company.MatchString(s) {
					rule = ByPostcode
				}
			case "pattern":
				switch {
				case contracts >= 2 && !top:
					recruiter = true
				case contracts >= 2:
					rule = ByRangeAtTop
				case strings.EqualFold(f.Values["value"], "contract") && !ofTheJob.MatchString(s):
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
