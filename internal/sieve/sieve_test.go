package sieve

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/nukopian/jdc-lab/internal/ads"
	"github.com/nukopian/jdc-lab/internal/chunk"
	"github.com/nukopian/jdc-lab/internal/facts"
	"github.com/nukopian/jdc-lab/internal/sections"
)

const html = `<p>We're hiring a welder in Leeds.</p>
<p><b>Requirements</b></p>
<ul><li>Coded welding</li><li>A forklift licence</li></ul>
<p><b>Salary</b>: £30,000</p>`

var none = func(string) bool { return false }

func TestChunksInOrderFieldsInTheDetails(t *testing.T) {
	a := OfAd(ads.Ad{ID: "1", Title: "Welder", HTML: html}, none)
	var kinds []string
	for _, c := range a.Chunks {
		kinds = append(kinds, string(c.Kind))
	}
	if got := strings.Join(kinds, ","); got != "title,summary,requirements,benefits,details" {
		t.Fatalf("chunks %s, want title,summary,requirements,benefits,details: the embedded first, then the details, as the chunker orders them", got)
	}
	if su := a.Chunks[1]; su.Text != "We're hiring a welder in Leeds." || su.Use != chunk.Embed {
		t.Errorf("summary %q (%s), want the opening, embedded", su.Text, su.Use)
	}
	if r := a.Chunks[2]; r.Text != "Essential\n\n- Coded welding\n- A forklift licence" || r.Use != chunk.Embed {
		t.Errorf("requirements %q (%s), want its items, embedded, its heading, which only names its kind, left out", r.Text, r.Use)
	}
	if b := a.Chunks[3]; b.Text != "Salary: £30,000" || b.Use != chunk.Embed {
		t.Errorf("benefits %q (%s), want the salary field's line, embedded (roadmap 2026-0088)", b.Text, b.Use)
	}
	if d := a.Chunks[4]; len(d.Fields) != 1 || d.Fields[0].Value != "£30,000" || d.Use != chunk.Metadata {
		t.Errorf("details %+v, want the salary field, as metadata", d)
	}
	if a.Unclassified != 0 {
		t.Errorf("unclassified %d, want none: every line placed", a.Unclassified)
	}
}

func TestHeadingsGiveSixKinds(t *testing.T) {
	h := `<p>We're hiring.</p><p><b>Responsibilities</b></p><ul><li>Weld frames</li></ul>` +
		`<p><b>Desirable</b></p><ul><li>A forklift licence</li></ul>` +
		`<p><b>About Us</b></p><p>We make frames for vans and lorries across the north.</p>` +
		`<p><b>Job Details</b></p><p>Full time</p><p>You will be working on a range of exciting projects for our clients.</p>`
	got := map[string]string{}
	for _, l := range Lines(chunk.SectionsOf(ads.Ad{ID: "1", Title: "Welder", HTML: h}), "Welder") {
		got[l.Text] = string(l.Kind)
	}
	for text, want := range map[string]string{
		"Weld frames":        "role",         // the responsibilities, in six kinds
		"A forklift licence": "requirements", // the desirable
		"We're hiring.":      "summary",      // the opening
		"We make frames for vans and lorries across the north.": "summary", // what the employer does, its setting (roadmap 2026-0106)
		"Full time": "details", // a term under a details heading
		"You will be working on a range of exciting projects for our clients.": "summary", // prose under one: the summary, as the chunker has it
	} {
		if got[text] != want {
			t.Errorf("%q: %s, want %s", text, got[text], want)
		}
	}
}

func TestSameTotalAsTheChunker(t *testing.T) {
	a := ads.Ad{ID: "1", Title: "Welder", HTML: html}
	if s, c := OfAd(a, none), chunk.OfAd(a, none); s.Tokens != c.Tokens {
		t.Errorf("the sieve's ad is %d tokens, the chunker's %d: they share the stages before placement", s.Tokens, c.Tokens)
	}
}

// lineOf returns how the sieve places text as the ad's only line, or,
// after enough lines before it, far from the top.
func lineOf(t *testing.T, text string, top bool) Line {
	t.Helper()
	h := "<p>" + text + "</p>"
	if !top {
		h = "<p><b>Zebra Crossing</b></p>" + strings.Repeat("<p>We make things that people use every day.</p>", 9) + h
	}
	ls := Lines(chunk.SectionsOf(ads.Ad{ID: "1", Title: "Welder", HTML: h}), "Welder")
	return ls[len(ls)-1]
}

func TestFactsPlaceTheJobsLines(t *testing.T) {
	for _, c := range []struct {
		text string
		top  bool
		kind string
		by   string
	}{
		{"£30,000 per annum", true, "benefits", ByPay + ", " + ByBarePay}, // its facts still the details' (roadmap 2026-0088)
		{"40 hours per week", false, "details", ByHours},
		{"Monday to Friday, 8am to 4pm", false, "details", BySchedule},
		{"This is a full-time, permanent role working with a friendly team in our busy workshop.", false, "summary", ByPattern + ", " + ByJobLine},
		{"Refer a friend and earn up to £250 for every successful referral.", false, "boilerplate", ByNotice},
		{"Acme Recruitment acts as an employment agency for permanent recruitment and an employment business for temporary workers.", true, "boilerplate", ByRecruiter},
		{"We offer temporary, contract and permanent roles across the region.", false, "boilerplate", ByRecruiter},
		{"Temporary / Permanent", true, "details", ByRangeAtTop},
		{"Temporary or permanent", true, "details", ByRangeAtTop + ", " + ByTerms}, // the job's terms atop the ad, as the chunker has them
		{"There is the option to make the role permanent for the right person in time.", false, "uncategorised", ""},
		{"Coded welding experience is essential.", false, "uncategorised", ""},
		{"This is a permanent contract with a friendly team in our busy workshop.", false, "summary", ByPattern + ", " + ByJobLine}, // one pattern, not a range
		{"There may be an opportunity to move to a permanent contract, although this is not guaranteed.", false, "uncategorised", ""},
		{"Within 48 hours of your shift you will be paid.", false, "uncategorised", ""},
		{"We have over 40 years of experience. We have placed 200 candidates into permanent positions.", false, "boilerplate", ByRecruiter},
		{"Whether you want to work full-time or part-time, we can help.", false, "boilerplate", ByRecruiter},
		{"Support contract renewals and customer retention activities.", false, "uncategorised", ""},
		{"This is a 6 month contract with a view to extend.", false, "summary", ByPattern + ", " + ByJobLine},
		{"6 month contract", false, "summary", ByPattern + ", " + ByJobLine}, // "6 month" set apart by no separator: not only facts (chunk.FactLine)
		{"Acme Limited, 1 High Street, Bracknell, RG12 1RT.", false, "uncategorised", ""},
	} {
		l := lineOf(t, c.text, c.top)
		if l.Text != c.text {
			t.Fatalf("read %q, want the line %q", l.Text, c.text)
		}
		if string(l.Kind) != c.kind || l.By != c.by {
			t.Errorf("%q (top %v): %s by %q, want %s by %q", c.text, c.top, l.Kind, l.By, c.kind, c.by)
		}
	}
}

func TestLinesAreChunkLinesInOrder(t *testing.T) {
	ss := chunk.SectionsOf(ads.Ad{ID: "1", Title: "Welder", HTML: html})
	want := chunk.Lines(ss, chunk.AdOf("1", "Welder", ss, none).Chunks, "Welder")
	got := Lines(ss, "Welder")
	if len(got) != len(want) {
		t.Fatalf("%d lines, chunk.Lines %d", len(got), len(want))
	}
	for i := range got {
		if got[i].Text != want[i].Text {
			t.Errorf("line %d: %q, chunk.Lines %q", i, got[i].Text, want[i].Text)
		}
	}
}

func TestNoLinesNoChunk(t *testing.T) {
	if cs := Of(nil, ""); cs != nil {
		t.Errorf("Of(nil) = %+v, want none", cs)
	}
}

func TestHeaderBlockDistilled(t *testing.T) {
	chunk.UsePlaces([]string{"Leeds", "Bradford"})
	defer chunk.UsePlaces(nil)
	h := `<p>Plumber Legionella Remedial</p><p>Leeds / Bradford</p><p>Telematics Engineer</p>` +
		`<p>We're looking for an experienced plumber to join our busy team in Leeds.</p><p>Leeds</p>`
	ls := Lines(chunk.SectionsOf(ads.Ad{ID: "1", Title: "Legionella Plumber", HTML: h}), "Legionella Plumber")
	want := []struct{ kind, by string }{
		{"title again", ByTitle},
		{"details", ByPlace},
		{"summary", ByOpening}, // not the title, not a place: the opening
		{"summary", ByOpening},
		{"summary", ByOpening}, // after the first sentence: not the header, but the opening
	}
	if len(ls) != len(want) {
		t.Fatalf("%d lines, want %d: %+v", len(ls), len(want), ls)
	}
	for i, w := range want {
		if string(ls[i].Kind) != w.kind || ls[i].By != w.by {
			t.Errorf("%q: %s by %q, want %s by %q", ls[i].Text, ls[i].Kind, ls[i].By, w.kind, w.by)
		}
	}
	cs := Of(chunk.SectionsOf(ads.Ad{ID: "1", Title: "Legionella Plumber", HTML: h}), "Legionella Plumber")
	i := slices.IndexFunc(cs, func(c chunk.Chunk) bool { return c.Kind == "details" })
	if i < 0 || len(cs[i].Fields) != 1 || cs[i].Fields[0] != (chunk.Field{Label: "location", Value: "Leeds / Bradford"}) {
		t.Errorf("chunks %+v, want details with the places as the location", cs)
	}
}

func TestTitleAgain(t *testing.T) {
	for _, c := range []struct {
		line, title string
		want        bool
	}{
		{"Legionella Remedial Plumber", "Plumber Legionella", true},
		{"Registered Manager - South Shields", "Registered Manager - Adult social care", true},
		{"Telecoms Cable Puller / Pre Enablement engineer", "Telecoms cable puller", true},
		{"Welder", "Welder", true},
		{"Telematics Engineer", "Auto Electrician", false},
		{"Senior Manager", "Registered Manager - Adult social care", false},                                         // one word shared of five
		{"Registered Manager for a large home with nursing and residential care beds", "Registered Manager", false}, // too much more
		{"We're hiring a welder in Leeds.", "Welder", false},                                                        // a sentence
		{"Are you a Welder", "Welder", false},                                                                       // speaking to the reader
	} {
		if got := titleAgain(c.line, c.title); got != c.want {
			t.Errorf("titleAgain(%q, %q) = %v, want %v", c.line, c.title, got, c.want)
		}
	}
}

func TestTheRecruitersLinesAreBoilerplate(t *testing.T) {
	h := `<p>We're hiring.</p><p><b>Requirements</b></p><ul><li>Coded welding</li></ul>` +
		`<p>All applications will be treated in the strictest confidence.</p>` +
		`<p>Apply today with your CV for immediate consideration.</p>` +
		`<p>Acme Ltd are acting as an Employment Agency in relation to this role.</p>` +
		`<p><b>Overview</b></p><ul><li>Manage customer orders from receipt to delivery</li></ul>` +
		`<p><b>Requirements</b></p><ul><li>Committed to safeguarding and inclusive education</li></ul>` +
		`<p>If you are a qualified Welder looking for your next role, apply today.</p>` +
		`<p>If you're interested, apply today and we will be in touch.</p>` +
		`<p><b>About Us</b></p><p>Acme is proud to be working with a school in Leeds who are looking to appoint a Welder.</p>` +
		`<p><b>Why join us?</b></p><p>We're proud to have been recognised as Employer of the Year for three years running.</p>`
	got := map[string]string{}
	for _, l := range Lines(chunk.SectionsOf(ads.Ad{ID: "1", Title: "Welder", HTML: h}), "Welder") {
		got[l.Text] = string(l.Kind) + " by " + l.By
	}
	for text, want := range map[string]string{
		"Coded welding": "requirements by " + ByHeading,
		"All applications will be treated in the strictest confidence.":                           "boilerplate by " + ByNotice,
		"Apply today with your CV for immediate consideration.":                                   "boilerplate by " + ByApplying,
		"Acme Ltd are acting as an Employment Agency in relation to this role.":                   "boilerplate by " + ByNotice,
		"Manage customer orders from receipt to delivery":                                         "role by " + ByWording,
		"We're proud to have been recognised as Employer of the Year for three years running.":    "boilerplate by " + ByPitch,
		"Acme is proud to be working with a school in Leeds who are looking to appoint a Welder.": "summary by " + BySetting,           // who's sought: the job's
		"Committed to safeguarding and inclusive education":                                       "requirements by " + BySafeguarding, // a statement of safeguarding (D15)
		"If you are a qualified Welder looking for your next role, apply today.":                  "requirements by " + ByWhoSuits,     // who'd suit, then a call: D13
		"If you're interested, apply today and we will be in touch.":                              "boilerplate by " + ByApplying,
	} {
		if got[text] != want {
			t.Errorf("%q: %s, want %s", text, got[text], want)
		}
	}
}

func TestOrderPlacesWhatsLeft(t *testing.T) {
	h := `<p>We're hiring a welder in Leeds to join our busy team.</p>` +
		`<p><b>Requirements</b></p><ul><li>Coded welding</li><li>Free parking</li></ul>` +
		`<p><b>About Acme</b></p><p>We make frames and parts for vans and lorries for customers across the north.</p>` +
		`<p><b>Your Day</b></p><ul><li>Carry out welding repairs</li><li>Maintain the welding bays</li><li>Read the drawings</li></ul>` +
		`<p><b>Next Steps</b></p><p>Our recruitment team will review your details.</p>`
	got := map[string]string{}
	for _, l := range Lines(chunk.SectionsOf(ads.Ad{ID: "1", Title: "Welder", HTML: h}), "Welder") {
		got[l.Text] = string(l.Kind)
	}
	for text, want := range map[string]string{
		"We're hiring a welder in Leeds to join our busy team.": "summary", // the opening
		"Free parking":              "benefits",     // closing the requirements, its opening a benefit's: placed again
		"Carry out welding repairs": "role",         // an unmapped heading, most of its lines tasks
		"Read the drawings":         "role",         // the same heading's majority
		"Coded welding":             "requirements", // its heading's, not at the end's run
	} {
		if got[text] != want {
			t.Errorf("%q: %s, want %s", text, got[text], want)
		}
	}
}

func TestWhatALineSaysSettlesItsKind(t *testing.T) {
	h := `<p><b>The school offers:</b></p><p>The school is committed to safeguarding and promoting the welfare of children. All appointments are subject to an enhanced DBS check.</p>` +
		`<p><b>Requirements</b></p><ul><li>Premium overtime rates at an additional £1 per hour</li><li>Coded welding</li></ul>` +
		`<p><b>Benefits</b></p><ul><li>Only candidates with permanent, unrestricted UK working rights will be considered, as visa sponsorship is not offered for this position.</li>` +
		`<li>Visa sponsorship is available for the right candidate.</li></ul>`
	got := map[string]string{}
	for _, l := range Lines(chunk.SectionsOf(ads.Ad{ID: "1", Title: "Welder", HTML: h}), "Welder") {
		got[l.Text] = string(l.Kind)
	}
	for text, want := range map[string]string{
		"Only candidates with permanent, unrestricted UK working rights will be considered, as visa sponsorship is not offered for this position.": "requirements", // whatever the heading, its "permanent" no work pattern (D17)
		"Visa sponsorship is available for the right candidate.":                                                                                   "benefits",     // offered (D17)
		"The school is committed to safeguarding and promoting the welfare of children. All appointments are subject to an enhanced DBS check.":    "requirements", // whatever the heading (D15)
		"Premium overtime rates at an additional £1 per hour":                                                                                      "benefits",     // whatever the heading (D16)
		"Coded welding": "requirements",
	} {
		if got[text] != want {
			t.Errorf("%q: %s, want %s", text, got[text], want)
		}
	}
}

// A line of terms whose pay is described as a perk is the benefits, to
// be embedded, its facts still the details'; a bare figure stays the
// details' alone (roadmap 2026-0087).
func TestDescribedPayIsABenefit(t *testing.T) {
	h := `<p><b>Package</b></p><ul><li>£45,000 - £50,000 basic + commission, company car or car allowance</li>` +
		`<li>£28,000 - £30,000 per annum</li><li>£17.38 per hour including holiday pay</li></ul>`
	ss := chunk.SectionsOf(ads.Ad{ID: "1", Title: "Area Sales Manager", HTML: h})
	got := map[string]string{}
	for _, l := range Lines(ss, "Area Sales Manager") {
		got[l.Text] = string(l.Kind)
	}
	for text, want := range map[string]string{
		"£45,000 - £50,000 basic + commission, company car or car allowance": "benefits",
		"£28,000 - £30,000 per annum":                                        "benefits", // a bare figure too (roadmap 2026-0088)
		"£17.38 per hour including holiday pay":                              "benefits",
	} {
		if got[text] != want {
			t.Errorf("%q: %s, want %s", text, got[text], want)
		}
	}
	var payFacts int
	for _, c := range Of(ss, "Area Sales Manager") {
		if c.Kind == sections.Details {
			for _, f := range c.Facts {
				if f.Kind == "pay" {
					payFacts++
				}
			}
		}
	}
	// A perk's word in the job's title is the title's, not a perk: the
	// wash-up's find. The line is still pay, a benefit, but alone.
	for title, line := range map[string]string{
		"Dental Nurse":         "Dental Nurse, £25,000 per annum, full time",
		"Training Coordinator": "Training Coordinator: £28,000 per annum",
		"Vehicle Technician":   "Vehicle Technician £32,000 per annum",
	} {
		h := `<p><b>Job details</b></p><ul><li>` + line + `</li><li>Monday to Friday</li></ul>`
		for _, l := range Lines(chunk.SectionsOf(ads.Ad{ID: "1", Title: title, HTML: h}), title) {
			if l.Text == line && (l.Kind != "benefits" || !strings.HasSuffix(l.By, ByBarePay)) {
				t.Errorf("%q in an ad for a %s: %s by %q, want benefits by %q", line, title, l.Kind, l.By, ByBarePay)
			}
		}
	}
	// A title naming its perks still has them read after the pay.
	title := "Trainee Recruitment Consultant - Uncapped Commission"
	h = `<p><b>Job details</b></p><ul><li>£28,000 + Uncapped Commission + Quarterly Promotion</li><li>Monday to Friday</li></ul>`
	for _, l := range Lines(chunk.SectionsOf(ads.Ad{ID: "1", Title: title, HTML: h}), title) {
		if strings.HasPrefix(l.Text, "£28,000") && l.Kind != "benefits" {
			t.Errorf("%q in an ad titled %q: %s, want benefits", l.Text, title, l.Kind)
		}
	}
	if payFacts != 3 {
		t.Errorf("%d pay facts in the details, want 3: a benefit's pay is still metadata", payFacts)
	}
}

// A recruiter saying what it is is its notice, boilerplate, whatever
// the heading; but not where the line says who's sought too, as an
// agency hiring for itself does.
func TestARecruiterSayingWhatItIs(t *testing.T) {
	h := `<p><b>The Candidate:</b></p><ul><li>Full clean driving licence</li>` +
		`<li>Acme Sourcing is a specialist recruiter for Engineering, IT, and Science roles ranging from mid to senior-level positions.</li></ul>` +
		`<p><b>About Us</b></p><p>Example Education is an award-winning recruitment business looking for ambitious graduates to join our Birmingham team.</p>`
	got := map[string]string{}
	for _, l := range Lines(chunk.SectionsOf(ads.Ad{ID: "1", Title: "Project Engineer", HTML: h}), "Project Engineer") {
		got[l.Text] = string(l.Kind)
	}
	if k := got["Acme Sourcing is a specialist recruiter for Engineering, IT, and Science roles ranging from mid to senior-level positions."]; k != "boilerplate" {
		t.Errorf("the recruiter saying what it is: %s, want boilerplate", k)
	}
	if k := got["Example Education is an award-winning recruitment business looking for ambitious graduates to join our Birmingham team."]; k == "boilerplate" {
		t.Error("an agency saying who it seeks for itself taken for its notice")
	}
}

// A job's reference is the recruiter's, boilerplate, wherever it is: a
// short line, or one asking for it to be quoted; a line of terms with
// one keeps its facts.
func TestAJobsReferenceIsBoilerplate(t *testing.T) {
	h := `<p><b>Benefits</b></p><ul><li>Company pension</li><li>Job Ref: 1G4S (G139)</li></ul>` +
		`<p>JOB REF - 5464 - (url removed)</p>` +
		`<p>£28,000 - £30,000 | Job Ref: 1234</p>`
	ss := chunk.SectionsOf(ads.Ad{ID: "1", Title: "Chef", HTML: h})
	got := map[string]string{}
	for _, l := range Lines(ss, "Chef") {
		got[l.Text] = string(l.Kind)
	}
	for _, text := range []string{"Job Ref: 1G4S (G139)", "JOB REF - 5464 - (url removed)", "£28,000 - £30,000 | Job Ref: 1234"} {
		if got[text] != "boilerplate" {
			t.Errorf("%q: %s, want boilerplate", text, got[text])
		}
	}
	if got["Company pension"] != "benefits" {
		t.Errorf("Company pension: %s, want benefits", got["Company pension"])
	}
	pay := false
	for _, c := range Of(ss, "Chef") {
		for _, f := range c.Facts {
			pay = pay || f.Kind == "pay"
		}
	}
	if !pay {
		t.Error("the terms line's pay lost from the details with its reference")
	}
}

// A classifier ranking too few lines, or too few kinds, is an error, not
// a panic (the wash-up's find).
func TestClassifyShortRanking(t *testing.T) {
	ss := chunk.SectionsOf(ads.Ad{ID: "1", Title: "Welder", HTML: `<p><b>Odds and Ends</b></p><p>The workshop sits by the canal.</p>`})
	for name, f := range map[string]func(hs, ts []string) ([][]string, error){
		"too few lines": func(hs, ts []string) ([][]string, error) { return nil, nil },
		"too few kinds": func(hs, ts []string) ([][]string, error) {
			out := make([][]string, len(ts))
			for i := range out {
				out[i] = []string{"role"}
			}
			return out, nil
		},
	} {
		if _, err := (Options{Classify: f}).Lines(ss, "Welder"); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
}

// A heading goes with its lines, not to the uncategorised, whatever
// placed them (the wash-up's find): a company's heading over its pitch
// with the boilerplate, a learned heading with its lines, a details
// heading over fields alone with the details.
func TestAHeadingGoesWithItsLines(t *testing.T) {
	h := `<p>We are hiring a welder to join our busy team in Leeds this spring.</p>` +
		`<p><b>About Us</b></p><p>We are proud to be the leading award winning maker of frames since 1902.</p>` +
		`<p><b>Odds and Ends</b></p><ul><li>Free parking</li><li>A pension</li></ul>` +
		`<p><b>Job Details</b></p><p><b>Salary:</b> £30,000</p>`
	ss := chunk.SectionsOf(ads.Ad{ID: "1", Title: "Welder", HTML: h})
	cs, err := Options{Learned: map[string]sections.Kind{"odds and ends": "benefits"}}.Of(ss, "Welder")
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range cs {
		if c.Kind == Uncategorised {
			t.Errorf("headings left uncategorised: %q", c.Text)
		}
		if c.Kind == "benefits" && !strings.Contains(c.Text, "Odds and Ends") {
			t.Errorf("the benefits lack their learned heading: %q", c.Text)
		}
	}
}

func TestHeaderTermsAreDetails(t *testing.T) {
	h := `<p>Harrow - Full-Time - October Start</p><p>Part-Time Flatbed Driver</p>` +
		`<p>We're looking for a driver to join our busy team in Harrow this autumn.</p>`
	got := map[string]string{}
	for _, l := range Lines(chunk.SectionsOf(ads.Ad{ID: "1", Title: "Flatbed Driver", HTML: h}), "Flatbed Driver") {
		got[l.Text] = string(l.Kind)
	}
	if got["Harrow - Full-Time - October Start"] != "details" {
		t.Errorf("the job's terms atop the ad: %s, want details", got["Harrow - Full-Time - October Start"])
	}
	if got["Part-Time Flatbed Driver"] == "details" {
		t.Error("a line of the title's words, with a work pattern, taken for terms: it says what the job is")
	}
}

func TestSentencesTakesTheRecruitersOutOfAJobParagraph(t *testing.T) {
	h := `<p><b>Requirements</b></p><p>You must hold a CSCS card. You must have two years of experience. Thank you.</p>` +
		`<p><b>About Us</b></p><p>Acme are acting as an employment agency. We place welders across the north. Life is busy.</p>`
	ss := chunk.SectionsOf(ads.Ad{ID: "1", Title: "Welder", HTML: h})
	if whole := Lines(ss, "Welder"); len(whole) != 2 {
		t.Fatalf("by default, %d lines, want the two paragraphs whole", len(whole))
	}
	got, err := Options{Sentences: true}.Lines(ss, "Welder")
	if err != nil {
		t.Fatal(err)
	}
	var lines []string
	for _, l := range got {
		lines = append(lines, fmt.Sprintf("%s|%s|%d|%d", l.Text, l.Kind, l.Part(), l.Sentence))
	}
	want := []string{
		"You must hold a CSCS card. You must have two years of experience.|requirements|0|0", // what's left, its kind
		"Thank you.|boilerplate|0|3", // taken out, its place in the paragraph
		"Acme are acting as an employment agency. We place welders across the north. Life is busy.|boilerplate|1|0", // a boilerplate paragraph kept whole
	}
	if fmt.Sprint(lines) != fmt.Sprint(want) {
		t.Errorf("lines\n%s\nwant\n%s", strings.Join(lines, "\n"), strings.Join(want, "\n"))
	}
}

func TestSentencesLeavesTheSummarysPitch(t *testing.T) {
	h := `<p>We're hiring a welder in Leeds to join our busy team. We're proud to have been recognised as Employer of the Year. Thank you.</p>`
	got, err := Options{Sentences: true}.Lines(chunk.SectionsOf(ads.Ad{ID: "1", Title: "Welder", HTML: h}), "Welder")
	if err != nil {
		t.Fatal(err)
	}
	var texts []string
	for _, l := range got {
		texts = append(texts, string(l.Kind)+": "+l.Text)
	}
	want := []string{
		"summary: We're hiring a welder in Leeds to join our busy team. We're proud to have been recognised as Employer of the Year.",
		"boilerplate: Thank you.",
	}
	if fmt.Sprint(texts) != fmt.Sprint(want) {
		t.Errorf("lines %q, want %q: the pitch stays in the summary, the notice comes out", texts, want)
	}
}

func TestSafeguardingAndTheRightToWorkGoLast(t *testing.T) {
	h := `<p><b>Requirements</b></p><ul><li>All appointments are subject to an enhanced DBS check.</li>` +
		`<li>You must have the right to work in the UK.</li><li>Coded welding</li><li>A forklift licence</li></ul>`
	for _, c := range Of(chunk.SectionsOf(ads.Ad{ID: "1", Title: "Welder", HTML: h}), "Welder") {
		if c.Kind != "requirements" {
			continue
		}
		// Their last paragraph, prose (roadmap 2026-0080, D3).
		want := "Essential\n\n- Coded welding\n- A forklift licence\nAll appointments are subject to an enhanced DBS check. You must have the right to work in the UK."
		if c.Text != want {
			t.Errorf("requirements:\n%s\nwant\n%s", c.Text, want)
		}
		return
	}
	t.Error("no requirements chunk")
}

// TestClassifyPlacesWhatsLeft checks that Classify places the lines no
// step placed and the job's lines no step gave a kind, and only those,
// and that a job's line, with its facts, isn't made boilerplate (D4).
func TestClassifyPlacesWhatsLeft(t *testing.T) {
	h := `<p><b>Requirements</b></p><ul><li>Coded welding</li></ul>` +
		`<p><b>Odds and Ends</b></p><p>The workshop sits by the canal.</p><p>The pay is £14.50 per hour, and the crew of fabricators you join is friendly and patient.</p>`
	ss := chunk.SectionsOf(ads.Ad{ID: "1", Title: "Welder", HTML: h})
	var asked []string
	always := func(headings, texts []string) ([][]string, error) {
		asked = append(asked, texts...)
		out := make([][]string, len(texts))
		for i := range out {
			out[i] = []string{"boilerplate", "role", "summary", "requirements", "benefits", "details"}
		}
		return out, nil
	}
	got, err := Options{Classify: always}.Lines(ss, "Welder")
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		"Coded welding":                   "requirements by " + ByHeading,
		"The workshop sits by the canal.": "boilerplate by " + ByClassifier,
		"The pay is £14.50 per hour, and the crew of fabricators you join is friendly and patient.": "role by pay, " + ByClassifier, // the likeliest but boilerplate
	}
	for _, l := range got {
		if g := string(l.Kind) + " by " + l.By; g != want[l.Text] {
			t.Errorf("%q: %s, want %s", l.Text, g, want[l.Text])
		}
	}
	if fmt.Sprint(asked) != "[The workshop sits by the canal. The pay is £14.50 per hour, and the crew of fabricators you join is friendly and patient.]" {
		t.Errorf("asked of %q: want only the lines left", asked)
	}
}

// TestManyLinesAsksOnce checks that ManyLines places each ad as Lines
// does, asking the classifier once for every ad's lines left.
func TestManyLinesAsksOnce(t *testing.T) {
	calls := 0
	first := func(headings, texts []string) ([][]string, error) {
		calls++
		out := make([][]string, len(texts))
		for i := range out {
			out[i] = []string{"role", "summary", "requirements", "benefits", "details", "boilerplate"}
		}
		return out, nil
	}
	o := Options{Classify: first}
	var as []Sectioned
	for _, h := range []string{html, `<p><b>Odds and Ends</b></p><p>The workshop sits by the canal.</p>`, `<p>Coded welding</p>`} {
		as = append(as, Sectioned{Title: "Welder", Sections: chunk.SectionsOf(ads.Ad{ID: "1", Title: "Welder", HTML: h})})
	}
	many, err := o.ManyLines(as)
	if err != nil {
		t.Fatal(err)
	}
	if calls != 1 {
		t.Errorf("asked %d times, want once", calls)
	}
	for i, a := range as {
		one, err := o.Lines(a.Sections, a.Title)
		if err != nil {
			t.Fatal(err)
		}
		if fmt.Sprint(one) != fmt.Sprint(many[i]) {
			t.Errorf("ad %d: alone\n%v\namong others\n%v", i, one, many[i])
		}
	}
}

// TestAHeadingNamingItsKindGoes checks that a heading that only names its
// chunk's kind isn't in the chunk's text, and one that says more is.
func TestAHeadingNamingItsKindGoes(t *testing.T) {
	h := `<p><b>Job Responsibilities:</b></p><ul><li>Carry out welding repairs</li></ul>` +
		`<p><b>Your Day on the Tools</b></p><ul><li>Maintain the welding bays</li></ul>`
	for _, c := range Of(chunk.SectionsOf(ads.Ad{ID: "1", Title: "Welder", HTML: h}), "Welder") {
		if c.Kind != "role" {
			continue
		}
		if strings.Contains(c.Text, "Job Responsibilities") {
			t.Errorf("the role's text holds its heading:\n%s", c.Text)
		}
		if !strings.Contains(c.Text, "Carry out welding repairs") {
			t.Errorf("the role lost its line:\n%s", c.Text)
		}
		return
	}
	t.Error("no role chunk")
}

// A field's facts are the details', as the chunker lists them: "Salary:
// £55,000 - £65,000" written as a field is pay still (the sieve left
// them out until 2026-12-09); but not in what the employer says of
// itself or of applying.
func TestAFieldsFactsAreListed(t *testing.T) {
	h := `<p><strong>Job Title</strong>: Embedded Software Engineer<br><strong>Location</strong>: Cambridge (On-Site)<br>` +
		`<strong>Salary</strong>: &pound;55,000 - &pound;65,000 + Bonus &amp; Benefits (Depending on Experience)</p>` +
		`<p>You will write software for medical devices, working closely with the hardware team every day.</p>`
	ss := chunk.SectionsOf(ads.Ad{ID: "1", Title: "Software Engineer", HTML: h})
	var pay []string
	for _, c := range Of(ss, "Software Engineer") {
		for _, f := range c.Facts {
			if f.Kind == "pay" {
				pay = append(pay, f.Text)
			}
		}
	}
	if !slices.Equal(pay, []string{"£55,000 - £65,000"}) {
		t.Errorf("pay facts %q, want the salary field's", pay)
	}
}

// A field of pay is the benefits too, its line embedded, as a line of
// pay is (roadmap 2026-0088); it stays a field of the details, its pay a
// fact. A field of no pay stays the details' alone.
func TestAFieldOfPayIsABenefit(t *testing.T) {
	h := `<p><strong>Location</strong>: Cambridge (On-Site)<br>` +
		`<strong>Salary</strong>: &pound;55,000 - &pound;65,000 + Bonus &amp; Benefits</p>` +
		`<p>You will write software for medical devices, working closely with the hardware team every day.</p>`
	var benefits string
	var fields []string
	for _, c := range Of(chunk.SectionsOf(ads.Ad{ID: "1", Title: "Software Engineer", HTML: h}), "Software Engineer") {
		switch c.Kind {
		case sections.Benefits:
			benefits = c.Text
		case sections.Details:
			for _, f := range c.Fields {
				fields = append(fields, f.Label)
			}
		}
	}
	if benefits != "Salary: £55,000 - £65,000 + Bonus & Benefits" {
		t.Errorf("benefits %q, want the salary field's line", benefits)
	}
	if !slices.Equal(fields, []string{"location", "salary"}) {
		t.Errorf("the details' fields %q, want location and salary", fields)
	}
}

// A heading only naming the benefits in other words, "REWARDS PACKAGE",
// is left out of the chunk, as "Benefits" is.
func TestARewardsPackageHeadingIsLeftOut(t *testing.T) {
	for _, heading := range []string{"REWARDS PACKAGE", "Benefits Package", "Package Description:"} {
		h := `<p>We are hiring a care assistant to join our friendly team at the home.</p><p><b>` + heading + `</b></p><ul><li>Free meals on shift</li><li>Company pension</li></ul>`
		benefits := false
		for _, c := range Of(chunk.SectionsOf(ads.Ad{ID: "1", Title: "Care Assistant", HTML: h}), "Care Assistant") {
			if c.Kind == sections.Benefits {
				benefits = true
				if c.Text != "- Free meals on shift\n- Company pension" {
					t.Errorf("%q: benefits %q, want its items alone", heading, c.Text)
				}
			}
		}
		if !benefits {
			t.Errorf("%q: no benefits chunk", heading)
		}
	}
}

// A closing string of keywords between bars, six items or more in the
// ad's last lines, bold or not, is a keywords field of the details,
// metadata, not embedded (roadmap 2026-0029, D1); a strapline of the
// job's terms atop the ad is not.
func TestClosingKeywordsAreAField(t *testing.T) {
	const kw = "Installation | Project Engineer | LEV | Dust| Extraction | Duct| Fume | Mechanical | Electrical | M&E | Project Management | Greater Manchester | Wigan | Warrington"
	body := `<p>We are looking for a project engineer to deliver extraction projects across the North West.</p>` +
		`<p><b>Requirements</b></p><ul><li>Experience of duct installation</li><li>A full driving licence</li></ul>`
	for name, closing := range map[string]string{
		"bold":  `<p><strong>` + strings.ReplaceAll(kw, "&", "&amp;") + `</strong></p>`,
		"plain": `<p>` + strings.ReplaceAll(kw, "&", "&amp;") + `</p>`,
	} {
		var keywords string
		for _, c := range Of(chunk.SectionsOf(ads.Ad{ID: "1", Title: "Project Engineer", HTML: body + closing}), "Project Engineer") {
			if c.Use == chunk.Embed && strings.Contains(c.Text, "Warrington") {
				t.Errorf("%s: the keywords embedded, in the %s: %q", name, c.Kind, c.Text)
			}
			for _, f := range c.Fields {
				if f.Label == "keywords" {
					keywords = f.Value
				}
			}
		}
		if keywords != kw {
			t.Errorf("%s: keywords field %q, want the closing line", name, keywords)
		}
	}
	// Atop the ad, a line of the job's terms between bars is the header's.
	top := `<p>Project Engineer | Wigan | Permanent | Full Time | £45,000 | Hybrid</p>` + body
	for _, c := range Of(chunk.SectionsOf(ads.Ad{ID: "1", Title: "Project Engineer", HTML: top}), "Project Engineer") {
		for _, f := range c.Fields {
			if f.Label == "keywords" {
				t.Errorf("a strapline atop the ad read as keywords: %q", f.Value)
			}
		}
	}
}

// A list under a heading "Keywords" is a keywords field too, its items
// between bars, wherever it is (roadmap 2026-0029).
func TestAListOfKeywordsIsAField(t *testing.T) {
	for _, heading := range []string{"Keywords", "Key Words:"} {
		h := `<p>We are looking for a senior accountant to join a growing practice in the city centre.</p>` +
			`<p><b>` + heading + `</b></p><ul><li>Accounts Senior</li><li>Senior Accountant</li><li>ACA</li></ul>` +
			`<p>Please apply today with your CV, and we will be in touch within two working days.</p>`
		var keywords string
		for _, c := range Of(chunk.SectionsOf(ads.Ad{ID: "1", Title: "Senior Accountant", HTML: h}), "Senior Accountant") {
			if c.Use == chunk.Embed && strings.Contains(c.Text, "ACA") {
				t.Errorf("%q: the keywords embedded, in the %s: %q", heading, c.Kind, c.Text)
			}
			for _, f := range c.Fields {
				if f.Label == "keywords" || f.Label == "key words" {
					keywords = f.Value
				}
			}
		}
		if keywords != "Accounts Senior | Senior Accountant | ACA" {
			t.Errorf("%q: keywords field %q, want the list's items between bars", heading, keywords)
		}
	}
}

// "The Successful Sales Engineer Will Need:" heads the requirements, its
// lines placed by it and it their first line, not uncategorised, though
// the recruiter's lines follow it in the same section.
func TestWillNeedHeadsTheRequirements(t *testing.T) {
	h := `<p>We are looking for a sales engineer to sell machinery across the Midlands and the North.</p>` +
		`<p><strong>The Successful Sales Engineer Will Need:</strong></p>` +
		`<p>* Technical sales or business development experience<br> * A full UK driving licence and willingness to travel</p>` +
		`<p>Please apply or contact us for immediate consideration.</p>`
	var req string
	for _, c := range Of(chunk.SectionsOf(ads.Ad{ID: "1", Title: "Sales Engineer", HTML: h}), "Sales Engineer") {
		if c.Kind == Uncategorised {
			t.Errorf("uncategorised: %q", c.Text)
		}
		if c.Kind == sections.Requirements {
			req = c.Text
		}
	}
	if !strings.HasPrefix(req, "The Successful Sales Engineer Will Need:\n- Technical sales or business development experience") {
		t.Errorf("requirements %q, want the heading and the lines under it", req)
	}
}

// A known heading places its list, not the recruiter's sign-off that
// runs on after it with no heading between: "Please visit our website…"
// is left to the later steps, as it was under a heading of no known kind.
func TestAHeadingPlacesItsListNotTheSignOff(t *testing.T) {
	h := `<p>We are looking for a sales engineer to sell machinery across the Midlands and the North.</p>` +
		`<p><strong>The Successful Sales Engineer Will Need:</strong></p>` +
		`<p>* Technical sales or business development experience<br> * A full UK driving licence and willingness to travel</p>` +
		`<p>Please visit our website to view other positions we are currently handling.</p>`
	seen := 0
	for _, l := range Lines(chunk.SectionsOf(ads.Ad{ID: "1", Title: "Sales Engineer", HTML: h}), "Sales Engineer") {
		if strings.HasPrefix(l.Text, "Please visit") {
			seen++
			if strings.Contains(l.By, ByHeading) {
				t.Errorf("%q placed by its heading: %s", l.Text, l.Kind)
			}
		}
		if strings.HasPrefix(l.Text, "Technical sales") {
			seen++
			if l.Kind != sections.Requirements {
				t.Errorf("%q: %s, want requirements, by its heading", l.Text, l.Kind)
			}
		}
	}
	if seen != 2 {
		t.Errorf("found %d of the 2 lines tested", seen)
	}
}

// Past the list, a short line is still its heading's ("Experience in a
// similar role required"); and under a details heading, every line.
func TestAHeadingPlacesShortLinesPastItsList(t *testing.T) {
	h := `<p>We are looking for a sales engineer to sell machinery across the Midlands and the North.</p>` +
		`<p><strong>Requirements</strong></p><ul><li>Technical sales experience</li><li>A full UK driving licence</li></ul>` +
		`<p>Experience in a similar role required</p>` +
		`<p><strong>Job details</strong></p><ul><li>Monday to Friday</li></ul><p>(phone number removed)</p>`
	got := map[string]string{}
	for _, l := range Lines(chunk.SectionsOf(ads.Ad{ID: "1", Title: "Sales Engineer", HTML: h}), "Sales Engineer") {
		got[l.Text] = string(l.Kind)
	}
	for text, want := range map[string]string{
		"Experience in a similar role required": "requirements",
		"(phone number removed)":                "details",
	} {
		if got[text] != want {
			t.Errorf("%q: %s, want %s, by its heading", text, got[text], want)
		}
	}
}

// A strapline atop the ad, the title followed by places, terms, pay and
// perks, is split at " | ", " + " and " - ", not inside a range of pay,
// and each piece placed (roadmap 2026-0089, D1 and D2): the title left
// out, a place the details', pay and the perks joined to it by "+" the
// benefits, the rest the summary.
func TestAStraplineIsSplitIntoItsPieces(t *testing.T) {
	chunk.UsePlaces([]string{"Glasgow", "Essex", "Birmingham", "Darwen"})
	defer chunk.UsePlaces(nil)
	const body = `<p>Earn commission selling high-value machinery while taking ownership of a large territory across the region.</p>`
	for _, c := range []struct {
		title, strapline string
		want             map[string]string
	}{
		{"Sales Engineer", "Sales Engineer Birmingham £45,000 - £50,000 + Commission + Training + Progression", map[string]string{
			"Sales Engineer": "title again", "Birmingham £45,000 - £50,000": "benefits",
			"Commission": "benefits", "Training": "benefits", "Progression": "benefits",
		}},
		{"Construction Project Manager", "Construction Project Manager | Main Contractor | Essex | £55,000-£65,000 + Bonus + Benefits", map[string]string{
			// The title is a repeat the headings stage split off, no line.
			"Main Contractor": "summary", "Essex": "details",
			"£55,000-£65,000": "benefits", "Bonus": "benefits", "Benefits": "benefits",
		}},
		{"Support Worker", "Support Worker | ASAP Start | 6 months | £13.50 per hour", map[string]string{
			"ASAP Start": "details", "6 months": "details", "£13.50 per hour": "benefits",
		}},
		// " / " is a mark where it's repeated; "Temp/Perm", unspaced, is
		// one piece.
		{"Manufacturing Engineer", "Manufacturing Engineer / Darwen / £40,000 to £50,000 Per Annum / Temp/Perm / 4-Day Working Week", map[string]string{
			"Darwen": "details", "£40,000 to £50,000 Per Annum": "benefits", "Temp/Perm": "details",
		}},
		{"Mobile Tyre Fitter", "Mobile Tyre Fitter | Glasgow | Up to £31,000 plus generous monthly bonus and genuine progression", map[string]string{
			"Mobile Tyre Fitter": "title again", "Glasgow": "details",
			"Up to £31,000 plus generous monthly bonus and genuine progression": "benefits",
		}},
	} {
		got := map[string]string{}
		for _, l := range Lines(chunk.SectionsOf(ads.Ad{ID: "1", Title: c.title, HTML: "<p>" + c.strapline + "</p>" + body}), c.title) {
			got[l.Text] = string(l.Kind)
		}
		for text, want := range c.want {
			if got[text] != want {
				t.Errorf("%q, of %q: %q, want %s", text, c.strapline, got[text], want)
			}
		}
		if _, ok := got[c.strapline]; ok {
			t.Errorf("%q kept whole", c.strapline)
		}
	}
	// Nor is the title made longer with a slash.
	for _, l := range Lines(chunk.SectionsOf(ads.Ad{ID: "1", Title: "HGV Technician", HTML: "<p>HGV Technician / HGV Mechanic | Leeds | £40,000</p>" + body}), "HGV Technician") {
		if strings.HasPrefix(l.Text, "/") {
			t.Errorf("a slash's fragment: %q, %s", l.Text, l.Kind)
		}
	}
	// Prose that opens with the title is no strapline.
	const prose = "Quantity Surveyor - our client is a leading contractor searching for a Quantity Surveyor. Salary is £40,000, plus bonus."
	for _, l := range Lines(chunk.SectionsOf(ads.Ad{ID: "1", Title: "Quantity Surveyor", HTML: "<p>" + prose + "</p>" + body}), "Quantity Surveyor") {
		if l.piece {
			t.Errorf("prose split as a strapline: %q, %s", l.Text, l.Kind)
		}
	}
	// Its pay is a fact of the details once.
	var pay []string
	for _, c := range Of(chunk.SectionsOf(ads.Ad{ID: "1", Title: "Sales Engineer", HTML: "<p>Sales Engineer Birmingham £45,000 - £50,000 + Commission</p>" + body}), "Sales Engineer") {
		for _, f := range c.Facts {
			if f.Kind == "pay" {
				pay = append(pay, f.Text)
			}
		}
	}
	if !slices.Equal(pay, []string{"£45,000 - £50,000"}) {
		t.Errorf("pay facts %q, want the strapline's once", pay)
	}
}

// A line of pieces between bars with label symbols, wherever it is, is
// a strapline: its symbols go, no label is written, and its pieces are
// placed as a strapline's (roadmap 2026-0027, D1).
func TestAStraplineOfSymbolsIsSplit(t *testing.T) {
	chunk.UsePlaces([]string{"Scunthorpe"})
	defer chunk.UsePlaces(nil)
	h := `<p>We are looking for a vehicle technician to join a busy main dealer workshop in the town.</p>` +
		`<p><b>The role</b></p><p>📍 Scunthorpe | 💰 Up to £24 per hour + Bonus | 🕐 Monday to Friday | 📋 Permanent</p>`
	got := map[string]string{}
	for _, l := range Lines(chunk.SectionsOf(ads.Ad{ID: "1", Title: "Vehicle Technician", HTML: h}), "Vehicle Technician") {
		got[l.Text] = string(l.Kind)
	}
	for text, want := range map[string]string{
		"Scunthorpe": "details", "Up to £24 per hour": "benefits", "Bonus": "benefits",
		"Monday to Friday": "details", "Permanent": "details",
	} {
		if got[text] != want {
			t.Errorf("%q: %q, want %s (all: %q)", text, got[text], want, got)
		}
	}
}

// The role's prose and its responsibilities, where the boundary between
// them is clear, a responsibilities heading or a list after the prose,
// are one chunk with "Responsibilities" over the list, in place of any
// heading it had (roadmap 2026-0080, D1); the requirements' essential
// and desirable one chunk with "Desirable" over the desirable (D2), and
// the right to work its last paragraph, prose (D3).
func TestRoleAndRequirementsSubheaded(t *testing.T) {
	const intro = `<p>We are looking for a project engineer to deliver extraction projects across the North West.</p>`
	for name, c := range map[string]struct {
		html string
		kind sections.Kind
		want string
	}{
		"responsibilities headed": {
			`<p><b>The role</b></p><p>You will lead a small team delivering ventilation projects across the region.</p>` +
				`<p><b>Your Role Will Include:</b></p><ul><li>Managing project budgets</li><li>Reporting to the director</li></ul>`,
			sections.Role, "You will lead a small team delivering ventilation projects across the region.\n\nResponsibilities\n\n- Managing project budgets\n- Reporting to the director",
		},
		"responsibilities listed": {
			`<p><b>About the role</b></p><p>You will lead a small team delivering ventilation projects across the region.</p>` +
				`<ul><li>Managing project budgets</li><li>Reporting to the director</li></ul>`,
			sections.Role, "You will lead a small team delivering ventilation projects across the region.\n\nResponsibilities\n\n- Managing project budgets\n- Reporting to the director",
		},
		"a list before the responsibilities heading": {
			`<p><b>The role</b></p><p>You will lead a small team delivering ventilation projects across the region.</p>` +
				`<ul><li>Managing project budgets</li></ul><p><b>Key Responsibilities:</b></p><ul><li>Reporting to the director</li></ul>`,
			sections.Role, "You will lead a small team delivering ventilation projects across the region.\n- Managing project budgets\n- Reporting to the director",
		},
		"desirable headed": {
			`<p><b>Requirements</b></p><ul><li>A degree in mechanical engineering</li><li>Experience of AutoCAD</li></ul>` +
				`<p><b>Nice to have:</b></p><ul><li>A forklift licence</li></ul>`,
			sections.Requirements, "Essential\n\n- A degree in mechanical engineering\n- Experience of AutoCAD\n\nDesirable\n\n- A forklift licence",
		},
		"desirable worded, the right to work last": {
			`<p><b>Requirements</b></p><ul><li>A degree in mechanical engineering</li><li>Right to work in the UK</li>` +
				`<li>Experience of AutoCAD</li><li>Experience of SAP would be an advantage</li></ul>`,
			sections.Requirements, "Essential\n\n- A degree in mechanical engineering\n- Experience of AutoCAD\n\nDesirable\n\n- Experience of SAP would be an advantage\nRight to work in the UK",
		},
		"essential headed, after prose": {
			`<p><b>Requirements</b></p><p>We are looking for an experienced engineer with a strong technical background.</p>` +
				`<p><b>Essential criteria:</b></p><ul><li>A degree in mechanical engineering</li></ul>` +
				`<p><b>Desirable:</b></p><ul><li>A forklift licence</li></ul>`,
			sections.Requirements, "We are looking for an experienced engineer with a strong technical background.\n\nEssential\n\n- A degree in mechanical engineering\n\nDesirable\n\n- A forklift licence",
		},
		"essential headed, no prose first": {
			`<p><b>Essential criteria:</b></p><ul><li>A degree in mechanical engineering</li></ul>` +
				`<p><b>Desirable:</b></p><ul><li>A forklift licence</li></ul>`,
			sections.Requirements, "Essential\n\n- A degree in mechanical engineering\n\nDesirable\n\n- A forklift licence",
		},
		"a desirable heading, the boundary unclear": {
			`<p><b>Requirements</b></p><ul><li>A degree in mechanical engineering</li></ul>` +
				`<p><b>Desirable Experience</b></p><ul><li>A forklift licence</li></ul>` +
				`<p><b>Essential skills</b></p><ul><li>Experience of AutoCAD</li></ul>`,
			sections.Requirements, "- A degree in mechanical engineering\n\nDesirable\n\n- A forklift licence\n\nEssential\n\n- Experience of AutoCAD",
		},
		"desirable worded \"is an advantage\"": {
			`<p><b>Requirements</b></p><ul><li>A degree in mechanical engineering</li><li>Exposure to Python, SQL, or Excel is an advantage</li></ul>`,
			sections.Requirements, "Essential\n\n- A degree in mechanical engineering\n\nDesirable\n\n- Exposure to Python, SQL, or Excel is an advantage",
		},
		"essential headed, a heading not prose": {
			`<p><b>Essential Experience & Skills</b></p><ul><li>A degree in mechanical engineering</li></ul>` +
				`<p><b>Desirable:</b></p><ul><li>A forklift licence</li></ul>`,
			sections.Requirements, "Essential\n\n- A degree in mechanical engineering\n\nDesirable\n\n- A forklift licence",
		},
		"essential listed, desirable after": {
			`<p><b>Requirements</b></p><p>We need someone who loves building reliable trading software for our clients.</p>` +
				`<ul><li>Strong commercial C++ experience</li><li>Experience with AWS/cloud platforms</li></ul>` +
				`<p><b>Desirable</b></p><p>Open Banking, fintech/payments or React experience.</p>`,
			sections.Requirements, "We need someone who loves building reliable trading software for our clients.\n\nEssential\n\n- Strong commercial C++ experience\n- Experience with AWS/cloud platforms\n\nDesirable\n\nOpen Banking, fintech/payments or React experience.",
		},
		"no clear boundary": {
			`<p><b>Requirements</b></p><ul><li>A degree in mechanical engineering</li><li>Experience of AutoCAD</li></ul>`,
			sections.Requirements, "Essential\n\n- A degree in mechanical engineering\n- Experience of AutoCAD",
		},
	} {
		var got string
		for _, ch := range Of(chunk.SectionsOf(ads.Ad{ID: "1", Title: "Project Engineer", HTML: intro + c.html}), "Project Engineer") {
			if ch.Kind == c.kind {
				got = ch.Text
			}
		}
		if got != c.want {
			t.Errorf("%s:\n got %q\nwant %q", name, got, c.want)
		}
	}
}

// A warning of recruitment fraud is the recruiter's notice, boilerplate,
// whatever the heading over it; a fraud investigator's duties aren't.
func TestAFraudWarningIsANotice(t *testing.T) {
	h := `<p>We are looking for an investigator to join our counter-fraud team in the city.</p><p><b>Why Join Us?</b></p><ul><li>Company pension</li>` +
		`<li>If you receive suspicious outreach claiming to be from us, please contact us via our website.</li>` +
		`<li>Recruitment Fraud Warning: we never charge candidates any fees at any stage.</li></ul>` +
		`<p><b>Responsibilities</b></p><ul><li>Investigating fraudulent insurance claims</li></ul>`
	got := map[string]string{}
	for _, l := range Lines(chunk.SectionsOf(ads.Ad{ID: "1", Title: "Fraud Investigator", HTML: h}), "Fraud Investigator") {
		got[l.Text] = string(l.Kind)
	}
	for text, want := range map[string]string{
		"If you receive suspicious outreach claiming to be from us, please contact us via our website.": "boilerplate",
		"Recruitment Fraud Warning: we never charge candidates any fees at any stage.":                  "boilerplate",
		"Investigating fraudulent insurance claims":                                                     "role",
	} {
		if got[text] != want {
			t.Errorf("%q: %s, want %s", text, got[text], want)
		}
	}
}

// A bold line of three or more terms between bars is no heading but a
// strapline, split (roadmap 2026-0042, D1); a bold job-board code is no
// heading but the recruiter's, boilerplate (D2), and the lines after it
// keep their section.
func TestBoldStraplinesAndCodesArentHeadings(t *testing.T) {
	h := `<p>We are looking for a support analyst to join a growing team at our offices in the city.</p>` +
		`<p><b>Requirements</b></p><ul><li>Experience of SQL</li></ul>` +
		`<p><b>Permanent | Full-time | 37.5 hours per week</b></p>` +
		`<p><b>INDPSAL</b></p><ul><li>A full driving licence</li></ul><p><b>#LI-KC1</b></p>`
	got := map[string]string{}
	for _, l := range Lines(chunk.SectionsOf(ads.Ad{ID: "1", Title: "Support Analyst", HTML: h}), "Support Analyst") {
		got[l.Text] = string(l.Kind)
	}
	for text, want := range map[string]string{
		"Permanent": "details", "Full-time": "details", "37.5 hours per week": "details",
		"INDPSAL": "boilerplate", "#LI-KC1": "boilerplate", "A full driving licence": "requirements",
	} {
		if got[text] != want {
			t.Errorf("%q: %q, want %s (all %q)", text, got[text], want, got)
		}
	}
}

// "UK work authorisation required", in bold, is the right to work, a
// requirement, not a heading.
func TestWorkAuthorisationIsTheRightToWork(t *testing.T) {
	h := `<p>We are looking for a software engineer to join a small product team working remotely.</p>` +
		`<p><b>Requirements</b></p><ul><li>Strong commercial C++ experience</li></ul>` +
		`<p><strong>UK work authorisation required</strong></p>`
	for _, c := range Of(chunk.SectionsOf(ads.Ad{ID: "1", Title: "Software Engineer", HTML: h}), "Software Engineer") {
		if c.Kind == sections.Requirements && c.Text != "Essential\n\n- Strong commercial C++ experience\nUK work authorisation required" {
			t.Errorf("requirements %q, want the right to work last", c.Text)
		}
		if c.Kind != sections.Requirements && strings.Contains(c.Text, "authorisation") {
			t.Errorf("%s: %q", c.Kind, c.Text)
		}
	}
}

// A strapline's first piece made only of the title's words is the title
// in short, left out: "Administrator" of "Administrator (Legal)".
func TestAStraplinesTitleInShort(t *testing.T) {
	chunk.UsePlaces([]string{"Crawley"})
	defer chunk.UsePlaces(nil)
	h := `<p><b>Administrator | Crawley | £30,000 - £32,000</b></p><p>We are looking for an administrator to join a busy legal team in the town centre.</p>`
	found := false
	for _, l := range Lines(chunk.SectionsOf(ads.Ad{ID: "1", Title: "Administrator (Legal)", HTML: h}), "Administrator (Legal)") {
		if l.Text == "Administrator" {
			found = true
			if l.Kind != TitleAgain {
				t.Errorf("%q: %s, want the title again", l.Text, l.Kind)
			}
		}
	}
	if !found {
		t.Error("no line \"Administrator\": the strapline wasn't split")
	}
}

// A strapline's first piece that is a place, or a term, is that, though
// its words are the title's too (the wash-up of 2026-12-10): "Leeds" of
// "Warehouse Operative Leeds" is the job's place, not the title in short.
func TestAStraplinesPlaceIsntTheTitle(t *testing.T) {
	chunk.UsePlaces([]string{"Leeds"})
	defer chunk.UsePlaces(nil)
	title := "Warehouse Operative Leeds"
	h := `<p>📍 Leeds | 💰 £25,000 per annum | 🕐 Monday - Friday</p><p>We are looking for a warehouse operative to join our busy team on site.</p>`
	found := false
	for _, l := range Lines(chunk.SectionsOf(ads.Ad{ID: "1", Title: title, HTML: h}), title) {
		if l.Text == "Leeds" {
			found = true
			if l.Kind != sections.Details {
				t.Errorf("%q: %s by %q, want details", l.Text, l.Kind, l.By)
			}
		}
	}
	if !found {
		t.Error("no line \"Leeds\": the strapline wasn't split")
	}
}

// A line is the desirable when it says so of itself, "an asset", "a plus"
// or "an advantage" as a verdict on what it names, not where the words
// only come up (the wash-up of 2026-12-10).
func TestDesirableIsAVerdict(t *testing.T) {
	for line, want := range map[string]bool{
		"Forklift licence would be an asset":                                       true,
		"Experience of Sage is a plus.":                                            true,
		"Knowledge of Xero (an advantage)":                                         true,
		"CSCS card an advantage":                                                   true,
		"Driving licence desirable":                                                true,
		"Able to maintain an asset register":                                       false,
		"Experience working in an asset-intensive environment.":                    false,
		"Keep a plus attitude":                                                     false,
		"AAT qualified":                                                            false,
		"7 years' experience required (Inventor an advantage)":                     false,
		"Retail experience is a plus but not essential":                            true,
		"A relevant degree would be an advantage, but none is essential.":          true,
		"CRM experience would be an advantage, but isn't essential.":               true,
		"Scanners and Computers experience an advantage but training can be given": true,
		"MOT Licence is also an advantage but not necessary.":                      true,
		"Forklift licence would be an advantage, but is not essential":             true,
	} {
		if got := desirable(line); got != want {
			t.Errorf("desirable(%q) = %v, want %v", line, got, want)
		}
	}
}

// What the maintainer's reading of the 2026-12-01 sample's run found in the wash-up of
// 2026-12-10: under the benefits, an employer's closing pitch, a code of
// figures alone, a bank role's clause of cover and "Terms & Conditions
// Apply" are boilerplate; a perk with its terms, a value under a field's
// label, and a perk are not.
func TestMarksRunReadingRound(t *testing.T) {
	h := `<p>We are looking for a care assistant to join our friendly team at the home in Leeds.</p>` +
		`<p><b>REWARDS PACKAGE</b></p><ul><li>Free training and development for all roles</li><li>80% Childcare Discount - T&amp;Cs apply</li></ul>` +
		`<p>As this is a Bank position to provide cover as and when we need it, such as for annual leave or sick leave, the hours and days you work will vary.</p>` +
		`<p>If you'd like to use your people skills in an organisation that provides the quality care you'd expect for your loved ones, this is a rewarding place to be.</p>` +
		`<p>Terms &amp; Conditions Apply</p>` +
		`<p>0854</p>`
	got := map[string]sections.Kind{}
	for _, l := range Lines(chunk.SectionsOf(ads.Ad{ID: "1", Title: "Care Assistant", HTML: h}), "Care Assistant") {
		got[l.Text] = l.Kind
	}
	for text, want := range map[string]sections.Kind{
		"Free training and development for all roles": sections.Benefits,
		"80% Childcare Discount - T&Cs apply":         sections.Benefits,
		"As this is a Bank position to provide cover as and when we need it, such as for annual leave or sick leave, the hours and days you work will vary.":           chunk.Boilerplate,
		"If you'd like to use your people skills in an organisation that provides the quality care you'd expect for your loved ones, this is a rewarding place to be.": chunk.Boilerplate,
		"Terms & Conditions Apply": chunk.Boilerplate,
		"0854":                     chunk.Boilerplate,
	} {
		k, ok := got[text]
		if !ok {
			t.Errorf("no line %q; lines: %v", text, got)
			continue
		}
		if k != want {
			t.Errorf("%q: %s, want %s", text, k, want)
		}
	}
}

// The details list a fact once, however often the ad says it (the
// maintainer, reading the 2026-12-01 sample's run in the wash-up of 2026-12-10).
func TestAFactIsListedOnce(t *testing.T) {
	h := `<p>We are looking for a warehouse operative to join our busy team in Leeds.</p>` +
		`<p>Monday to Friday</p><p><b>Requirements</b></p><ul><li>Forklift licence</li></ul>` +
		`<p><b>Hours</b></p><p>Monday to Friday</p>`
	for _, c := range Of(chunk.SectionsOf(ads.Ad{ID: "1", Title: "Warehouse Operative", HTML: h}), "Warehouse Operative") {
		if c.Kind != sections.Details {
			continue
		}
		seen := map[string]int{}
		for _, f := range c.Facts {
			seen[string(f.Kind)+"\t"+f.Text]++
		}
		if seen["schedule\tMonday to Friday"] != 1 {
			t.Errorf("facts %v, want Monday to Friday once", seen)
		}
		return
	}
	t.Error("no details chunk")
}

// Figures alone in a list are an item of it, as a qualification's number
// ("2391", City & Guilds' inspection and testing), not a code, which
// stands as a paragraph (the wash-up of 2026-12-10).
func TestFiguresInAListArentACode(t *testing.T) {
	h := `<p>We are looking for an electrician to join our busy team in Leeds.</p>` +
		`<p><b>Qualifications Required:</b></p><ul><li>18th Edition</li><li>2391</li></ul>`
	for _, l := range Lines(chunk.SectionsOf(ads.Ad{ID: "1", Title: "Electrician", HTML: h}), "Electrician") {
		if l.Text == "2391" {
			if l.Kind != sections.Requirements {
				t.Errorf("%q: %s by %q, want requirements", l.Text, l.Kind, l.By)
			}
			return
		}
	}
	t.Error("no line \"2391\"")
}

// A role that is only a list is its responsibilities, under the standard
// subheading, as the role's list after its prose is (roadmap 2026-0080;
// the maintainer, 2026-12-10, on ad 225682393).
func TestARoleOnlyAListIsSubheaded(t *testing.T) {
	h := `<p>You'll be working for an innovative fintech start-up that's looking for a C++ software engineer to join their growing team.</p>` +
		`<p><b>What you'll be doing</b></p><ul><li>Develop and maintain C++ services</li><li>Build Python microservices and tooling</li></ul>` +
		`<p><b>Requirements</b></p><ul><li>Strong commercial C++ experience</li></ul>`
	for _, c := range Of(chunk.SectionsOf(ads.Ad{ID: "1", Title: "Software Engineer", HTML: h}), "Software Engineer") {
		if c.Kind == sections.Role {
			if want := "Responsibilities\n\n- Develop and maintain C++ services\n- Build Python microservices and tooling"; c.Text != want {
				t.Errorf("role %q, want %q", c.Text, want)
			}
			return
		}
	}
	t.Error("no role chunk")
}

// A sum that isn't the job's pay, a golden hello here, is no fact of the
// details; its line is still embedded in the benefits, and the job's
// salary is still a fact (roadmap 2026-0090, D1).
func TestASumIsntTheJobsPay(t *testing.T) {
	h := `<p>We are looking for a care assistant to join our home in Leeds.</p>` +
		`<p><b>Benefits</b></p><ul><li>£24,000 per annum</li><li>A £750 Golden Hello when you join</li></ul>`
	var pays []string
	embedded := false
	for _, c := range Of(chunk.SectionsOf(ads.Ad{ID: "1", Title: "Care Assistant", HTML: h}), "Care Assistant") {
		if c.Kind == sections.Benefits && strings.Contains(c.Text, "Golden Hello") {
			embedded = true
		}
		if c.Kind != sections.Details {
			continue
		}
		for _, f := range c.Facts {
			if f.Kind == "pay" {
				pays = append(pays, f.Text)
			}
		}
	}
	if !slices.Equal(pays, []string{"£24,000 per annum"}) {
		t.Errorf("pay facts %q, want only the salary", pays)
	}
	if !embedded {
		t.Error("the golden hello's line isn't in the benefits")
	}
}

// A heading that only names its chunk's kind is left out of the chunk's
// text, however it's worded, colon or not; one that says more stays; and
// no chunk says its kind, which the normalised view shows (roadmap
// 2026-0091, D1 to D3).
func TestAHeadingThatOnlyNamesItsKind(t *testing.T) {
	h := `<p>We are looking for a maintenance engineer to join our site team in Leeds.</p>` +
		`<p><b>Your responsibilities will include:</b></p><ul><li>Carry out planned servicing</li><li>Keep the records</li></ul>` +
		`<p><b>Skills &amp; Experience</b></p><ul><li>A forklift licence</li><li>Two years in a factory</li></ul>` +
		`<p><b>Safeguarding and DBS Compliance</b></p><p>All appointments are subject to an enhanced DBS check.</p>` +
		`<p><b>In return for the above you can expect to receive:</b></p><ul><li>25 days holiday</li><li>A company pension</li></ul>`
	got := map[sections.Kind]string{}
	for _, c := range Of(chunk.SectionsOf(ads.Ad{ID: "1", Title: "Maintenance Engineer", HTML: h}), "Maintenance Engineer") {
		got[c.Kind] = c.Text
	}
	for k, kind := range map[sections.Kind]string{
		sections.Summary:      "Summary\n",
		sections.Role:         "Role\n",
		sections.Requirements: "Requirements\n",
		sections.Benefits:     "Benefits\n",
	} {
		if strings.HasPrefix(got[k], kind) {
			t.Errorf("%s opens with its kind, which only the normalised view shows:\n%s", k, got[k])
		}
	}
	all := got[sections.Role] + got[sections.Requirements] + got[sections.Benefits]
	for _, gone := range []string{"Your responsibilities will include", "Skills & Experience", "In return for the above"} {
		if strings.Contains(all, gone) {
			t.Errorf("%q is still in the chunks:\n%s", gone, all)
		}
	}
	if !strings.Contains(all, "Safeguarding and DBS Compliance") {
		t.Errorf("a heading that says more than its kind went:\n%s", all)
	}
}

// Requirements that are a list alone, with no "Essential", are under
// "Essential", set apart by a blank line, with none before it; with a
// "Desirable" part after, too (the maintainer, 2026-12-10).
func TestANakedListOfRequirementsIsEssential(t *testing.T) {
	for name, tc := range map[string]struct{ h, want string }{
		"a list alone": {
			`<p><b>Requirements</b></p><ul><li>A forklift licence</li><li>Two years in a warehouse</li></ul>`,
			"Essential\n\n- A forklift licence\n- Two years in a warehouse",
		},
		"a list, then the desirable": {
			`<p><b>Requirements</b></p><ul><li>A forklift licence</li></ul><p><b>Desirable</b></p><ul><li>A first aid certificate</li></ul>`,
			"Essential\n\n- A forklift licence\n\nDesirable\n\n- A first aid certificate",
		},
		"prose first": {
			`<p><b>Requirements</b></p><p>You'll have worked in a busy warehouse.</p><ul><li>A forklift licence</li></ul>`,
			"You'll have worked in a busy warehouse.\n- A forklift licence",
		},
	} {
		h := `<p>We are looking for a forklift driver to join our team in Leeds.</p>` + tc.h
		for _, c := range Of(chunk.SectionsOf(ads.Ad{ID: "1", Title: "Forklift Driver", HTML: h}), "Forklift Driver") {
			if c.Kind == sections.Requirements && c.Text != tc.want {
				t.Errorf("%s:\n got %q\nwant %q", name, c.Text, tc.want)
			}
		}
	}
}

// The role's prose found in the summary (roadmap 2026-0098): where the
// role is a list alone, the summary's last paragraphs about the task,
// not the client, go to the head of the role, before "Responsibilities";
// the summary's first, and one about the client, stay.
func TestTheRolesProseFoundInTheSummary(t *testing.T) {
	h := `<p>We are recruiting a Maintenance Manager for a food manufacturer in Leeds.</p>` +
		`<p>You'll be working for an innovative family business with a strong local name.</p>` +
		`<p>You will supervise a multi-skilled maintenance team and service partners across the site.</p>` +
		`<p><b>Key Responsibilities</b></p><ul><li>Plan the maintenance schedule</li><li>Manage the spares budget</li></ul>`
	got := map[sections.Kind]string{}
	for _, c := range Of(chunk.SectionsOf(ads.Ad{ID: "1", Title: "Maintenance Manager", HTML: h}), "Maintenance Manager") {
		got[c.Kind] = c.Text
	}
	if want := "We are recruiting a Maintenance Manager for a food manufacturer in Leeds.\nYou'll be working for an innovative family business with a strong local name."; got[sections.Summary] != want {
		t.Errorf("summary:\n got %q\nwant %q", got[sections.Summary], want)
	}
	if want := "You will supervise a multi-skilled maintenance team and service partners across the site.\n\nResponsibilities\n\n- Plan the maintenance schedule\n- Manage the spares budget"; got[sections.Role] != want {
		t.Errorf("role:\n got %q\nwant %q", got[sections.Role], want)
	}
}

// The summary found in the role (roadmap 2026-0100): where an ad has no
// summary and its role has plenty of prose, the role's opening lines
// that frame the job, at most two, are its summary; a role with too
// little prose keeps them.
func TestTheSummaryFoundInTheRole(t *testing.T) {
	role := `<p><b>About the Role</b></p><p>This is a casual, part-time role offering flexible working.</p>` +
		`<p>As a Bank Care Assistant at our care home, you'll help residents enjoy each day.</p>` +
		`<p>You'll assist with daily living, providing support and companionship.</p>` +
		`<p>Every day will be different, so you can expect varied work.</p>`
	got := map[sections.Kind]string{}
	for _, c := range Of(chunk.SectionsOf(ads.Ad{ID: "1", Title: "Care Assistant", HTML: role}), "Care Assistant") {
		got[c.Kind] = c.Text
	}
	if want := "This is a casual, part-time role offering flexible working.\nAs a Bank Care Assistant at our care home, you'll help residents enjoy each day."; got[sections.Summary] != want {
		t.Errorf("summary:\n got %q\nwant %q", got[sections.Summary], want)
	}
	if want := "You'll assist with daily living, providing support and companionship.\nEvery day will be different, so you can expect varied work."; got[sections.Role] != want {
		t.Errorf("role:\n got %q\nwant %q", got[sections.Role], want)
	}
	short := `<p><b>About the Role</b></p><p>This is a casual, part-time role offering flexible working.</p>` +
		`<p>You'll assist with daily living, providing support and companionship.</p>`
	got = map[sections.Kind]string{}
	for _, c := range Of(chunk.SectionsOf(ads.Ad{ID: "1", Title: "Care Assistant", HTML: short}), "Care Assistant") {
		got[c.Kind] = c.Text
	}
	if got[sections.Summary] != "" {
		t.Errorf("a role of two prose lines gave a summary: %q", got[sections.Summary])
	}
}

// A role whose opening went to make the summary, leaving only its
// responsibilities' part, is under "Responsibilities" still (roadmap
// 2026-0100).
func TestARoleLeftItsResponsibilitiesIsSubheaded(t *testing.T) {
	h := `<p><b>About the Role</b></p><p>We're seeking an organised Bookkeeper to join a growing practice in York.</p>` +
		`<p><b>Key Responsibilities</b></p><p>Managing invoices and payments using Xero.</p>` +
		`<p>Tracking project costs and keeping accurate records.</p><p>Supporting credit control each month.</p>`
	got := map[sections.Kind]string{}
	for _, c := range Of(chunk.SectionsOf(ads.Ad{ID: "1", Title: "Bookkeeper", HTML: h}), "Bookkeeper") {
		got[c.Kind] = c.Text
	}
	if want := "We're seeking an organised Bookkeeper to join a growing practice in York."; got[sections.Summary] != want {
		t.Errorf("summary:\n got %q\nwant %q", got[sections.Summary], want)
	}
	if !strings.HasPrefix(got[sections.Role], "Responsibilities\n\n") {
		t.Errorf("role doesn't open with Responsibilities:\n%q", got[sections.Role])
	}
}

// A summary paragraph of the job's terms, or of who'd suit it, stays in
// the summary, though it opens as a task's would (roadmap 2026-0098, the
// judged sample of 2026-12-10).
func TestTermsAndWhoWouldSuitStayInTheSummary(t *testing.T) {
	for _, p := range []string{
		"The role will initially be approximately 21 hours per week, with the opportunity to increase.",
		"The role will suit an engineer with a strong electrical bias.",
		"The role will be based from their Leeds office with some travel needed.",
	} {
		h := `<p>We are recruiting an Engineer for a manufacturer in Leeds.</p><p>` + p + `</p>` +
			`<p><b>Key Responsibilities</b></p><ul><li>Fault-find on the line</li><li>Keep the records</li></ul>`
		for _, c := range Of(chunk.SectionsOf(ads.Ad{ID: "1", Title: "Engineer", HTML: h}), "Engineer") {
			if c.Kind == sections.Role && strings.Contains(c.Text, p) {
				t.Errorf("%q moved to the role", p)
			}
		}
	}
}

// The maintainer's before and afters of 2026-12-10: a summary line
// that's the benefits by its label goes to the benefits; a line of the
// role's prose ending in a colon heads its list in place of
// "Responsibilities"; and a line about the business frames the job.
func TestTheBeforeAndAftersOf20261210(t *testing.T) {
	h := `<p>We are recruiting a Project Manager for a fit-out contractor in Leeds.</p>` +
		`<p>Benefits: Car allowance &amp; Comprehensive benefits package</p>` +
		`<p>The role of the Project Manager will involve:</p>` +
		`<p><b>Key Responsibilities</b></p><ul><li>Manage the project from tender to completion</li><li>Report to clients</li></ul>`
	got := map[sections.Kind]string{}
	for _, c := range Of(chunk.SectionsOf(ads.Ad{ID: "1", Title: "Project Manager", HTML: h}), "Project Manager") {
		got[c.Kind] = c.Text
	}
	if !strings.HasPrefix(got[sections.Benefits], "Benefits: Car allowance") {
		t.Errorf("benefits: %q", got[sections.Benefits])
	}
	es := []entry{
		{text: "The role of the Project Manager will involve:"},
		{text: "- Manage the project from tender to completion", item: true},
		{text: "- Report to clients", item: true},
	}
	if got, want := strings.Join(subheaded(es, "Responsibilities", false), "\n"), "The role of the Project Manager will involve:\n- Manage the project from tender to completion\n- Report to clients"; got != want {
		t.Errorf("role:\n got %q\nwant %q", got, want)
	}
	h = `<p><b>About the Role</b></p><p>An exciting opportunity has arisen for an Associate Director to join a cost consultancy.</p>` +
		`<p>The business delivers cost management services across commercial and residential schemes.</p>` +
		`<p>This role offers the chance to lead the commercial delivery of flagship projects.</p>` +
		`<p>This position offers a clear pathway towards Director.</p><p>You will mentor junior surveyors.</p>`
	got = map[sections.Kind]string{}
	for _, c := range Of(chunk.SectionsOf(ads.Ad{ID: "1", Title: "Associate Director", HTML: h}), "Associate Director") {
		got[c.Kind] = c.Text
	}
	if !strings.Contains(got[sections.Summary], "The business delivers") {
		t.Errorf("summary: %q", got[sections.Summary])
	}
}

// The walk back from the summary's end steps past the paragraphs that
// close it, the job's terms or who'd suit, which stay (roadmap 2026-0098,
// D2 as revised).
func TestTheWalkStepsPastAClosingParagraph(t *testing.T) {
	h := `<p>We are recruiting a Stores Coordinator for a specialist manufacturer in Leeds.</p>` +
		`<p>In this role you will receipt incoming deliveries into the ERP system.</p>` +
		`<p>This role would suit someone with stores experience.</p>` +
		`<p><b>Key Responsibilities</b></p><ul><li>Goods-in receiving</li><li>Stock control</li></ul>`
	got := map[sections.Kind]string{}
	for _, c := range Of(chunk.SectionsOf(ads.Ad{ID: "1", Title: "Stores Coordinator", HTML: h}), "Stores Coordinator") {
		got[c.Kind] = c.Text
	}
	if want := "We are recruiting a Stores Coordinator for a specialist manufacturer in Leeds.\nThis role would suit someone with stores experience."; got[sections.Summary] != want {
		t.Errorf("summary:\n got %q\nwant %q", got[sections.Summary], want)
	}
	if want := "In this role you will receipt incoming deliveries into the ERP system.\n\nResponsibilities\n\n- Goods-in receiving\n- Stock control"; got[sections.Role] != want {
		t.Errorf("role:\n got %q\nwant %q", got[sections.Role], want)
	}
}

// A line whose only sum is a one-off, a golden hello, is the benefits,
// though it's under a role heading (the maintainer, 2026-12-10); and so
// the role's framing line after it makes the summary of an ad with none
// (roadmap 2026-0100).
func TestAGoldenHelloUnderTheRoleIsABenefit(t *testing.T) {
	h := `<p><b>ABOUT THE ROLE</b></p><p>A £500 Golden Hello is just one of the ways we'll reward you when you join us in this role.</p>` +
		`<p>As a Care Assistant at our care home, you'll help residents enjoy each day.</p>` +
		`<p>You'll assist with daily living, providing support and companionship.</p>` +
		`<p>Every day will be different, so you can expect varied work.</p>` +
		`<p>It's an opportunity to put your skills to meaningful use.</p>`
	got := map[sections.Kind]string{}
	for _, c := range Of(chunk.SectionsOf(ads.Ad{ID: "1", Title: "Care Assistant", HTML: h}), "Care Assistant") {
		got[c.Kind] = c.Text
	}
	if !strings.Contains(got[sections.Benefits], "Golden Hello") {
		t.Errorf("benefits: %q", got[sections.Benefits])
	}
	if want := "As a Care Assistant at our care home, you'll help residents enjoy each day."; got[sections.Summary] != want {
		t.Errorf("summary:\n got %q\nwant %q", got[sections.Summary], want)
	}
}

// An employer's inclusion statement in prose is boilerplate, and a
// welcome naming groups too; a welcome naming experience is desirable;
// who's sought, a setting's inclusiveness and list items stay (roadmap
// 2026-0085, D1, D2).
func TestAnInclusionStatement(t *testing.T) {
	for line, want := range map[string]sections.Kind{
		"We are committed to providing equality of opportunity for all employees and applicants.":                                                  chunk.Boilerplate,
		"It is important to us that we run an inclusive and accessible recruitment process to support candidates of all backgrounds to apply.":     chunk.Boilerplate,
		"We want everyone to feel welcome, valued, and supported, and by embracing different backgrounds we grow together.":                        chunk.Boilerplate,
		"We particularly welcome applications from Black, Asian and Minority Ethnic candidates, who are under-represented in our workforce.":       chunk.Boilerplate,
		"We welcome applications from candidates with experience in reception, administration or customer service roles.":                          sections.Requirements,
		"We would particularly welcome applications from recent graduates with an engineering degree.":                                             sections.Requirements,
		"Commitment to and knowledge of advancing equality, diversity and inclusion is expected of every manager here.":                            sections.Summary,
		"Previous warehouse experience is beneficial but not essential. We welcome applicants from all backgrounds, as full training is provided.": sections.Summary,
		"At this school, we are committed to fostering an inclusive and supportive learning environment where students thrive.":                    sections.Summary,
		"We are looking for people of all backgrounds to join our food production team in Glasgow.":                                                sections.Summary,
		"The school is deeply committed to inclusive education, ensuring that every child is fully integrated into the school community.":          sections.Summary,
	} {
		h := `<p>We are recruiting a Receptionist for a busy office in Leeds.</p><p>` + line + `</p>` +
			`<p><b>Requirements</b></p><ul><li>Commitment to equality, diversity and inclusion.</li></ul>` +
			`<p><b>Benefits</b></p><ul><li>An inclusive culture where you can be yourself</li></ul>`
		ls := Lines(chunk.SectionsOf(ads.Ad{ID: "1", Title: "Receptionist", HTML: h}), "Receptionist")
		for _, l := range ls {
			switch l.Text {
			case line:
				if l.Kind != want {
					t.Errorf("%q: %s by %q, want %s", line, l.Kind, l.By, want)
				}
			case "Commitment to equality, diversity and inclusion.":
				if l.Kind != sections.Requirements {
					t.Errorf("%q: %s, want requirements", l.Text, l.Kind)
				}
			case "An inclusive culture where you can be yourself":
				if l.Kind != sections.Benefits {
					t.Errorf("%q: %s, want benefits", l.Text, l.Kind)
				}
			}
		}
	}
}

// A welcome naming experience, among the requirements, is under
// "Desirable" (roadmap 2026-0085, D2).
func TestAWelcomeOfExperienceIsDesirable(t *testing.T) {
	es := []entry{
		{text: "- A forklift licence", line: "A forklift licence", item: true},
		{text: "We welcome applications from candidates with experience in warehousing or logistics.", line: "We welcome applications from candidates with experience in warehousing or logistics."},
	}
	got := strings.Join(subheaded(essential(es), "Desirable", true), "\n")
	if !strings.Contains(got, "Desirable\nWe welcome") && !strings.Contains(got, "Desirable\n\nWe welcome") {
		t.Errorf("got %q", got)
	}
}

// A welcome of experience ending in a colon introduces its list, so it
// stays with it rather than moving alone to the requirements (roadmap
// 2026-0085, from the maintainer's before and afters).
func TestAWelcomeIntroducingItsListStays(t *testing.T) {
	if welcomesExperience("We welcome applications from candidates with experience in roles such as:") {
		t.Error("a welcome ending in a colon was taken as desirable on its own")
	}
	ls := Lines(chunk.SectionsOf(ads.Ad{ID: "1", Title: "Teaching Assistant", HTML: `<p><strong>Ideal Backgrounds</strong></p><p>We welcome applications from candidates with experience in roles such as:</p><ul><li>Sports Coaches</li><li>Youth Workers</li></ul>`}), "Teaching Assistant")
	for _, l := range ls {
		if strings.HasSuffix(l.Text, "such as:") && l.Kind == sections.Requirements {
			t.Errorf("the welcome left its list: %+v", l)
		}
	}
	if !welcomesExperience("We welcome applications from candidates with experience such as Recruiter or Job Coach. Perks and benefits:") {
		t.Error("a welcome followed by another sentence's colon wasn't taken as desirable")
	}
	if !welcomesExperience("We welcome applications from candidates with experience in reception or administration.") {
		t.Error("a welcome naming its experience wasn't taken as desirable")
	}
}

// An agency's range naming supply or a term beside permanent work keeps
// its "permanent" out of the job's facts, and a line naming references
// keeps its pay (roadmap 2026-0101).
func TestAnAgencysRangeOfSupplyAndPermanentWork(t *testing.T) {
	l := Line{Text: "Our client base provides us with an abundance of available daily supply, long term and permanent opportunities across all age groups."}
	placeByFacts(&l, false)
	for _, f := range l.Facts {
		if f.Kind == "pattern" {
			t.Errorf("the range's pattern read as the job's: %+v", f)
		}
	}
	l = Line{Text: "This is a permanent role, subject to satisfactory references."}
	placeByFacts(&l, false)
	if len(l.Facts) == 0 {
		t.Error("one job's permanent pattern was taken for a range")
	}
	l = Line{Text: "The rate is £25 per hour, with references required."}
	placeByFacts(&l, false)
	if len(l.Facts) == 0 {
		t.Error("a line naming references lost its pay")
	}
}

// A role that opens with a list gets "Responsibilities" over it, its
// prose after the list going first; requirements that open with a list
// get "Essential" over it, whatever follows (the maintainer, 2026-12-10).
func TestAListFirstRoleAndRequirements(t *testing.T) {
	role := chunkTextAsRole(t, `<p><strong>The Role</strong></p><ul><li>Lead the kitchen team</li><li>Cook fresh food daily</li><li>Plan the weekly menus</li></ul><p>As the Head Chef you'll deliver hotel standards without split shifts.</p>`, "Head Chef", "role")
	if want := "Responsibilities\n\n- Lead the kitchen team\n- Cook fresh food daily\n- Plan the weekly menus\nAs the Head Chef you'll deliver hotel standards without split shifts."; role != want {
		t.Errorf("role:\n got %q\nwant %q", role, want)
	}
	got := nakedEssential([]string{"- A Level 3 qualification", "If you're ready, we'd love to hear from you."})
	if got[0] != "Essential" {
		t.Errorf("requirements: %q", got)
	}
}

// chunkTextAsRole is chunkText with the lines the rules leave placed in
// the role, as the classifier places a role's prose after its list.
func chunkTextAsRole(t *testing.T, html, title string, kind sections.Kind) string {
	t.Helper()
	ss := chunk.SectionsOf(ads.Ad{ID: "1", Title: title, HTML: html})
	ls := Lines(ss, title)
	for i := range ls {
		if ls[i].Kind == Uncategorised && ls[i].By == "" {
			ls[i].Kind = sections.Role
		}
	}
	for _, c := range chunksOf(ss, ls, nil) {
		if c.Kind == kind {
			return c.Text
		}
	}
	return ""
}

// chunkText returns the text of an ad's chunk of kind, the sieve without
// the classifier placing its lines.
func chunkText(t *testing.T, html, title string, kind sections.Kind) string {
	t.Helper()
	for _, c := range Of(chunk.SectionsOf(ads.Ad{ID: "1", Title: title, HTML: html}), title) {
		if c.Kind == kind {
			return c.Text
		}
	}
	return ""
}

// A heading that names only the advertiser is left unsaid (roadmap
// 2026-0103), and the role's prose offering the employer's training
// goes to the benefits (roadmap 2026-0104).
func TestAdvertiserHeadingsAndTrainingOffers(t *testing.T) {
	for h, want := range map[string]bool{
		"About Example Staffing": true, "Who are Example People?": true, "Why work with us?": true,
		"Example Recruitment": true, "Safeguarding Statement": true,
		"About the role": false, "About You": false, "About YouTo be successful in this role, you will have:": false, "About You, as a Quality Engineer": false, "Who Are They Looking For?": false, "Why This Role?": false, "Why Join This School?": false, "Who are we looking for?": false, "Why Example?": true, "About The Candidate:": false, "Key Skills": false,
	} {
		if got := aboutAdvertiser(h); got != want {
			t.Errorf("aboutAdvertiser(%q) = %v, want %v", h, got, want)
		}
	}
	byKind := map[sections.Kind][]entry{sections.Role: {
		{text: "- Lead the kitchen team", item: true},
		{text: "Our internal Learning and Development team also offer industry recognised apprenticeships."},
		{text: "We'll support your development with:"},
		{text: "From handling calls, this is a varied role. We'll provide full training."},
		{text: "You will support our customers to live independently and offer training to new staff."},
	}}
	trainingFromRole(byKind)
	if len(byKind[sections.Benefits]) != 1 || !strings.Contains(byKind[sections.Benefits][0].text, "apprenticeships") {
		t.Errorf("benefits: %+v", byKind[sections.Benefits])
	}
	if len(byKind[sections.Role]) != 4 {
		t.Errorf("role: %+v", byKind[sections.Role])
	}
}

// A sentence the ad has already said in its embedded chunks goes to the
// boilerplate the second time, its first kept (roadmap 2026-0096).
func TestASentenceSaidTwiceIsEmbeddedOnce(t *testing.T) {
	texts := map[sections.Kind][]string{
		sections.Summary:      {"We are unable to offer visa sponsorship. Join a friendly team in Leeds."},
		sections.Role:         {"Responsibilities", "- Lead the team", "Key duties:", "- Lead the team"},
		sections.Requirements: {"Essential", "- Join a friendly team in Leeds", "Desirable", "- A full UK driving licence"},
		sections.Benefits:     {"- 30 days holiday (pro rata)", "- 30 days holiday (pro rata)", "We are unable to offer visa sponsorship."},
	}
	saidOnce(texts)
	if got := texts[sections.Benefits]; !slices.Equal(got, []string{"- 30 days holiday (pro rata)"}) {
		t.Errorf("benefits: %q", got)
	}
	if got := texts[sections.Role]; !slices.Equal(got, []string{"Responsibilities", "- Lead the team", "Key duties:", "- Lead the team"}) {
		t.Errorf("role (short items kept): %q", got)
	}
	if got := texts[sections.Requirements]; !slices.Equal(got, []string{"Desirable", "- A full UK driving licence"}) {
		t.Errorf("requirements (an emptied subheading gone): %q", got)
	}
	if got := texts[chunk.Boilerplate]; !slices.Equal(got, []string{"Join a friendly team in Leeds", "30 days holiday (pro rata)", "We are unable to offer visa sponsorship."}) {
		t.Errorf("boilerplate: %q", got)
	}
}

// From the maintainer's before and afters of 2026-12-10: what's required
// and a benefits list left in the role leave it; "Why [Agency]?" and a
// motto are boilerplate; a list item is kept over a lone line it repeats.
func TestTheMaintainersBeforeAndAfters(t *testing.T) {
	byKind := map[sections.Kind][]entry{sections.Role: {
		{text: "- Order picking", item: true},
		{text: "We require a highly organised individual with customer service experience."},
		{text: "In return for your hard work, you'll get:"},
		{text: "- 25 days holiday", item: true},
		{text: "- Company pension", item: true},
		{text: "Why Example Recruitment?"},
		{text: "Hiring Made Simple."},
	}}
	othersFromRoleAndSummary(byKind)
	advertisersOwnLines(byKind)
	if got := plain(byKind[sections.Role]); !slices.Equal(got, []string{"- Order picking"}) {
		t.Errorf("role: %q", got)
	}
	if got := plain(byKind[sections.Requirements]); len(got) != 1 {
		t.Errorf("requirements: %q", got)
	}
	if got := plain(byKind[sections.Benefits]); len(got) != 3 {
		t.Errorf("benefits: %q", got)
	}
	if got := plain(byKind[chunk.Boilerplate]); len(got) != 2 {
		t.Errorf("boilerplate: %q", got)
	}
	byKind = map[sections.Kind][]entry{sections.Summary: {
		{text: "Our Vision & Purpose"},
		{text: "\"At Example, we deliver world-class solutions with people at our core.\""},
		{text: "Example is looking for a Graduate Chemist to join our team."},
		{text: "Example have proudly been awarded a three-star rating by an employer survey, ranked 9th in the top 20 Best Big Companies to work for."},
		{text: "You would be joining a fantastic school ranked OFSTED outstanding, named among the top 20 in the region."},
	}}
	advertisersOwnLines(byKind)
	if got := plain(byKind[sections.Summary]); !slices.Equal(got, []string{"Example is looking for a Graduate Chemist to join our team.", "You would be joining a fantastic school ranked OFSTED outstanding, named among the top 20 in the region."}) {
		t.Errorf("summary: %q", got)
	}
	texts := map[sections.Kind][]string{sections.Benefits: {"Salary: Up to £40,660 (depending on experience)", "- Salary up to £40,660 depending on experience.", "- Company van and fuel card."}}
	saidOnce(texts)
	if got := texts[sections.Benefits]; !slices.Equal(got, []string{"- Salary up to £40,660 depending on experience.", "- Company van and fuel card."}) {
		t.Errorf("benefits kept: %q", got)
	}
}

// The requirements' cue takes what's required, not a duty or an offer,
// and what it moves goes before the list (the maintainer's before and
// afters, 2026-12-10).
func TestWhatIsRequiredNotADuty(t *testing.T) {
	for line, want := range map[string]bool{
		"The successful Site Engineer will be responsible for supporting the delivery of works.": false,
		"You will have genuine influence over how technology supports the division.":             false,
		"The successful Bodyshop Manager will have a proven track record.":                       true,
		"You will have proven experience of HGV driving.":                                        true,
		"You should hold a valid HGV 1/C+E Licence.":                                             true,
	} {
		if got := requiresCue.MatchString(line); got != want {
			t.Errorf("requiresCue(%q) = %v, want %v", line, got, want)
		}
	}
	byKind := map[sections.Kind][]entry{
		sections.Role:         {{text: "- Lead the team", item: true}, {text: "You should hold a valid HGV licence."}},
		sections.Requirements: {{text: "- Five years' experience", item: true}},
	}
	othersFromRoleAndSummary(byKind)
	if got := plain(byKind[sections.Requirements]); !slices.Equal(got, []string{"You should hold a valid HGV licence.", "Essential", "- Five years' experience"}) {
		t.Errorf("requirements: %q", got)
	}
}

// An employer's closing invitation is boilerplate though it opens as who'd
// suit (the maintainer, 2026-12-10).
func TestARewardingPlaceToBeIsBoilerplate(t *testing.T) {
	h := `<p><strong>Requirements</strong></p><ul><li>A passion for person centred care</li></ul><p>If you are looking to work with an organisation that provides the quality of care you would expect for your loved ones, Example is a rewarding and empowering place to be.</p>`
	for _, l := range Lines(chunk.SectionsOf(ads.Ad{ID: "1", Title: "Home Manager", HTML: h}), "Home Manager") {
		if strings.Contains(l.Text, "rewarding and empowering") && l.Kind != chunk.Boilerplate {
			t.Errorf("the closer is %s, by %s", l.Kind, l.By)
		}
	}
}

// A line framing the job isn't a recruiter's notice for the recruiting it
// names in passing (2026-12-10).
func TestAFramingLineIsNoRecruitersNotice(t *testing.T) {
	l := Line{Text: "We're looking for an ambitious Recruitment Consultant to join our growing Temporary Staffing Division."}
	placeByFacts(&l, false)
	if l.Kind == chunk.Boilerplate {
		t.Errorf("framing filed as %s, by %s", l.Kind, l.By)
	}
}

// A line introducing a list in the summary takes it to the chunk it
// names, and one that names none leaves it (roadmap 2026-0099).
func TestAnIntroducedListLeavesTheSummary(t *testing.T) {
	for line, want := range map[string]sections.Kind{
		"To be considered for the role of Graduate Customer Service you must have:":                                                                          sections.Requirements,
		"What You'll Need to Succeed, to be considered for this role, you will have:":                                                                        sections.Requirements,
		"Join Example and Feel Valued, we reward your dedication with:":                                                                                      sections.Benefits,
		"Key responsibilities of the Production Manager job in Bedford:":                                                                                     sections.Role,
		"The Post 16 SEN TA will support students with activities such as:":                                                                                  sections.Role,
		"The school places a strong emphasis on:":                                                                                                            "",
		"As a Mental Health Assistant, you'll support pupils who may experience:":                                                                            "",
		"In return for your dedication, knowledge, and commitment, we're offering a competitive salary (dependent on experience) with these great benefits:": sections.Benefits,
		"Experience required for the Production Manager job in Bedford:":                                                                                     sections.Requirements,
	} {
		if got := introKind(line, sections.Summary); got != want {
			t.Errorf("introKind(%q) = %q, want %q", line, got, want)
		}
	}
	byKind := map[sections.Kind][]entry{sections.Summary: {
		{text: "We are hiring a Production Manager in Bedford."},
		{text: "Key responsibilities of the Production Manager:"},
		{text: "- Lead the shift", item: true},
		{text: "- Plan production", item: true},
		{text: "The school places a strong emphasis on:"},
		{text: "- Wellbeing", item: true},
	}}
	othersFromRoleAndSummary(byKind)
	if got := plain(byKind[sections.Role]); !slices.Equal(got, []string{"Key responsibilities of the Production Manager:", "- Lead the shift", "- Plan production"}) {
		t.Errorf("role: %q", got)
	}
	if got := plain(byKind[sections.Summary]); len(got) != 3 {
		t.Errorf("summary: %q", got)
	}
}

// The summary found in the role from a line framing the job in a later
// sentence, or "As a [title], you'll…" (the maintainer, 2026-12-10).
func TestFramingInALaterSentence(t *testing.T) {
	for line, want := range map[string]bool{
		"At Example, we pride ourselves on unforgettable experiences. To help us maintain the highest standards, we're looking for dedicated Venue Cleaners to join our team.": true,
		"As a Venue Cleaner, you'll play a vital role in ensuring our public areas are clean.":                                                                                 true,
		"- Cleaning main venues and toilets":               false,
		"You'll be part of a friendly, hard-working team.": false,
	} {
		if got := frames(line); got != want {
			t.Errorf("frames(%q) = %v, want %v", line, got, want)
		}
	}
}

// An empty summary takes the role's first line of prose by its place,
// when no line frames the job by its words (the maintainer, 2026-12-10).
func TestAnEmptySummaryTakesTheRolesFirstProse(t *testing.T) {
	byKind := map[sections.Kind][]entry{sections.Role: {
		{text: "Our busy depot in Leeds needs an extra pair of hands on the night shift."},
		{text: "- Loading vans", item: true},
		{text: "- Picking orders", item: true},
		{text: "- Checking stock", item: true},
	}}
	if !summaryFromRole(byKind) || len(byKind[sections.Summary]) != 1 {
		t.Errorf("summary: %+v", byKind[sections.Summary])
	}
	byKind = map[sections.Kind][]entry{sections.Role: {
		{text: "Key duties include:"},
		{text: "- Loading vans", item: true},
		{text: "- Picking orders", item: true},
		{text: "- Checking stock", item: true},
	}}
	if summaryFromRole(byKind) {
		t.Errorf("a line introducing a list made the summary: %+v", byKind[sections.Summary])
	}
}

// A short line of pay goes to the benefits whatever its heading, and a
// line only naming the role is left out (the maintainer, 2026-12-10).
func TestPayAndTheRolesNameInTheRole(t *testing.T) {
	h := `<p><strong>The Role</strong></p><p>Basic Salary = £48000 + Overtime = £50000 plus.</p><p>The HGV Technician Role</p><ul><li>Complete service and repair documentation</li><li>Overhaul hydraulic systems</li><li>Maintain a high standard of housekeeping</li></ul>`
	for _, l := range Lines(chunk.SectionsOf(ads.Ad{ID: "1", Title: "HGV Technician", HTML: h}), "HGV Technician") {
		if strings.HasPrefix(l.Text, "Basic Salary") && l.Kind != sections.Benefits {
			t.Errorf("pay is %s, by %s", l.Kind, l.By)
		}
	}
	for line, want := range map[string]bool{"The HGV Technician Role": true, "Your Role": true, "About the Position": true, "This role:": false, "The experience you'll need in this role:": false, "Supporting the role of the manager": false, "This is not a standard complaints role": true, "Lead the team in this role": false} {
		if got := kindLine.MatchString(line); got != want {
			t.Errorf("kindLine(%q) = %v, want %v", line, got, want)
		}
	}
}

// A lone pay line whose figures a list item of mostly-listed benefits
// gives too is left out, the item kept (the maintainer, 2026-12-10).
func TestPayOnceInAListOfBenefits(t *testing.T) {
	texts := map[sections.Kind][]string{sections.Benefits: {
		"Salary: £45,000-£50,000 per annum",
		"- £45,000-£50,000 per annum, depending on experience",
		"- 25 days' annual leave",
		"- Workplace pension",
	}}
	saidOnce(texts)
	if got := texts[sections.Benefits]; !slices.Equal(got, []string{"- £45,000-£50,000 per annum, depending on experience", "- 25 days' annual leave", "- Workplace pension"}) {
		t.Errorf("benefits: %q", got)
	}
}

// The maintainer's spot checks of 2026-12-10, written into the text.
func TestTidy(t *testing.T) {
	texts := map[sections.Kind][]string{
		sections.Requirements: {"What you'll need to succeed:", "To be successful, you will be qualified.", "- HGV Class 1 licence", "Personal Attributes", "- Safety focused"},
		sections.Role:         {"- Perform duties according to policy.", "- Undertake the job in line with the competencies as follows:", "a) Achieves business results.", "b) Focuses on customers.", "This job description shall not limit your role."},
	}
	tidy(texts)
	if got := texts[sections.Requirements]; !slices.Equal(got, []string{"Essential", "To be successful, you will be qualified.", "- HGV Class 1 licence", "- Safety focused"}) {
		t.Errorf("requirements: %q", got)
	}
	if got := texts[sections.Role]; !slices.Equal(got, []string{"- Perform duties according to policy.", "Undertake the job in line with the competencies as follows:", "- Achieves business results.", "- Focuses on customers.", "This job description shall not limit your role."}) {
		t.Errorf("role: %q", got)
	}
}

// A list, then text, then another list: one blank line where the first
// list ends (the maintainer, 2026-12-10).
func TestListsSetApart(t *testing.T) {
	got := spaced([]string{"Responsibilities", "- Stock", "- Picking", "Undertake the job as follows:", "- Achieves results", "This shall not limit your role.", "Key Performance Indicators:", "- Targets met", "Closing words."})
	want := []string{"Responsibilities", "", "- Stock", "- Picking", "", "Undertake the job as follows:", "- Achieves results", "", "This shall not limit your role.", "Key Performance Indicators:", "- Targets met", "Closing words."}
	if !slices.Equal(got, want) {
		t.Errorf("got  %q\nwant %q", got, want)
	}
}

// A sentence about the role isn't a line only naming it (2026-12-10).
func TestASentenceAboutTheRoleStays(t *testing.T) {
	byKind := map[sections.Kind][]entry{sections.Requirements: {{text: "This is not a standard complaints role"}, {text: "- A full licence", item: true}}}
	advertisersOwnLines(byKind)
	if len(byKind[sections.Requirements]) != 2 {
		t.Errorf("requirements: %+v", byKind[sections.Requirements])
	}
}

// The wash-up of 2026-12-10's correctness findings: a line ending in a
// colon and its list move together, or neither moves; and nothing
// vanishes.
func TestWashUpColonLinesKeepTheirLists(t *testing.T) {
	item := func(s string) entry { return entry{text: s, item: true} }
	// 1. A framing line introducing a list stays with it in the role.
	byKind := map[sections.Kind][]entry{sections.Role: {{text: "We are looking for a Care Assistant who can:"}, item("- wash"), item("- feed"), item("- dress")}}
	summaryFromRole(byKind)
	if len(byKind[sections.Summary]) != 0 {
		t.Errorf("1: the framing line left its list: summary %q", plain(byKind[sections.Summary]))
	}
	// 2. A repeated item under a colon line is kept, so the line isn't left alone.
	texts := map[sections.Kind][]string{
		sections.Summary:      {"You will hold a full UK driving licence."},
		sections.Requirements: {"Essential", "You will need:", "- You will hold a full UK driving licence."},
	}
	saidOnce(texts)
	if got := texts[sections.Requirements]; len(got) != 3 {
		t.Errorf("2: requirements %q", got)
	}
	// 3. A benefits label ending in a colon takes its list with it.
	byKind = map[sections.Kind][]entry{sections.Summary: {{text: "Example is a firm in Leeds."}, {text: "Rewards:"}, item("- 25 days holiday"), item("- pension")}}
	benefitsFromSummary(byKind)
	if got := plain(byKind[sections.Benefits]); !slices.Equal(got, []string{"Rewards:", "- 25 days holiday", "- pension"}) {
		t.Errorf("3: benefits %q", got)
	}
	// 4. A motto or advertiser line ending in a colon takes its list.
	byKind = map[sections.Kind][]entry{
		sections.Summary: {{text: "We are hiring a welder in Leeds."}, {text: "Our Values:"}, item("- Integrity"), item("- Teamwork")},
		sections.Role:    {{text: "About Example Recruitment:"}, item("- Founded 1990"), item("- 500 staff")},
	}
	advertisersOwnLines(byKind)
	if got := plain(byKind[sections.Summary]); !slices.Equal(got, []string{"We are hiring a welder in Leeds."}) {
		t.Errorf("4: summary %q", got)
	}
	if got := plain(byKind[sections.Role]); len(got) != 0 {
		t.Errorf("4: role %q", got)
	}
}

func TestWashUpTheSummarysFirstLineAndNothingVanishes(t *testing.T) {
	// 5. The summary's first line of prose is kept, behind an unsaid heading.
	byKind := map[sections.Kind][]entry{sections.Summary: {{heading: true}, {text: "We require a qualified electrician to join our team."}, {text: "More."}}}
	othersFromRoleAndSummary(byKind)
	if got := plain(byKind[sections.Summary]); len(got) != 2 {
		t.Errorf("5: summary %q", got)
	}
	// 6. What tidy replaces or drops goes to the boilerplate.
	texts := map[sections.Kind][]string{sections.Requirements: {"What you'll need to succeed:", "- A", "Skills:", "- B"}}
	tidy(texts)
	if got := texts[chunk.Boilerplate]; len(got) != 2 {
		t.Errorf("6: boilerplate %q", got)
	}
}

// The wash-up of 2026-12-10: rules no test caught when switched off, each
// now asserted through the whole chunk step.
func TestWashUpRulesThroughTheChunkStep(t *testing.T) {
	// Training the employer offers leaves the role for the benefits.
	h := `<p><strong>The Role</strong></p><ul><li>Lead the kitchen team</li><li>Cook fresh food</li><li>Plan the menus</li></ul><p>Our internal Learning and Development team also offer industry recognised apprenticeships to chefs.</p><p><strong>Benefits</strong></p><ul><li>Free meals on shift</li></ul>`
	if b := chunkTextAsRole(t, h, "Head Chef", "benefits"); !strings.Contains(b, "apprenticeships") {
		t.Errorf("training: benefits %q", b)
	}
	// "What you'll need to succeed:" opening the requirements is "Essential".
	h = `<p><strong>Requirements</strong></p><p>What you'll need to succeed:</p><ul><li>A full UK driving licence</li><li>Two years' experience</li></ul>`
	if r := chunkText(t, h, "Driver", "requirements"); !strings.HasPrefix(r, "Essential") || strings.Contains(r, "succeed") {
		t.Errorf("tidy: requirements %q", r)
	}
	// A line only naming the role is left out of it.
	h = `<p><strong>The Role</strong></p><p>The HGV Technician Role</p><ul><li>Service vehicles</li><li>Repair hydraulics</li><li>Keep records</li></ul>`
	for _, k := range []sections.Kind{sections.Summary, sections.Role} {
		if r := chunkText(t, h, "HGV Technician", k); strings.Contains(r, "HGV Technician Role") {
			t.Errorf("kindLine: %s %q", k, r)
		}
	}
	// A short strapline after a section's heading naming only the
	// advertiser goes with it.
	h = `<p><strong>The Role</strong></p><ul><li>Service vehicles</li><li>Repair hydraulics</li><li>Keep records</li></ul><p><strong>Why Example?</strong></p><p>Hiring Made Simple.</p>`
	if r := chunkTextAsRole(t, h, "HGV Technician", "role"); strings.Contains(r, "Hiring Made Simple") {
		t.Errorf("strapline: role %q", r)
	}
	// A heading of the responsibilities heads its prose too.
	h = `<p><strong>About the role</strong></p><p>We are hiring a Site Engineer in Leeds to join a busy team.</p><p><strong>Your Day-to-Day</strong></p><p>You'll set out works on site each morning.</p><ul><li>Set out works</li><li>Check levels</li></ul>`
	if r := chunkText(t, h, "Site Engineer", "role"); !strings.Contains(r, "Responsibilities\n\nYou'll set out works") {
		t.Errorf("headed: role %q", r)
	}
	// A list item among list items is kept over a lone line it repeats.
	texts := map[sections.Kind][]string{sections.Benefits: {"Company van and fuel card provided for all engineers.", "- Company van and fuel card provided for all engineers.", "- 25 days' holiday", "- Pension"}}
	saidOnce(texts)
	if got := texts[sections.Benefits]; len(got) != 3 || !strings.HasPrefix(got[0], "- ") {
		t.Errorf("item kept: benefits %q", got)
	}
	// A framing line isn't a recruiter's notice for the recruiting it names.
	l := Line{Text: "We're looking for a permanent Recruitment Consultant to join our recruitment agency in Leeds."}
	placeByFacts(&l, false)
	if l.Kind == chunk.Boilerplate || len(l.Facts) == 0 {
		t.Errorf("framing: %s by %s, facts %v", l.Kind, l.By, l.Facts)
	}
}

// The summary's first line of prose, when it introduces the duties, moves
// to the role with them (the wash-up of 2026-12-10).
func TestASummarysFirstLineIntroducingDutiesMoves(t *testing.T) {
	byKind := map[sections.Kind][]entry{sections.Summary: {
		{text: "- Temporary Operative - Immediate Start", item: true},
		{text: "We are looking for a reliable Operative. Key duties include:"},
		{text: "- Assembling pallets", item: true},
		{text: "- Using hand tools", item: true},
	}}
	othersFromRoleAndSummary(byKind)
	if got := plain(byKind[sections.Role]); len(got) != 3 {
		t.Errorf("role: %q", got)
	}
}

func TestItemTellsAListsItemsFromProse(t *testing.T) {
	h := `<p><b>The Role</b></p><p>You'll keep our vans on the road.</p><ul><li>Weld frames</li><li>Check welds</li></ul>`
	got := map[string]bool{}
	for _, l := range Lines(chunk.SectionsOf(ads.Ad{ID: "1", Title: "Welder", HTML: h}), "Welder") {
		got[l.Text] = l.Item()
	}
	for text, want := range map[string]bool{"You'll keep our vans on the road.": false, "Weld frames": true, "Check welds": true} {
		if v, ok := got[text]; !ok || v != want {
			t.Errorf("%q: Item %v (found %v), want %v; lines %v", text, v, ok, want, got)
		}
	}
}

// Under an applying heading, who'd suit the job is the requirements
// (D13), and a line worded as a job's kind takes it; a bare call to apply
// is boilerplate still (roadmap 2026-0105).
func TestAnApplyingHeadingKeepsTheJobsLines(t *testing.T) {
	h := `<p>We're hiring a technician for our Leeds workshop.</p>` +
		`<p><b>Apply Today</b></p>` +
		`<p>If you're an experienced HGV Technician looking for a long-term role with weekly pay, we'd love to hear from you.</p>` +
		`<p>If you're interested, apply today and we will be in touch.</p>` +
		`<p><b>Still interested, does this sound like you?</b></p>` +
		`<ul><li>Working knowledge of MS Office, and a general competence with systems</li><li>Click apply to send us your CV</li></ul>`
	got := map[string]Line{}
	for _, l := range Lines(chunk.SectionsOf(ads.Ad{ID: "1", Title: "HGV Technician", HTML: h}), "HGV Technician") {
		got[l.Text] = l
	}
	for text, want := range map[string]sections.Kind{
		"If you're an experienced HGV Technician looking for a long-term role with weekly pay, we'd love to hear from you.": sections.Requirements,
		"If you're interested, apply today and we will be in touch.":                                                        chunk.Boilerplate,
		"Working knowledge of MS Office, and a general competence with systems":                                             sections.Requirements,
		"Click apply to send us your CV":                                                                                    chunk.Boilerplate,
	} {
		if l := got[text]; l.Kind != want {
			t.Errorf("%q: %s by %q (section %s), want %s", text, l.Kind, l.By, l.Section, want)
		}
	}
}

// Under the employer's own heading, what it is, does, serves and where it
// is are the summary; its pitch is boilerplate still (roadmap 2026-0106).
func TestTheEmployersSettingUnderItsHeading(t *testing.T) {
	h := `<p>We're hiring a teaching assistant.</p>` +
		`<p><b>About the School</b></p>` +
		`<p>Our school supports pupils with Social, Emotional and Mental Health needs, alongside a range of diagnoses.</p>` +
		`<p>We provide high-quality education, adopting a thoughtful and informed approach tailored to the individual needs of each pupil.</p>` +
		`<p>Our staff work across 4 main campuses at Langley, Windsor and Maidenhead.</p>` +
		`<p>We are a supply chain performance improvement partner.</p>` +
		`<p>We pride ourselves on providing an excellent service to both our schools and candidates.</p>` +
		`<p>We are committed to protecting your privacy and we want everyone to feel welcome.</p>` +
		`<p>Grow with us, and together we'll create a greener future for all.</p>`
	got := map[string]Line{}
	for _, l := range Lines(chunk.SectionsOf(ads.Ad{ID: "1", Title: "Teaching Assistant", HTML: h}), "Teaching Assistant") {
		got[l.Text] = l
	}
	for text, want := range map[string]sections.Kind{
		"Our school supports pupils with Social, Emotional and Mental Health needs, alongside a range of diagnoses.":                     sections.Summary,
		"We provide high-quality education, adopting a thoughtful and informed approach tailored to the individual needs of each pupil.": sections.Summary,
		"Our staff work across 4 main campuses at Langley, Windsor and Maidenhead.":                                                      sections.Summary,
		"We are a supply chain performance improvement partner.":                                                                         sections.Summary,
		"We pride ourselves on providing an excellent service to both our schools and candidates.":                                       chunk.Boilerplate,
		"We are committed to protecting your privacy and we want everyone to feel welcome.":                                              chunk.Boilerplate,
		"Grow with us, and together we'll create a greener future for all.":                                                              chunk.Boilerplate,
	} {
		if l := got[text]; l.Kind != want {
			t.Errorf("%q: %s by %q (section %s), want %s", text, l.Kind, l.By, l.Section, want)
		}
	}
}

// A notice of a check the candidate must pass is a requirement, wherever
// it is, as safeguarding is (D15); equal opportunities and privacy stay
// boilerplate (roadmap 2026-0107).
func TestChecksToPassAreRequirements(t *testing.T) {
	for text, want := range map[string]sections.Kind{
		"By applying to this job you are confirming that you do not hold a criminal record and that you know of no legal reason why you cannot work with children.": sections.Requirements,
		"Please note that successful applicants will be required to undergo drug and alcohol testing, in line with our commitment to safety.":                       sections.Requirements,
		"The College is exempt from the Rehabilitation of Offenders Act 1974 and therefore all convictions, cautions and reprimands must be declared.":              sections.Requirements,
		"All offers are subject to a satisfactory background check and an occupational health assessment.":                                                          sections.Requirements,
		"We are an equal opportunities employer and welcome applications from all sections of the community.":                                                       chunk.Boilerplate,
		"We will process your personal data in line with our privacy notice.":                                                                                       chunk.Boilerplate,
	} {
		if l := lineOf(t, text, false); l.Kind != want {
			t.Errorf("%q: %s by %q, want %s", text, l.Kind, l.By, want)
		}
	}
}

// Under a benefits heading, a call to apply and the employer's pitch are
// boilerplate, and a duty or requirement worded so takes its kind; what
// the job offers stays (roadmap 2026-0109).
func TestABenefitsHeadingKeepsOnlyWhatsOffered(t *testing.T) {
	h := `<p>We're hiring a service advisor for our Leeds dealership.</p>` +
		`<p><b>What We Offer</b></p><ul>` +
		`<li>25 days' holiday plus bank holidays</li>` +
		`<li>Planned appointments instead of emergency responses</li>` +
		`<li>Award-winning training programme</li>` +
		`<li>Join one of the UK's most established logistics organisations</li>` +
		`<li>Assist in other areas of the workshop when required</li>` +
		`<li>Experience of working in a car dealership</li>` +
		`</ul><p>Ready to Join Us?</p>`
	got := map[string]Line{}
	for _, l := range Lines(chunk.SectionsOf(ads.Ad{ID: "1", Title: "Service Advisor", HTML: h}), "Service Advisor") {
		got[l.Text] = l
	}
	for text, want := range map[string]sections.Kind{
		"25 days' holiday plus bank holidays":                           sections.Benefits,
		"Planned appointments instead of emergency responses":           sections.Benefits,
		"Award-winning training programme":                              sections.Benefits,
		"Join one of the UK's most established logistics organisations": chunk.Boilerplate,
		"Assist in other areas of the workshop when required":           sections.Role,
		"Experience of working in a car dealership":                     sections.Requirements,
		"Ready to Join Us?":                                             chunk.Boilerplate,
	} {
		if l := got[text]; l.Kind != want {
			t.Errorf("%q: %s by %q (section %s), want %s", text, l.Kind, l.By, l.Section, want)
		}
	}
}

// A work pattern's word naming an agency's kind isn't the job's, and
// permanence after a fixed term is only later (roadmap 2026-0108).
func TestPatternsThatArentTheJobs(t *testing.T) {
	for text, want := range map[string]bool{
		"You'll be working in schools across Crawley, representing Example Education (a temp education agency) on an ad-hoc basis.":             false,
		"This role is being offered on a long term contract till July 2027 and then moving onto a permanent contract from August 2027.": false,
		"This is a temporary role covering maternity leave in our Crawley office.":                                                      true,
	} {
		l := lineOf(t, text, false)
		has := slices.ContainsFunc(l.Facts, func(f facts.Fact) bool {
			return f.Kind == "pattern" && (f.Values["value"] == "temporary" || f.Values["value"] == "permanent")
		})
		if has != want {
			t.Errorf("%q: a temporary or permanent pattern %v, want %v; facts %+v", text, has, want, l.Facts)
		}
	}
}

// What over-reached on every ad (2026-0106, 2026-0107, 2026-0109): an
// offer opening with a duty's word, a duty naming checks, a policy on
// convictions, the role's own lines and a legal notice under the
// employer's heading.
func TestTheFixesDontOverreach(t *testing.T) {
	h := `<p>We're hiring a teaching assistant.</p>` +
		`<p><b>About Us</b></p>` +
		`<p>This Senior Policy Manager role will be based in the Policy Team in London.</p>` +
		`<p>Some roles may require male or female employees only, where this is a genuine occupational requirement.</p>` +
		`<p><b>The Role</b></p><ul><li>Carry out background checks and onboarding work for new staff members</li>` +
		`<li>Credit control and customer credit checks</li></ul>` +
		`<p><b>What We Offer</b></p><ul>` +
		`<li>Support from an education-led consultant with a personal approach</li>` +
		`<li>Developing our people is important to us - we support and encourage development by offering ongoing professional training</li>` +
		`<li>25 days' holiday plus bank holidays</li>` +
		`</ul><p>Example is a Ban the Box employer and will consider the suitability of applicants with criminal records.</p>`
	got := map[string]Line{}
	for _, l := range Lines(chunk.SectionsOf(ads.Ad{ID: "1", Title: "Teaching Assistant", HTML: h}), "Teaching Assistant") {
		got[l.Text] = l
	}
	for text, want := range map[string]sections.Kind{
		"Carry out background checks and onboarding work for new staff members":                                                     sections.Role,
		"Credit control and customer credit checks":                                                                                 sections.Role,
		"Support from an education-led consultant with a personal approach":                                                         sections.Benefits,
		"Developing our people is important to us - we support and encourage development by offering ongoing professional training": sections.Benefits,
	} {
		if l := got[text]; l.Kind != want {
			t.Errorf("%q: %s by %q (section %s), want %s", text, l.Kind, l.By, l.Section, want)
		}
	}
	for _, text := range []string{
		"This Senior Policy Manager role will be based in the Policy Team in London.",
		"Some roles may require male or female employees only, where this is a genuine occupational requirement.",
		"Example is a Ban the Box employer and will consider the suitability of applicants with criminal records.",
	} {
		if l := got[text]; l.Kind == sections.Summary || strings.Contains(l.By, ByChecks) {
			t.Errorf("%q: %s by %q, want neither the setting nor a check", text, l.Kind, l.By)
		}
	}
}

// In the role, a check is a requirement only as a notice to the
// candidate; the person's duty to do checks stays the role's (2026-0107).
func TestChecksInTheRole(t *testing.T) {
	h := `<p><b>The Role</b></p>` +
		`<p>Setting up new accounts and carrying out credit checks.</p>` +
		`<p>You'll use your professional judgement to make clinical decisions, from assessing the needs of a new resident to implementing safeguarding policies.</p>` +
		`<p>All successful applicants must pass Drug and alcohol tests before starting employment.</p>` +
		`<p>You will manage a small team of care staff across the site.</p>`
	got := map[string]Line{}
	for _, l := range Lines(chunk.SectionsOf(ads.Ad{ID: "1", Title: "Nurse", HTML: h}), "Nurse") {
		got[l.Text] = l
	}
	for text, want := range map[string]bool{
		"Setting up new accounts and carrying out credit checks.": false,
		"You'll use your professional judgement to make clinical decisions, from assessing the needs of a new resident to implementing safeguarding policies.": false,
		"All successful applicants must pass Drug and alcohol tests before starting employment.":                                                               true,
	} {
		if l := got[text]; strings.Contains(l.By, ByChecks) != want {
			t.Errorf("%q: %s by %q, a check %v", text, l.Kind, l.By, want)
		}
	}
}

// The judged samples of each rule's moves (2026-0105 to 2026-0109): under
// an applying heading, who'd suit must name something specific; labelled
// perks and terms stay out of the pitch and the requirements; a school's
// safeguarding duty isn't a check; the employer's standing is its pitch.
func TestTheJudgedMovesRefined(t *testing.T) {
	h := `<p>We're hiring an electrician.</p>` +
		`<p><b>About Us</b></p>` +
		`<p>We are a friendly, knowledgeable and supportive team that values collaboration and innovation.</p>` +
		`<p>Example Joinery is a highly successful FTSE 100 business, with more than 900 depots nationwide.</p>` +
		`<p><b>The Role</b></p><ul><li>Follow the school's safeguarding policies and procedures.</li><li>Wire new circuits</li></ul>` +
		`<p><b>What We Offer</b></p><ul>` +
		`<li>Flexible working - Work-life balance and flexibility are key for our success. We empower our people to work flexibly.</li>` +
		`<li>Minimum 6-month assignment with potential for extension</li>` +
		`<li>A true team culture - A collaborative working environment where we believe our people are at the heart of everything we do</li>` +
		`<li>Manage your shifts and timesheets on the go with our app</li>` +
		`<li>25 days' holiday plus bank holidays</li></ul>` +
		`<p><b>Apply Today</b></p>` +
		`<p>If you are a qualified electrician looking for your next opportunity, we'd love to hear from you.</p>` +
		`<p>If you're passionate about making a difference and helping young people achieve their potential, we'd love to hear from you.</p>`
	got := map[string]Line{}
	for _, l := range Lines(chunk.SectionsOf(ads.Ad{ID: "1", Title: "Electrician", HTML: h}), "Electrician") {
		got[l.Text] = l
	}
	for text, want := range map[string]sections.Kind{
		"We are a friendly, knowledgeable and supportive team that values collaboration and innovation.":                               chunk.Boilerplate,
		"Follow the school's safeguarding policies and procedures.":                                                                    sections.Role,
		"Flexible working - Work-life balance and flexibility are key for our success. We empower our people to work flexibly.":        sections.Benefits,
		"A true team culture - A collaborative working environment where we believe our people are at the heart of everything we do":   sections.Benefits,
		"Manage your shifts and timesheets on the go with our app":                                                                     sections.Benefits,
		"If you are a qualified electrician looking for your next opportunity, we'd love to hear from you.":                            sections.Requirements,
		"If you're passionate about making a difference and helping young people achieve their potential, we'd love to hear from you.": chunk.Boilerplate,
	} {
		if l := got[text]; l.Kind != want {
			t.Errorf("%q: %s by %q (section %s), want %s", text, l.Kind, l.By, l.Section, want)
		}
	}
	if l := got["Example Joinery is a highly successful FTSE 100 business, with more than 900 depots nationwide."]; l.Kind == sections.Summary {
		t.Errorf("the employer's standing: %s by %q, want not the setting", l.Kind, l.By)
	}
	if l := got["Minimum 6-month assignment with potential for extension"]; l.Kind == sections.Requirements {
		t.Errorf("a term under the benefits: %s by %q, want not the requirements", l.Kind, l.By)
	}
}
