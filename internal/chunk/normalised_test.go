package chunk

import (
	"testing"

	"github.com/nukopian/jdc-lab/internal/facts"
	"github.com/nukopian/jdc-lab/internal/sections"
)

// An ad's normalised job description is its title, then its summary,
// role, responsibilities, requirements and benefits, in that order,
// whatever order the ad wrote them in, without its details, boilerplate
// or the rest (roadmap 2026-0073); but its pay opens the benefits, as
// what's offered (roadmap 2026-0087).
// Pay the sieve put in the benefits opens them too, once, before the
// details' pay and the rest (roadmap 2026-0088).
func TestNormalisedPayInTheBenefitsComesFirst(t *testing.T) {
	cs := []Chunk{
		{Kind: sections.Details, Text: "Monday to Friday\nSalary: £25,000", Facts: []facts.Fact{
			{Kind: "pay", Text: "£25,000"}, {Kind: "pay", Text: "£2,000 bonus"},
		}},
		{Kind: sections.Benefits, Text: "Package\n- Free parking\n- £2,000 bonus each year\n- Pension"},
	}
	ps := normalised(cs)
	if len(ps) != 1 || ps[0].Kind != sections.Benefits {
		t.Fatalf("normalised: %+v, want a part of benefits", ps)
	}
	want := "Salary: £25,000\n- £2,000 bonus each year\nPackage\n- Free parking\n- Pension"
	if ps[0].Text != want {
		t.Errorf("benefits:\n got %q\nwant %q", ps[0].Text, want)
	}
}
