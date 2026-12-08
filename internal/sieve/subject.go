package sieve

import (
	"regexp"

	"github.com/nukopian/jdc-lab/internal/chunk"
	"github.com/nukopian/jdc-lab/internal/sections"
	"github.com/nukopian/jdc-lab/internal/wording"
)

// The rules of the subject step, by what a line of the recruiter's is.
const (
	ByApplying = "the recruiter's: applying"
	ByNotice   = "the recruiter's: a notice"
)

// applying matches a call to apply or to get in touch, wherever it is in
// a line: "Apply today with your CV", "click 'Apply'", "If you feel you
// have the skills, please apply".
var applying = regexp.MustCompile(`(?i)\bapply (now|today|online|here|directly|via|through|with)\b|\bclick (on )?['"‘“]?apply\b|\bto discuss (the|this) (role|position|opportunity|vacancy)\b|\b(send|forward|submit|email) (us )?(your|an up[- ]to[- ]date|a copy of your) (cv|c\.v\.|resume|application)\b|\bwe'?d love to hear from you\b|\bget in touch\b|\bplease apply\b|\b(would like|want|like) to (know|find out|hear) more\b|\bto find out more\b|\bfor (more|further) (information|details)\b.{0,40}\b(contact|call|email)\b`)

// notice matches a notice to applicants, wherever it is in a line: of
// privacy, equal opportunities, how applications are handled, a referral
// scheme, or the recruiter itself.
var notice = regexp.MustCompile(`(?i)\bemployment (agency|business)\b|\bconduct of employment agencies\b|\bacting as an? (employment|recruitment)\b|\bprivacy (policy|notice|statement)\b|\bequal opportunit(y|ies)\b|\bprotected characteristics?\b|\bstrictest confidence\b|\bunsuccessful (candidates|applicants|applications)\b|\bonly (successful|shortlisted) (candidates|applicants)\b|\b(do not|don't|cannot|can't) (respond|reply) to (all|every)\b|\bhave not heard (back )?(from us )?within\b|\bconsider the environment before printing\b|\brefer(ral)? (a friend|scheme)\b|\breferral (bonus|reward)\b|\bfollow (us|@)\b|\bby applying\b|\bgdpr\b|\bdata protection\b|\bregistered (candidate|office)\b|\bdiverse (workforce|and inclusive)\b|\binclusive (employer|workplace)\b|\bcommitted to (safeguarding|equality|diversity|creating an inclusive)\b|\breserve the right\b|\bencourages? applications from\b|\bequality (in employment|and diversity|, diversity)\b|\bwe value diversity\b|^\W*thank you\W*$`)

// placeBySubject leaves a line that's the recruiter's, not the job's
// (D12): applying, by its opening (internal/wording) or a call to apply
// within it, and a notice, by its opening, or within it, an agency's
// notice of itself or a notice to applicants (see notice); and a line
// the facts step found the recruiter's (ByRecruiter). They're
// boilerplate, as surely as their words say (D8). It comes after the
// facts and the header, before the headings, and takes the lines no step
// placed and the job's lines the facts step left without a kind, as a
// line about applying can name a salary.
func placeBySubject(l *Line) {
	if l.Kind == Uncategorised && l.By == ByRecruiter {
		l.Kind = chunk.Boilerplate
		return
	}
	if !(l.Kind == Uncategorised && l.By == "" || l.Kind == Job) {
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
	switch {
	case by != "":
	case applying.MatchString(l.Text):
		by = ByApplying
	case notice.MatchString(l.Text):
		by = ByNotice
	default:
		return
	}
	l.Kind, l.By, l.Facts = chunk.Boilerplate, by, nil
}
