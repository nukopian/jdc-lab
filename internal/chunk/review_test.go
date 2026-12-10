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

// The benefits are embedded (roadmap 2026-0072): a line of facts among
// them goes to the details, as from any embedded chunk, but a line
// repeated across ads stays, as a job's perks are its own however often
// its employer repeats them (its D2).
func TestBenefitsEmbedded(t *testing.T) {
	perk := "Generous holidays - 23 days plus bank holidays, rising with service"
	ss := []sections.Section{
		{Kind: sections.Summary, Parts: []headings.Part{text("We deliver parcels.")}},
		{Kind: sections.Benefits, Heading: "Benefits", Parts: []headings.Part{
			{Role: headings.Text, Text: "£14.00 per hour", Item: true},
			{Role: headings.Text, Text: perk, Item: true},
			{Role: headings.Text, Text: "Free parking", Item: true},
		}},
	}
	cs := Of(ss, func(s string) bool { return s == perk })
	b := kind(cs, sections.Benefits)
	if b.Use != Embed {
		t.Errorf("benefits: %s, want embedded", b.Use)
	}
	if want := "- " + perk + "\n- Free parking"; b.Text != want {
		t.Errorf("benefits:\n got %q\nwant %q", b.Text, want)
	}
	if got := kind(cs, Boilerplate).Text; got != "" {
		t.Errorf("boilerplate: %q, want none", got)
	}
	var pay []string
	for _, f := range kind(cs, sections.Details).Facts {
		if f.Kind == "pay" {
			pay = append(pay, f.Text)
		}
	}
	if !slices.Equal(pay, []string{"£14.00 per hour"}) {
		t.Errorf("the details' pay: %q", pay)
	}
}

// A field whose label names the job's title ("Position:") leaves an
// embedded chunk, but its facts are listed still: "Position: Permanent"
// is a work pattern (found embedding the benefits, roadmap 2026-0072).
func TestTitleFieldFacts(t *testing.T) {
	for _, k := range []sections.Kind{sections.Benefits, sections.Summary} {
		ss := []sections.Section{{Kind: k, Parts: []headings.Part{
			{Role: headings.Field, Text: "Position: Permanent", Key: "position", Value: "Permanent", Item: true},
			{Role: headings.Text, Text: "Free parking", Item: true},
		}}}
		cs := Of(ss, func(string) bool { return false })
		var got []string
		for _, f := range kind(cs, sections.Details).Facts {
			got = append(got, f.Kind+": "+f.Text)
		}
		if !slices.Contains(got, "pattern: Permanent") {
			t.Errorf("%s: the details' facts %q lack the pattern", k, got)
		}
		if strings.Contains(kind(cs, k).Text, "Position") {
			t.Errorf("%s: the title field is embedded: %q", k, kind(cs, k).Text)
		}
	}
}

// Misses of the benefits check (roadmap 2026-0072), fixed: in the
// benefits, a field leaves the text for the details; the section's
// heading, which only labels the perks, isn't in the text; and an
// agency's notice, or applying within a line, is boilerplate.
func TestBenefitsMisses(t *testing.T) {
	ss := []sections.Section{
		{Kind: sections.Summary, Parts: []headings.Part{text("We make parts.")}},
		{Kind: sections.Benefits, Heading: "Why This Role Stands Out", Parts: []headings.Part{
			{Role: headings.Field, Text: "Ref: GC93845", Key: "ref", Value: "GC93845"},
			{Role: headings.Text, Text: "Company pension", Item: true},
			text("H&H Recruitment Solutions is acting as an employment business in relation to this vacancy."),
			text("If you're an experienced Paint Prepper, we'd love to hear from you. Apply today or contact us for more."),
			text("Call James to discuss the role and apply."),
			{Role: headings.Text, Text: "Opportunity to act as a mentor to apprentices", Item: true},
		}},
	}
	cs := Of(ss, func(string) bool { return false })
	if got, want := kind(cs, sections.Benefits).Text, "- Company pension\n- Opportunity to act as a mentor to apprentices"; got != want {
		t.Errorf("benefits:\n got %q\nwant %q", got, want)
	}
	want := "legal: H&H Recruitment Solutions is acting as an employment business in relation to this vacancy.\n" +
		"apply: If you're an experienced Paint Prepper, we'd love to hear from you. Apply today or contact us for more.\n" +
		"apply: Call James to discuss the role and apply."
	if got := kind(cs, Boilerplate).Text; got != want {
		t.Errorf("boilerplate:\n got %q\nwant %q", got, want)
	}
	if f := kind(cs, sections.Details).Fields; len(f) != 1 || f[0].Label != "ref" {
		t.Errorf("the details' fields: %+v", f)
	}
}

// The employer's account of itself is boilerplate (finding 6 of
// 2026-0071's first round, the maintainer's choice): a company section's
// lines, but for its setting, which is about the job (roadmap 2026-0053);
// and prose under a "Why …" heading of the benefits that speaks as the
// employer, but for a perk said so. A list's perks stay.
func TestEmployerIsBoilerplate(t *testing.T) {
	pitch := "At Nurseplus Care at Home, we are committed to delivering outstanding care and supporting our teams."
	ss := []sections.Section{
		{Kind: sections.Summary, Parts: []headings.Part{text("We're hiring a care coordinator in Leeds.")}},
		{Kind: sections.Company, Heading: "About Acme", Parts: []headings.Part{
			text("Acme has grown for forty years and our people are at the heart of everything we do."),
			text("We are a primary school for pupils aged 3 to 11."),
		}},
		{Kind: sections.Benefits, Heading: "Why Join Nurseplus Care at Home?", Parts: []headings.Part{
			{Role: headings.Text, Text: "Competitive salary", Item: true},
			text(pitch),
			text("You'll get 25 days holiday plus bank holidays and a company pension."),
		}},
	}
	cs := Of(ss, func(string) bool { return false })
	if got, want := kind(cs, sections.Summary).Text, "We're hiring a care coordinator in Leeds.\nWe are a primary school for pupils aged 3 to 11."; got != want {
		t.Errorf("summary:\n got %q\nwant %q", got, want)
	}
	if got, want := kind(cs, sections.Benefits).Text, "- Competitive salary\nYou'll get 25 days holiday plus bank holidays and a company pension."; got != want {
		t.Errorf("benefits:\n got %q\nwant %q", got, want)
	}
	want := "company: Acme has grown for forty years and our people are at the heart of everything we do.\ncompany: " + pitch
	if got := kind(cs, Boilerplate).Text; got != want {
		t.Errorf("boilerplate:\n got %q\nwant %q", got, want)
	}
}

// A lone line naming a place, before the summary's first sentence, is the
// job's location, in the details (finding 5): "Warrington" under the title.
// After a sentence, it's left where it is.
func TestPlaceLine(t *testing.T) {
	UsePlaces([]string{"Warrington", "Leeds"})
	t.Cleanup(func() { UsePlaces(nil) })
	ss := []sections.Section{{Kind: sections.Summary, Parts: []headings.Part{
		text("Warrington"),
		text("We are looking to recruit a Heating Fitter to join our team."),
		text("Leeds"),
	}}}
	cs := Of(ss, func(string) bool { return false })
	if got, want := kind(cs, sections.Summary).Text, "We are looking to recruit a Heating Fitter to join our team.\nLeeds"; got != want {
		t.Errorf("summary:\n got %q\nwant %q", got, want)
	}
	if f := kind(cs, sections.Details).Fields; len(f) != 1 || f[0] != (Field{"location", "Warrington"}) {
		t.Errorf("the details' fields: %+v", f)
	}
	// So is a heading that only names a place, set in bold over the ad's
	// opening, of no known kind; and a work pattern isn't a place, though
	// an ad's location may say "Hybrid".
	UsePlaces([]string{"Warrington", "Hybrid"})
	ss = []sections.Section{
		{Kind: sections.Summary, Parts: []headings.Part{text("Plumber")}},
		{Kind: sections.Unmapped, Heading: "Warrington", Parts: []headings.Part{text("We are looking to recruit a Heating Fitter to join our team.")}},
		{Kind: sections.Unmapped, Heading: "Hybrid", Parts: []headings.Part{text("You will split your week between home and our office in town.")}},
	}
	cs = Of(ss, func(string) bool { return false })
	if f := kind(cs, sections.Details).Fields; len(f) != 1 || f[0] != (Field{"location", "Warrington"}) {
		t.Errorf("the details' fields, from a heading: %+v", f)
	}
	if got := kind(cs, sections.Summary).Text; strings.Contains(got, "Warrington\n") {
		t.Errorf("summary keeps the place: %q", got)
	}
}

// An embedded line that repeats one before it in the ad, or the title, is
// embedded once (finding 7); a sub-list's "Essential" or "Desirable" may
// stand twice.
func TestExactRepeats(t *testing.T) {
	item := func(s string) headings.Part { return headings.Part{Role: headings.Text, Text: s, Item: true} }
	ss := []sections.Section{
		{Kind: sections.Summary, Parts: []headings.Part{text("We repair vans."), text("Vehicle Technician")}},
		{Kind: sections.Requirements, Heading: "Essential", Parts: []headings.Part{item("Full UK driving licence"), item("Level 3 qualification")}},
		{Kind: sections.Requirements, Heading: "Skills", Parts: []headings.Part{text("Essential"), item("Full UK driving licence."), item("Diagnostics experience")}},
	}
	a := AdOf("1", "Vehicle Technician", ss, func(string) bool { return false })
	got := map[string]string{}
	for _, c := range a.Chunks {
		got[string(c.Kind)] = c.Text
	}
	if got["summary"] != "We repair vans." {
		t.Errorf("summary: %q", got["summary"])
	}
	if want := "Essential\n- Full UK driving licence\n- Level 3 qualification\nEssential\n- Diagnostics experience"; got["requirements"] != want {
		t.Errorf("requirements:\n got %q\nwant %q", got["requirements"], want)
	}
}

// A sentence that says what the job is stays embedded, with the summary,
// though it's repeated across an agency's ads or in the company's text
// (finding 11, of 2026-0071's first round); a company section's list
// items stay too, as (b) takes its prose only (finding 12).
func TestJobSentenceStays(t *testing.T) {
	opening := "Example Teaching, a trusted supply teaching agency, is looking for passionate Primary Teachers & NQTs to work in schools across Carmarthenshire."
	ss := []sections.Section{
		{Kind: sections.Summary, Parts: []headings.Part{text(opening), text("Work that fits around you, every week of the year.")}},
		{Kind: sections.Company, Heading: "About Example Staffing", Parts: []headings.Part{
			text("We pride ourselves on our values and our people."),
			text("We are now looking for a dedicated Primary Teacher to join our Hastings team."),
			{Role: headings.Text, Text: "Season Ticket Loan Scheme", Item: true},
		}},
	}
	repeated := map[string]bool{opening: true, "Work that fits around you, every week of the year.": true}
	a := AdOf("1", "Primary Teachers Needed - Carmarthenshire", ss, func(s string) bool { return repeated[s] })
	got := map[string]string{}
	for _, c := range a.Chunks {
		got[string(c.Kind)] = c.Text
	}
	if want := opening + "\nWe are now looking for a dedicated Primary Teacher to join our Hastings team.\n- Season Ticket Loan Scheme"; got["summary"] != want {
		t.Errorf("summary:\n got %q\nwant %q", got["summary"], want)
	}
	if want := "summary: Work that fits around you, every week of the year.\ncompany: We pride ourselves on our values and our people."; got["boilerplate"] != want {
		t.Errorf("boilerplate:\n got %q\nwant %q", got["boilerplate"], want)
	}
}

// A list of short items that opens the ad, before its first sentence, is
// its terms, in the details, a place as its location (finding 8); and a
// referral scheme, wherever it is, is boilerplate, its reward no pay
// (finding 10).
func TestOpeningListAndReferrals(t *testing.T) {
	UsePlaces([]string{"Central London"})
	t.Cleanup(func() { UsePlaces(nil) })
	item := func(s string) headings.Part { return headings.Part{Role: headings.Text, Text: s, Item: true} }
	ss := []sections.Section{
		{Kind: sections.Summary, Parts: []headings.Part{
			item("Immediate start"), item("Central London"), item("Top London School"), item("Salary £190 - £300 per day"),
			text("English teacher required for a high-achieving all-girls school in Central London."),
			item("£100 Refer a Friend Scheme - earn rewards for referrals!"),
		}},
		{Kind: sections.Benefits, Heading: "Benefits", Parts: []headings.Part{item("Free parking"), item("Up to £250 refer a friend scheme")}},
	}
	cs := Of(ss, func(string) bool { return false })
	if got, want := kind(cs, sections.Summary).Text, "English teacher required for a high-achieving all-girls school in Central London."; got != want {
		t.Errorf("summary:\n got %q\nwant %q", got, want)
	}
	d := kind(cs, sections.Details)
	if want := "- Immediate start\n- Top London School\n- Salary £190 - £300 per day"; d.Text != want {
		t.Errorf("details:\n got %q\nwant %q", d.Text, want)
	}
	if len(d.Fields) != 1 || d.Fields[0] != (Field{"location", "Central London"}) {
		t.Errorf("the details' fields: %+v", d.Fields)
	}
	var pay []string
	for _, f := range d.Facts {
		if f.Kind == "pay" {
			pay = append(pay, f.Text)
		}
	}
	if !slices.Equal(pay, []string{"£190 - £300 per day"}) {
		t.Errorf("pay: %q, want the salary alone", pay)
	}
	if got, want := kind(cs, Boilerplate).Text, "summary: £100 Refer a Friend Scheme - earn rewards for referrals!\nbenefits: Up to £250 refer a friend scheme"; got != want {
		t.Errorf("boilerplate:\n got %q\nwant %q", got, want)
	}
}

// A short line atop the ad, before its first sentence, that states the
// job's terms is details: a place, or places, as its location, and a line
// with a term read in it as a line of facts, unless it's a line of the
// title's words, which says what the job is ("Part-Time Flatbed Driver").
// Roadmap 2026-0040's test set: 11 header lines judged details had stayed
// in the summary.
func TestHeaderTerms(t *testing.T) {
	UsePlaces([]string{"Bristol", "Derby", "Glasgow", "Harrow"})
	t.Cleanup(func() { UsePlaces(nil) })
	item := func(s string) headings.Part { return headings.Part{Role: headings.Text, Text: s, Item: true} }
	opening := "We are looking for a Flatbed Driver to join our busy depot team."
	ss := []sections.Section{{Kind: sections.Summary, Parts: []headings.Part{
		text("Part-Time Flexible 3.5 Tonne Flatbed Driver"),
		text("Harrow - Full-Time - October Start"),
		text("Typical Shifts are 7.30am-2.30pm and 2.30pm-9.30pm"),
		item("Bristol"),
		text("Derby or Glasgow"),
		text("Day Centre Support Worker"),
		text(opening),
		text("Glasgow"),
	}}}
	cs := AdOf("1", "Part-Time Flatbed Driver", ss, func(string) bool { return false }).Chunks
	want := "Part-Time Flexible 3.5 Tonne Flatbed Driver\nDay Centre Support Worker\n" + opening + "\nGlasgow"
	if got := kind(cs, sections.Summary).Text; got != want {
		t.Errorf("summary:\n got %q\nwant %q", got, want)
	}
	d := kind(cs, sections.Details)
	for _, l := range []string{"Harrow - Full-Time - October Start", "Typical Shifts are 7.30am-2.30pm and 2.30pm-9.30pm"} {
		if !strings.Contains(d.Text, l) {
			t.Errorf("the details lack %q: %q", l, d.Text)
		}
	}
	var places []string
	for _, f := range d.Fields {
		if f.Label == "location" {
			places = append(places, f.Value)
		}
	}
	if got, want := strings.Join(places, "; "), "Bristol; Derby or Glasgow"; got != want {
		t.Errorf("locations: got %q, want %q", got, want)
	}
}
