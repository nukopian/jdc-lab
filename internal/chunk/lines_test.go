package chunk

import (
	"testing"

	"github.com/nukopian/jdc-lab/internal/headings"
	"github.com/nukopian/jdc-lab/internal/sections"
)

// Each text line of an ad comes with the kind the rules gave it, one of
// KINDS.md's eight, and a flag where the rules are unsure: in a section
// of no known kind, in the header block atop the ad, in the employer's
// prose, or placed by its wording alone (roadmap 2026-0040, D9).
func TestLines(t *testing.T) {
	item := func(s string) headings.Part { return headings.Part{Role: headings.Text, Text: s, Item: true} }
	ss := []sections.Section{
		{Kind: sections.Summary, Parts: []headings.Part{
			text("Immediate start"),
			text("We are looking for a Care Coordinator to join our Hastings team."),
			item("Full UK driving licence"),
		}},
		{Kind: sections.Company, Heading: "About Acme", Parts: []headings.Part{text("We pride ourselves on our people and our values.")}},
		{Kind: sections.Unmapped, Heading: "Data Policy", Parts: []headings.Part{text("Your data will be handled in line with GDPR.")}},
		{Kind: sections.Responsibilities, Heading: "Duties", Parts: []headings.Part{item("Manage the rota")}},
		{Kind: sections.Desirable, Heading: "Desirable", Parts: []headings.Part{item("Forklift licence")}},
	}
	title := "Care Coordinator"
	cs := AdOf("1", title, ss, func(string) bool { return false }).Chunks
	got := map[string]Line{}
	for _, l := range Lines(ss, cs, title) {
		got[l.Text] = l
	}
	for text, want := range map[string]Line{
		"Immediate start": {Flag: FlagHeader, Kind: "summary"},
		"We are looking for a Care Coordinator to join our Hastings team.": {Kind: "summary"},
		"Full UK driving licence":                          {Flag: FlagWording, Kind: "requirements"},
		"We pride ourselves on our people and our values.": {Flag: FlagEmployer, Kind: "boilerplate", Heading: "About Acme"},
		"Your data will be handled in line with GDPR.":     {Flag: FlagUnmapped, Kind: "boilerplate", Heading: "Data Policy"},
		"Manage the rota":                                  {Kind: "responsibilities", Heading: "Duties"},
		"Forklift licence":                                 {Kind: "desirable", Heading: "Desirable"},
	} {
		l, ok := got[text]
		if !ok {
			t.Errorf("no line %q", text)
			continue
		}
		if l.Flag != want.Flag || l.Kind != want.Kind || l.Heading != want.Heading {
			t.Errorf("%q: flag %q, kind %q, heading %q; want %q, %q, %q", text, l.Flag, l.Kind, l.Heading, want.Flag, want.Kind, want.Heading)
		}
	}
}

// A line the rules made the job's location is details, though its text is
// in no chunk's, only in a field's value.
func TestLinesLocation(t *testing.T) {
	UsePlaces([]string{"Worthing"})
	t.Cleanup(func() { UsePlaces(nil) })
	ss := []sections.Section{{Kind: sections.Summary, Parts: []headings.Part{
		text("Worthing"),
		text("We are looking for a Care Coordinator to join our Worthing team."),
	}}}
	cs := AdOf("1", "Care Coordinator", ss, func(string) bool { return false }).Chunks
	for _, l := range Lines(ss, cs, "Care Coordinator") {
		if l.Text == "Worthing" && l.Kind != "details" {
			t.Errorf("%q: kind %q, want details", l.Text, l.Kind)
		}
	}
}
