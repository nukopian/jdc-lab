package sieve

import (
	"github.com/nukopian/jdc-lab/internal/chunk"
	"github.com/nukopian/jdc-lab/internal/facts"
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
	ByHeading     = "its heading"
	ByRoleHeading = "its heading, which heads the role"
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
		l.Kind = sections.Kind(score.Six(string(kind)))
		if l.By == "" {
			l.By = rule
		} else {
			l.By += ", " + rule
		}
	}
}
