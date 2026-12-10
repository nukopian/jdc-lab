package chunk

import (
	"regexp"
	"slices"
	"strings"

	"github.com/nukopian/jdc-lab/internal/facts"
	"github.com/nukopian/jdc-lab/internal/sentences"
)

// boilerplateFacts returns the facts of a text found as boilerplate that
// are likely its job's, sentence by sentence (see ofThisJob): standard
// text can still state the job's terms, "This advert is for a temporary
// position" beside an agency's notice (roadmap 2026-0052).
func boilerplateFacts(text string, read factReader) []facts.Fact {
	var out []facts.Fact
	for _, s := range sentences.Split(text) {
		out = append(out, ofThisJob(s, read.find(s))...)
	}
	return out
}

// notice matches an agency's notice of what it is ("acts as an employment
// agency for permanent recruitment"), whose work patterns are the
// agency's, not the job's.
var notice = regexp.MustCompile(`(?i)\bemployment (agency|business)|\brecruitment (agency|agencies|business|consultancy|company|service|partner)|\bact(s|ing)? as an?\b|\bconduct (of employment agencies )?regulations`)

// notPay matches what an advertiser's money is when it isn't the job's
// pay: a reward for referring someone, or its turnover. "References"
// isn't referring (roadmap 2026-0101).
var notPay = regexp.MustCompile(`(?i)\brefer(?:s|red|ring|ral|rals)?\b|\brecommend|\bturnover|\brevenue`)

// offered matches a permanent job that's only offered, later or perhaps
// ("the option to make this role permanent may become available"), which
// isn't the job's pattern.
var offered = regexp.MustCompile(`(?i)\b(become|becoming|go|going) permanent\b|\bmak(e|ing) (this|the) (role|position|job|post) permanent\b|\b(option|possibility|potential|chance) (of|for|to)\b.{0,40}\bpermanent\b|\blead(ing)? (in)?to\b.{0,40}\bpermanent\b`)

// contracts are the work patterns that are kinds of contract: a sentence
// naming two or more is an agency's account of its range ("temporary,
// contract and permanent roles"), not one job's terms.
var contracts = map[string]bool{"permanent": true, "temporary": true, "contract": true, "temp to perm": true}

// ofThisJob returns those of a boilerplate sentence's facts fs that are
// likely its job's, by their kind, as roadmap 2026-0033's judged sample
// found them: a schedule always; pay, unless the sentence speaks of
// referring or recommending someone, or of turnover or revenue; a work
// pattern, unless the sentence is an agency's notice or names two kinds
// of contract or more, and not permanent where that's only offered (see
// offered); hours and places never, which there are mostly
// "24 hours a day", "within 48 hours" or a registered address.
func ofThisJob(sentence string, fs []facts.Fact) []facts.Fact {
	fs = WithoutOffered(sentence, fs)
	agencys := AgencyNotice(sentence) || ContractKinds(fs) >= 2
	var out []facts.Fact
	for _, f := range fs {
		switch {
		case f.Kind == "schedule",
			f.Kind == "pay" && !NotPay(sentence),
			f.Kind == "pattern" && !agencys:
			out = append(out, f)
		}
	}
	return out
}

// AgencyNotice reports whether a sentence is an agency's notice of what
// it is ("acts as an employment agency for permanent recruitment"), whose
// work patterns are the agency's, not the job's.
func AgencyNotice(sentence string) bool { return notice.MatchString(sentence) }

// NotPay reports whether the money a sentence names isn't a job's pay: a
// reward for referring someone, or an advertiser's turnover.
func NotPay(sentence string) bool { return notPay.MatchString(sentence) }

// WithoutOffered returns a sentence's facts fs without a permanent work
// pattern that's only offered, later or perhaps (see offered).
func WithoutOffered(sentence string, fs []facts.Fact) []facts.Fact {
	isOffer := offered.MatchString(sentence)
	return slices.DeleteFunc(slices.Clone(fs), func(f facts.Fact) bool {
		return isOffer && f.Kind == "pattern" && strings.EqualFold(f.Values["value"], "permanent")
	})
}

// ContractKinds returns how many kinds of contract the work patterns of
// fs name: two or more is a range ("temporary, contract and permanent
// roles"), an agency's account of itself unless it's one job's choice.
func ContractKinds(fs []facts.Fact) int {
	kinds := map[string]bool{}
	for _, f := range fs {
		if f.Kind == "pattern" && contracts[strings.ToLower(f.Values["value"])] {
			kinds[strings.ToLower(f.Values["value"])] = true
		}
	}
	return len(kinds)
}
