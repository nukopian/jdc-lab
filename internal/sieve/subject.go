package sieve

import (
	"regexp"
	"strings"

	bp "github.com/nukopian/jdc-lab/internal/boilerplate"
	"github.com/nukopian/jdc-lab/internal/chunk"
	"github.com/nukopian/jdc-lab/internal/sections"
	"github.com/nukopian/jdc-lab/internal/wording"
)

// The rules of the subject step, by what a line of the recruiter's is.
const (
	ByApplying = "the recruiter's: applying"
	ByNotice   = "the recruiter's: a notice"
	ByPitch    = "the client's: its pitch"
	// ByWhoSuits places a line saying who'd suit, then calling them to
	// apply, in the requirements (D13).
	ByWhoSuits = "who'd suit, then a call to apply (D13)"
)

// whoSuits matches a line that opens by saying who'd suit the job ("If
// you're an experienced SEN Teaching Assistant…", "If you have strong
// organisational skills…"), and interested matches one that says only
// that the reader is interested ("If you're interested, apply today"),
// which is applying.
var (
	whoSuits   = regexp.MustCompile(`(?i)^\W*if you('re|’re| are| have| possess| hold| feel you| think you| believe you)\b`)
	interested = regexp.MustCompile(`(?i)^\W*if you('re|’re| are| feel| would be)? ?(interested|keen|happy to apply|ready to apply)\b|^\W*if you('re|’re| are) (interested|keen)\b`)
)

// applying matches a call to apply or to get in touch, wherever it is in
// a line: "Apply today with your CV", "click 'Apply'", "If you feel you
// have the skills, please apply".
var applying = regexp.MustCompile(`(?i)\bapply (now|today|online|here|directly|via|through|with)\b|\bclick (on )?['"‘“]?apply\b|\bto discuss (the|this) (role|position|opportunity|vacancy)\b|\b(send|forward|submit|email) (us )?(your|an up[- ]to[- ]date|a copy of your) (cv|c\.v\.|resume|application)\b|\bwe'?d love to hear from you\b|\bget in touch\b|\bplease apply\b|\b(would like|want|like) to (know|find out|hear) more\b|\bto find out more\b|\bfor (more|further) (information|details)\b.{0,40}\b(contact|call|email)\b`)

// notice matches a notice to applicants, wherever it is in a line: of
// privacy, how applications are handled, a referral scheme, or the
// recruiter itself.
var notice = regexp.MustCompile(`(?i)\bemployment (agency|business)\b|\bconduct of employment agencies\b|\bacting as an? (employment|recruitment)\b|\bprivacy (policy|notice|statement)\b|\bstrictest confidence\b|\bunsuccessful (candidates|applicants|applications)\b|\bonly (successful|shortlisted) (candidates|applicants)\b|\b(do not|don't|cannot|can't) (respond|reply) to (all|every)\b|\bhave not heard (back )?(from us )?within\b|\bconsider the environment before printing\b|\brefer(ral)? (a friend|scheme)\b|\breferral (bonus|reward)\b|\bfollow (us|@)\b|\bby applying\b|\bgdpr\b|\bdata protection\b|\bregistered (candidate|office)\b|\breserve the right\b|^\W*thank you\W*$`)

// policy matches an employer's or recruiter's statement of its policies,
// of equal opportunities, diversity and safeguarding: a notice in prose,
// but in a list's item a requirement of the candidate ("Committed to
// safeguarding and inclusive education").
var policy = regexp.MustCompile(`(?i)\bequal opportunit(y|ies)\b|\bprotected characteristics?\b|\bdiverse (workforce|and inclusive)\b|\binclusive (employer|workplace)\b|\bcommitted to (safeguarding|equality|diversity|creating an inclusive)\b|\bencourages? applications from\b|\bequality (in employment|and diversity|, diversity)\b|\bwe value diversity\b`)

// pitch matches an employer's account of itself, not of the job: its
// pride, awards, history, values, standing ("We're proud to have been
// recognised as Employer of the Year", "We have a history going back as
// far as 1830", "one of the UK's premier…").
var pitch = regexp.MustCompile(`(?i)\bproud\b|\baward(s|ed|-winning)?\b|\brecogni[sz]ed (as|by|for)\b|\bemployer of (the year|choice)\b|\bbest (place|places|companies|company) to work\b|\binvestors in people\b|\bhistory\b|\bheritage\b|\bfounded\b|\bestablished (in|since) \d|\bsince (18|19|20)\d\d\b|\bour (values|culture|mission|vision|people|ethos|story)\b|\bheart of (everything|all) (we|that)\b|\bone of the (uk'?s|country'?s|world'?s|largest|leading|fastest|biggest)\b|\b(leading|premier) (provider|supplier|specialist|employer|recruiter|agency|company|business)\b|\bchoosing us\b|\bwe believe\b|\bfamily[- ](run|owned)\b|\bguided by our\b|\bpresent (on|in) every\b`)

// sought matches a line saying who's sought, which is the job's however
// proudly it says it ("TeacherActive is proud to be working with a SEMH
// provision who are looking to appoint…"): the chunker's lookingFor,
// and a few more ways of saying it.
var sought = regexp.MustCompile(`(?i)\b(looking (for|to (appoint|recruit|hire|employ))|recruiting|seeking|hiring|on the lookout|to appoint|to join (our|the|their|a)|vacancy for|opportunity for (a|an))\b`)

// offered matches a line offering the reader something, a benefit
// however it's worded ("you can look forward to a role that offers…").
var offered = regexp.MustCompile(`(?i)\byou('ll| will| can| would)? (look forward|enjoy|receive|get|benefit|be rewarded)\b`)

// speaksOfItself matches a line in which an employer speaks of itself.
var speaksOfItself = regexp.MustCompile(`(?i)\b(we|we're|we've|we'll|our|us)\b|\b(is|are) (one of|a leading|the leading|proud)\b|\bthe (group|company|business|organisation|organization|firm)\b`)

// The words without one of which applying, notice, policy and pitch
// can't match: asked first of a line in lower case, as the patterns cost
// far more (see mentions). Each pattern's every alternative holds one.
var (
	applyingWords = []string{"apply", "discuss", "cv", "c.v.", "resume", "application", "hear from you", "in touch", "know more", "find out more", "hear more", "information", "details"}
	noticeWords   = []string{"employment", "acting as", "privacy", "confidence", "successful", "shortlisted", "respond", "reply", "heard", "environment", "refer", "follow", "applying", "gdpr", "data protection", "registered", "reserve the right", "thank you"}
	policyWords   = []string{"equal", "protected", "divers", "inclusive", "committed", "encourage"}
	pitchWords    = []string{"proud", "award", "recogni", "employer of", "to work", "investors", "history", "heritage", "founded", "established", "since", "our ", "heart of", "one of the", "leading", "premier", "choosing us", "we believe", "family", "guided", "present"}
)

// mentions reports whether lower, a line in lower case, holds any of
// words: a cheap test before a costly pattern.
func mentions(lower string, words []string) bool {
	for _, w := range words {
		if strings.Contains(lower, w) {
			return true
		}
	}
	return false
}

// placeBySubject places a line opening by saying who'd suit the job, a
// call to apply after it or not, in the requirements (D13); and leaves a
// line that's the recruiter's or the client's, not the job's (D12): applying, by its opening (internal/wording) or a
// call to apply within it, though it says who's sought first ("If
// you're an experienced welder…, please apply"); a notice, by its opening,
// or within it, an agency's notice of itself or a notice to applicants
// (see notice), or in prose a statement of policy (see policy); a line
// the facts step found the recruiter's (ByRecruiter); and in prose the
// employer's pitch (see employersPitch). They're
// boilerplate, as surely as their words say (D8). It comes after the
// facts and the header, before the headings, and takes the lines no step
// placed and the job's lines the facts step left without a kind, as a
// line about applying can name a salary.
func placeBySubject(l *Line, title string) {
	if l.Kind == Uncategorised && l.By == ByRecruiter {
		l.Kind = chunk.Boilerplate
		return
	}
	if !(l.Kind == Uncategorised && l.By == "" || l.Kind == Job) {
		return
	}
	if whoSuits.MatchString(l.Text) && !interested.MatchString(l.Text) {
		l.Kind = sections.Requirements // its facts kept: "a permanent role in Croydon"
		if l.By == "" {
			l.By = ByWhoSuits
		} else {
			l.By += ", " + ByWhoSuits
		}
		return
	}
	by := ""
	if kind, _, ok := wording.Of(l.Text); ok {
		switch kind {
		case sections.Apply:
			by = ByApplying
		case sections.Legal:
			by = ByNotice
		}
	}
	prose := !l.item && len(strings.Fields(l.Text)) >= chunk.MinProseWords
	lower := strings.ToLower(l.Text)
	switch {
	case by != "":
	case mentions(lower, applyingWords) && applying.MatchString(l.Text):
		by = ByApplying
	case mentions(lower, noticeWords) && notice.MatchString(l.Text),
		prose && mentions(lower, policyWords) && policy.MatchString(l.Text):
		by = ByNotice
	case prose && mentions(lower, pitchWords) && employersPitch(l.Text):
		by = ByPitch
	default:
		return
	}
	l.Kind, l.By, l.Facts = chunk.Boilerplate, by, nil
}

// employersPitch reports whether a line of prose is the client's account
// of itself (D12): speaking of itself, in words of pride, awards,
// history, values or standing (see pitch); not its setting, what it is
// and whom it serves (boilerplate.SettingLine, roadmap 2026-0053), which
// is the summary; nor a line saying who's sought (see sought), which is
// the job's; nor a perk, worded as one or offered to the reader.
func employersPitch(line string) bool {
	if !speaksOfItself.MatchString(line) || !pitch.MatchString(line) || bp.SettingLine(line) || sought.MatchString(line) || offered.MatchString(line) {
		return false
	}
	kind, _, ok := wording.Of(line)
	return !ok || kind != sections.Benefits
}
