package chunk

import (
	"regexp"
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
// pay: a reward for referring someone, or its turnover.
var notPay = regexp.MustCompile(`(?i)\brefer|\brecommend|\bturnover|\brevenue`)

// contracts are the work patterns that are kinds of contract: a sentence
// naming two or more is an agency's account of its range ("temporary,
// contract and permanent roles"), not one job's terms.
var contracts = map[string]bool{"permanent": true, "temporary": true, "contract": true, "temp to perm": true}

// ofThisJob returns those of a boilerplate sentence's facts fs that are
// likely its job's, by their kind, as roadmap 2026-0033's judged sample
// found them: a schedule always; pay, unless the sentence speaks of
// referring or recommending someone, or of turnover or revenue; a work
// pattern, unless the sentence is an agency's notice or names two kinds
// of contract or more; hours and places never, which there are mostly
// "24 hours a day", "within 48 hours" or a registered address.
func ofThisJob(sentence string, fs []facts.Fact) []facts.Fact {
	kinds := map[string]bool{}
	for _, f := range fs {
		if f.Kind == "pattern" && contracts[strings.ToLower(f.Values["value"])] {
			kinds[strings.ToLower(f.Values["value"])] = true
		}
	}
	agencys := notice.MatchString(sentence) || len(kinds) >= 2
	var out []facts.Fact
	for _, f := range fs {
		switch {
		case f.Kind == "schedule",
			f.Kind == "pay" && !notPay.MatchString(sentence),
			f.Kind == "pattern" && !agencys:
			out = append(out, f)
		}
	}
	return out
}
