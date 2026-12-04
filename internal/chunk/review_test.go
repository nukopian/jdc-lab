package chunk

import (
	"slices"
	"strings"
	"testing"

	"github.com/nukopian/jdc-lab/internal/headings"
	"github.com/nukopian/jdc-lab/internal/sections"
)

// Found in roadmap 2026-0071's first round, on an ad for a welder: the
// title again as the summary's first line, which the title chunk embeds
// already; a heading that is only a section's name, as the chunk's first
// line ("Requirements"), though Essential and Desirable, marking its
// sub-lists, stay; and a line about applying among the benefits, which
// goes with applying, by its opening, and so to the boilerplate.
func TestFirstRoundWelder(t *testing.T) {
	apply := "What's next? It's easy! Click \"APPLY\" now!"
	item := func(s string) headings.Part { return headings.Part{Role: headings.Text, Text: s, Item: true} }
	ss := []sections.Section{
		{Kind: sections.Summary, Parts: []headings.Part{text("Welder"), text("Our client makes steel gates.")}},
		{Kind: sections.Role, Heading: "The Role", Parts: []headings.Part{text("They are looking for a Welder.")}},
		{Kind: sections.Responsibilities, Heading: "Key Responsibilities", Parts: []headings.Part{item("Carry out MIG welding")}},
		{Kind: sections.Requirements, Heading: "Requirements"},
		{Kind: sections.Requirements, Heading: "Essential", Parts: []headings.Part{item("Ability to work as part of a team")}},
		{Kind: sections.Desirable, Heading: "Desirable", Parts: []headings.Part{item("Previous experience in welding")}},
		{Kind: sections.Requirements, Heading: "The successful welder will have", Parts: []headings.Part{item("A steady hand")}},
		{Kind: sections.Benefits, Heading: "What's In It For You", Parts: []headings.Part{item("Company pension"), text(apply)}},
	}
	a := AdOf("1", "Welder", ss, func(s string) bool { return s == apply })
	got := map[string]string{}
	heading := map[string]string{}
	for _, c := range a.Chunks {
		got[string(c.Kind)] = c.Text
		heading[string(c.Kind)] = c.Heading
	}
	for kind, want := range map[string]string{
		"title":            "Welder",
		"summary":          "Our client makes steel gates.",
		"role":             "They are looking for a Welder.",
		"responsibilities": "- Carry out MIG welding",
		"requirements":     "Essential\n- Ability to work as part of a team\nThe successful welder will have\n- A steady hand\nDesirable\n- Previous experience in welding",
		"benefits":         "- Company pension",
		"boilerplate":      "apply: " + apply,
	} {
		if got[kind] != want {
			t.Errorf("%s:\n got %q\nwant %q", kind, got[kind], want)
		}
	}
	// The headings stay the chunks' own, for the pages.
	if heading["role"] != "The Role" || heading["responsibilities"] != "Key Responsibilities" {
		t.Errorf("headings: role %q, responsibilities %q", heading["role"], heading["responsibilities"])
	}
	// The normalised description reads the same.
	var kinds []string
	for _, p := range a.Normalised {
		kinds = append(kinds, string(p.Kind))
		if strings.HasPrefix(p.Text, "Welder") && p.Kind != Title {
			t.Errorf("%s repeats the title: %q", p.Kind, p.Text)
		}
	}
	if want := []string{"title", "summary", "role", "responsibilities", "requirements", "benefits"}; !slices.Equal(kinds, want) {
		t.Errorf("normalised kinds %q, want %q", kinds, want)
	}
}

// Applying and legal text, by heading or by opening, is boilerplate: in
// the boilerplate chunk, each line with where it was, not chunks of their
// own; a field among it stays a field, in the details.
func TestApplyAndLegalAreBoilerplate(t *testing.T) {
	ss := []sections.Section{
		{Kind: sections.Summary, Parts: []headings.Part{text("We deliver parcels."), text("Apply now for further information.")}},
		{Kind: sections.Benefits, Heading: "Perks", Parts: []headings.Part{text("Free parking"), text("Your data will be handled in line with GDPR.")}},
		{Kind: sections.Apply, Heading: "How to apply", Parts: []headings.Part{
			text("Send your CV to the branch."),
			{Role: headings.Field, Text: "Closing date: 1 March", Key: "closing date", Value: "1 March"},
		}},
		{Kind: sections.Legal, Heading: "Equal opportunities", Parts: []headings.Part{text("We welcome every applicant.")}},
	}
	cs := Of(ss, func(string) bool { return false })
	var kinds []string
	for _, c := range cs {
		kinds = append(kinds, string(c.Kind))
	}
	if want := []string{"summary", "benefits", "details", "boilerplate"}; !slices.Equal(kinds, want) {
		t.Errorf("kinds %q, want %q", kinds, want)
	}
	want := "apply: Apply now for further information.\nlegal: Your data will be handled in line with GDPR.\napply: Send your CV to the branch.\nlegal: We welcome every applicant."
	if got := kind(cs, Boilerplate).Text; got != want {
		t.Errorf("boilerplate:\n got %q\nwant %q", got, want)
	}
	if f := kind(cs, sections.Details).Fields; len(f) != 1 || f[0].Label != "closing date" {
		t.Errorf("the details' fields: %+v", f)
	}
}
