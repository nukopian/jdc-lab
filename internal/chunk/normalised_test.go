package chunk

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/nukopian/jdc-lab/internal/facts"
	"github.com/nukopian/jdc-lab/internal/headings"
	"github.com/nukopian/jdc-lab/internal/sections"
)

// An ad's normalised job description is its title, then its summary,
// role, responsibilities, requirements and benefits, in that order,
// whatever order the ad wrote them in, without its details, boilerplate
// or the rest (roadmap 2026-0073); but its pay opens the benefits, as
// what's offered (roadmap 2026-0087).
func TestNormalised(t *testing.T) {
	notice := "We are an equal opportunities employer."
	ss := []sections.Section{
		{Kind: sections.Benefits, Heading: "Perks", Parts: []headings.Part{{Role: headings.Text, Text: "Free parking", Item: true}}},
		{Kind: sections.Requirements, Heading: "About You", Parts: []headings.Part{{Role: headings.Text, Text: "A full driving licence", Item: true}}},
		{Kind: sections.Summary, Parts: []headings.Part{text("We deliver parcels across the city.")}},
		{Kind: sections.Apply, Heading: "How to apply", Parts: []headings.Part{text("Send us your CV today.")}},
		{Kind: sections.Responsibilities, Heading: "Duties", Parts: []headings.Part{{Role: headings.Text, Text: "Load the van", Item: true}}},
		{Kind: sections.Desirable, Heading: "Desirable", Parts: []headings.Part{{Role: headings.Text, Text: "Forklift licence", Item: true}}},
		{Kind: sections.Details, Heading: "Details", Parts: []headings.Part{{Role: headings.Field, Text: "Salary: £25,000", Key: "salary", Value: "£25,000"}}},
		{Kind: sections.Legal, Parts: []headings.Part{text(notice)}},
	}
	a := AdOf("1", "Driver", ss, func(s string) bool { return s == notice })
	var got []string
	for _, p := range a.Normalised {
		got = append(got, string(p.Kind)+": "+strings.ReplaceAll(p.Text, "\n", " / "))
	}
	want := []string{
		"title: Driver",
		"summary: We deliver parcels across the city.",
		"responsibilities: - Load the van",
		"requirements: - A full driving licence / Desirable / - Forklift licence",
		"benefits: Salary: £25,000 / - Free parking",
	}
	if !slices.Equal(got, want) {
		t.Errorf("normalised:\n got %q\nwant %q", got, want)
	}
	// It's in the chunks' JSON, for every page that shows an ad.
	b, err := json.Marshal(a)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), `"normalised":[{"kind":"title","text":"Driver"}`) {
		t.Errorf("JSON lacks the normalised description:\n%s", b)
	}
}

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
