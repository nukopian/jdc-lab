package sections

import (
	"fmt"
	"slices"
	"testing"

	"github.com/nukopian/jdc-lab/internal/blocks"
	"github.com/nukopian/jdc-lab/internal/headings"
)

func TestOf(t *testing.T) {
	tests := []struct {
		heading string
		want    Kind // "" for none
	}{
		{"What you’ll be doing", Responsibilities},
		// Phrases joined by "&", "and" or a comma: the first chooses
		// (wash-up of 2026-0121); a compound of phrases keeps the rank.
		{"Experience & Training", Requirements},
		{"Experience, Training & Qualifications", Requirements},
		{"Training & Experience", Benefits},
		{"Skills Desirable", Desirable},
		{"Pay & Benefits", Benefits},
		{"Qualifications and experience: desirable", Desirable},
		{"The Role & Responsibilities", Responsibilities},
		{"Key Responsibilities include:", Responsibilities},
		{"Main Duties", Responsibilities},
		{"Day-to-day", Responsibilities},
		{"Why join us?", Benefits},
		{"What's on Offer", Benefits},
		{"In return for the above you can expect to receive:", Benefits},
		{"Essential Criteria", Requirements},
		{"What We're Looking For", Requirements},
		{"We are seeking:", Requirements},
		{"About You", Requirements},
		{"Desirable skills", Desirable},
		// Found by Iain: "NEED TO HAVE" over requirements, "NEED TO DO" over
		// duties, in 21 and 18 ads, were of no known kind.
		{"NEED TO HAVE:", Requirements},
		{"Candidates will need to have the following:", Requirements},
		{"NEED TO DO:", Responsibilities},
		{"What else do I need to know?", ""},
		{"Skills & Experience", Requirements},
		{"The opportunity", Summary},
		// What the job is, apart from the ad's opening and introductions.
		{"The Role", Role},
		{"Job Description", Role},
		{"Overview", Summary},
		{"About the Role", Role},
		{"About Us", Company},
		{"About Brightway Recruitment", Company},
		{"Why Brightway?", Benefits},
		// A heading starting "why" is a pitch, whatever phrases are in it.
		{"Why You'll Love This Role:", Benefits},
		{"Why Choose Day-to-Day Supply?", Benefits},
		{"Why Should You Apply?", Benefits},
		{"Why consider the role?", Benefits},
		{"How to Apply", Apply},
		{"Interested?", Apply},
		{"Equal Opportunities Statement", Legal},
		{"UK applicants only – no sponsorship available", Legal},
		{"Safeguarding and DBS Compliance", Legal},
		// Phrases of more than one kind: the kind whose rule comes first wins.
		{"What Our Client Offers:", Benefits},
		{"Company Benefits", Benefits},
		{"You will have access to an attractive benefits package including;", Benefits},
		{"Why Join Our Client?", Benefits},
		{"To be successful in this role, you will have:", Requirements},
		{"Company Description", Company},
		{"Day-to-day of the role", Responsibilities},
		{"As a Teaching Assistant, you will:", Responsibilities},
		{"You will have:", Requirements},
		{"You'll be someone who:", Requirements},
		{"JOB PURPOSE:", Role},
		// Details: its phrases, then any field's label.
		{"Job Details", Details},
		{"Location & travel", Details},
		{"Salary |", Details},
		{"Salary & Benefits", Benefits},
		{"Working Days", Details},
		// Shifts, and a shift's name heading its own hours.
		{"Shifts Available:", Details},
		{"Night Shift", Details},
		{"Rotation:", Details},
		{"Nights:", Details},
		{"As a Shift Engineer, you will:", Responsibilities},
		{"Shift Manager - About the Role", Role},
		{"Tasks", Responsibilities},
		// A longer phrase wins over the two in it: duties, not what's
		// required.
		{"Duties required", Responsibilities},
		{"Candidates will also require:", Requirements},
		{"What's in it for me?", Benefits},
		// From the second sample.
		{"WHAT IS IN IT FOR YOU?", Benefits},
		{"What you can expect:", Benefits},
		{"Who thrives here?", Requirements},
		{"What to expect", Responsibilities},
		{"THE BUSINESS", Company},
		{"Our Business", Company},
		{"The School:", Company},
		{"The school is looking for someone who:", Requirements},
		{"The school would like to hear from teachers who:", Requirements},
		{"The school is seeking an SEN Teacher who has:", Requirements},
		{"What the School Offers:", Benefits},
		{"Main Purpose of Job", Role},
		{"You must have:", Requirements},
		{"What We Need From You", Requirements},
		{"Personal Qualities", Requirements},
		{"Licence/Certification:", Requirements},
		{"To be eligible for this role, the potential 1:1 Tutor must:", Requirements},
		{"Recruitment Process", Apply},
		{"What you need:", Requirements},
		// "also" parts "you'll" from "need": without a phrase of its own, it
		// was "you'll", the responsibilities.
		{"You'll also need:", Requirements},
		{"You will also need:", Requirements},
		{"Your Day-to-Day", Responsibilities},
		{"What you need to do now", Apply},
		// Legal's name isn't one of its phrases: in a heading, it's more often a
		// job's field than a notice.
		{"Legal Information:", Legal},
		{"The Legal Bit:", Legal},
		{"As a Temporary Legal Secretary, your day-to-day tasks will include:", Responsibilities},
		{"About Brightway Legal Recruitment", Company},
		{"Temp Legal Secretary", ""},
		{"Software Development", ""},
		{"Your impact", ""},
	}
	for _, tt := range tests {
		got, ok := Of(headings.Key(tt.heading))
		if got != tt.want || ok != (tt.want != "") {
			t.Errorf("Of(%q) = %q, %t; want %q", tt.heading, got, ok, tt.want)
		}
	}
}

func TestAll(t *testing.T) {
	tests := []struct {
		heading string
		want    []Kind
	}{
		{"About you, and what's on offer", []Kind{Requirements, Benefits}},
		// Phrases that overlap both count: "in this role you will", and
		// "you will need" past its end.
		{"In this role you will need", []Kind{Responsibilities, Requirements}},
		// A phrase wholly inside a longer one doesn't: "profile" is
		// requirements, but here it's part of "company profile".
		{"Company Profile", []Kind{Company}},
	}
	for _, tt := range tests {
		if got := All(headings.Key(tt.heading)); !slices.Equal(got, tt.want) {
			t.Errorf("All(%q) = %q, want %q", tt.heading, got, tt.want)
		}
	}
}

func TestNamed(t *testing.T) {
	for text, want := range map[string]Kind{
		"Responsibilities":              Responsibilities,
		"Benefits":                      Benefits,
		"Our responsibilities to you":   "",
		"We offer a competitive salary": "",
		// "&" is read as "and" (record 2026-0121).
		"Skills & Experience":   Requirements,
		"Skills and Experience": Requirements,
		"Terms & Conditions":    "",
	} {
		got, ok := Named(headings.Key(text))
		if got != want || ok != (want != "") {
			t.Errorf("Named(%q) = %q, %t; want %q", text, got, ok, want)
		}
	}
}

// TestRules checks headings.txt: every kind but Unmapped has phrases, and
// no phrase means two kinds.
func TestRules(t *testing.T) {
	if amb := phrases.Ambiguous(); len(amb) > 0 {
		t.Errorf("phrases with more than one kind: %v", amb)
	}
	// That every kind has a rule, init checks. A rule written with =>
	// leaves out its kind's name.
	if k, ok := Named("legal"); ok {
		t.Errorf(`"legal" is a phrase, of %q`, k)
	}
	if k, ok := Named("benefits"); !ok || k != Benefits {
		t.Errorf(`"benefits" = %q, %t; want benefits`, k, ok)
	}
}

func TestDivide(t *testing.T) {
	html := `<p>We're a friendly team.</p>` +
		`<p><strong>Key Responsibilities</strong></p><ul><li>Drive</li></ul>` +
		`<p><strong>Software Development</strong></p><p>Some Go.</p>` +
		`<p><strong>Salary:</strong> £30,000</p>` +
		`<p>Benefits</p><ul><li>Pension</li></ul>`
	var got []string
	for _, s := range Divide(headings.Read(blocks.Split(html), "Driver")) {
		line := fmt.Sprintf("%s %q:", s.Kind, s.Heading)
		if s.ByName {
			line = "by name " + line
		}
		for _, p := range s.Parts {
			line += fmt.Sprintf(" %s(%s)", p.Role, p.Text)
		}
		got = append(got, line)
	}
	want := []string{
		`summary "": text(We're a friendly team.)`,
		`responsibilities "Key Responsibilities": text(Drive)`,
		`unmapped "Software Development": text(Some Go.) field(Salary: £30,000)`,
		`by name benefits "Benefits": text(Pension)`,
	}
	if !slices.Equal(got, want) {
		t.Errorf("\n got: %q\nwant: %q", got, want)
	}
}

func TestDivideWithNoSummary(t *testing.T) {
	ss := Divide(headings.Read(blocks.Split(`<p><b>About us</b></p><p>We care.</p>`), ""))
	if len(ss) != 1 || ss[0].Kind != Company {
		t.Errorf("got %+v, want one company section", ss)
	}
}

func TestExplain(t *testing.T) {
	for key, want := range map[string]string{
		"why join us":           `it starts "why"`,
		"what you'll be doing":  `"what you'll be doing" in headings.txt`,
		"desirable skills":      `"desirable" in headings.txt, over "skills" (requirements)`,
		"experience & training": `"experience" in headings.txt, the first of the phrases it joins, over "training" (benefits)`,
		"about brightway":       `it starts "about"`,
		"working hours":         `"working hours" in headings.txt`,
		"our depots":            "no phrase in headings.txt",
	} {
		if got := Explain(key); got != want {
			t.Errorf("Explain(%q) = %q, want %q", key, got, want)
		}
	}
}

// A short plain line with a section's phrase, followed by a list, starts
// that section: a sub-heading such as "Highly Desirable" among the
// requirements, or "Key Skills". Not followed by a list, or longer than a
// heading's six words, or a sentence, it's text.
func TestDivideLineBeforeAList(t *testing.T) {
	html := `<p><strong>What We're Looking For</strong></p>` +
		`<p>Essential Experience &amp; Qualifications</p><ul><li>Five years in post</li></ul>` +
		`<p>Highly Desirable</p><ul><li>Higher Education</li></ul>` +
		`<p>Desirable but not essential.</p><ul><li>A van</li></ul>` +
		`<p>Key Skills</p><ul><li>Excel</li></ul>` +
		`<p>Further desirable things we would love you to have</p><ul><li>A boat</li></ul>` +
		`<p>Desirable</p><p>Not a list after it, but the line's a section's name.</p>`
	var got []string
	for _, s := range Divide(headings.Read(blocks.Split(html), "Manager")) {
		line := fmt.Sprintf("%s %q:", s.Kind, s.Heading)
		for _, p := range s.Parts {
			line += fmt.Sprintf(" %s(%s)", p.Role, p.Text)
		}
		got = append(got, line)
	}
	want := []string{
		`requirements "What We're Looking For":`,
		`requirements "Essential Experience & Qualifications": text(Five years in post)`,
		`desirable "Highly Desirable": text(Higher Education) text(Desirable but not essential.) text(A van)`,
		`requirements "Key Skills": text(Excel) text(Further desirable things we would love you to have) text(A boat)`,
		`desirable "Desirable": text(Not a list after it, but the line's a section's name.)`,
	}
	if !slices.Equal(got, want) {
		t.Errorf("\n got: %q\nwant: %q", got, want)
	}
}

// The title run into a heading of no known kind is the ad's subtitle:
// text, in the section it's in. Run into a known one, it starts it.
func TestDivideSubtitle(t *testing.T) {
	html := `<p><b>Head Chef - Oldham Gastropub</b></p><p>We cook.</p>` +
		`<p><b>Head Chef - Key Responsibilities</b></p><p>Cooking.</p>`
	var got []string
	for _, s := range Divide(headings.Read(blocks.Split(html), "Head Chef")) {
		line := fmt.Sprintf("%s %q:", s.Kind, s.Heading)
		for _, p := range s.Parts {
			line += fmt.Sprintf(" %s(%s)", p.Role, p.Text)
		}
		got = append(got, line)
	}
	want := []string{
		`summary "": repeat(Head Chef) text(Oldham Gastropub) text(We cook.) repeat(Head Chef)`,
		`responsibilities "Key Responsibilities": text(Cooking.)`,
	}
	if !slices.Equal(got, want) {
		t.Errorf("\n got: %q\nwant: %q", got, want)
	}
}

// Found in the wash-up: the title made longer by a word isn't split, and
// a label after the title, ending in a colon or over a list, is a
// heading, not a subtitle.
func TestDivideNotSubtitle(t *testing.T) {
	html := `<p><b>Head Chef Manager</b></p><p>We cook.</p>` +
		`<p><b>Head Chef - Position Remuneration</b></p><ul><li>£30,000</li></ul>` +
		`<p><b>Head Chef - You:</b></p><p>Can cook.</p>`
	var got []string
	for _, s := range Divide(headings.Read(blocks.Split(html), "Head Chef")) {
		line := fmt.Sprintf("%s %q:", s.Kind, s.Heading)
		for _, p := range s.Parts {
			line += fmt.Sprintf(" %s(%s)", p.Role, p.Text)
		}
		got = append(got, line)
	}
	want := []string{
		`unmapped "Head Chef Manager": text(We cook.) repeat(Head Chef)`,
		`unmapped "Position Remuneration": text(£30,000) repeat(Head Chef)`,
		`unmapped "You:": text(Can cook.)`,
	}
	if !slices.Equal(got, want) {
		t.Errorf("\n got: %q\nwant: %q", got, want)
	}
}

// A heading set apart by italic alone, of no known kind, is text: italic
// sets notes, straplines and codes apart as often as headings. Over a
// list, or of a known kind, it's a heading still, as one in bold is.
func TestDivideItalic(t *testing.T) {
	html := `<p>We're a friendly team.</p>` +
		`<p><em>Support | SQL | Deployment</em></p><p>Join us in Leeds.</p>` +
		`<p><em>Key Responsibilities</em></p><p>Cooking.</p>` +
		`<p><em>It would be great if you also have</em></p><ul><li>A van</li></ul>` +
		`<p><i>Want to know more?</i></p><p>Call us.</p>` +
		`<p><b>Software Development</b></p><p>Some Go.</p>`
	var got []string
	for _, s := range Divide(headings.Read(blocks.Split(html), "")) {
		line := fmt.Sprintf("%s %q:", s.Kind, s.Heading)
		for _, p := range s.Parts {
			line += fmt.Sprintf(" %s(%s)", p.Role, p.Text)
		}
		got = append(got, line)
	}
	want := []string{
		`summary "": text(We're a friendly team.) text(Support | SQL | Deployment) text(Join us in Leeds.)`,
		`responsibilities "Key Responsibilities": text(Cooking.)`,
		`unmapped "It would be great if you also have": text(A van) text(Want to know more?) text(Call us.)`,
		`unmapped "Software Development": text(Some Go.)`,
	}
	if !slices.Equal(got, want) {
		t.Errorf("\n got: %q\nwant: %q", got, want)
	}
}

// Found in the wash-up: the title made longer, joined back into one
// heading, keeps its italic, so it's read as any heading only italic set
// apart is.
func TestDivideItalicTitleMadeLonger(t *testing.T) {
	html := `<p>We cook.</p><p><em>Head Chef Manager</em></p><p>Join us.</p>`
	var got []string
	for _, s := range Divide(headings.Read(blocks.Split(html), "Head Chef")) {
		line := fmt.Sprintf("%s %q:", s.Kind, s.Heading)
		for _, p := range s.Parts {
			line += fmt.Sprintf(" %s(%s)", p.Role, p.Text)
		}
		got = append(got, line)
	}
	want := []string{`summary "": text(We cook.) text(Head Chef Manager) text(Join us.)`}
	if !slices.Equal(got, want) {
		t.Errorf("\n got: %q\nwant: %q", got, want)
	}
}

// A run of lines that each open with a bold label, the same mark after
// each, straight after a heading or a line ending in a colon, is a list
// under it, not a heading for each line (roadmap 2026-0028).
func TestDivideBoldLabels(t *testing.T) {
	show := func(html string) []string {
		var got []string
		for _, s := range Divide(headings.Read(blocks.Split(html), "Manager")) {
			line := fmt.Sprintf("%s %q:", s.Kind, s.Heading)
			for _, p := range s.Parts {
				role := p.Role.String()
				if p.Item {
					role = "item"
				}
				line += fmt.Sprintf(" %s(%s)", role, p.Text)
			}
			got = append(got, line)
		}
		return got
	}
	for what, tt := range map[string]struct {
		html string
		want []string
	}{
		"after a heading": {
			`<p><b>What Drives Us</b></p><p><b>Care</b> - We look after people.</p><p><b>Pride</b> - We do it well.</p><p><b>Trust</b> - We keep our word.</p>`,
			[]string{`unmapped "What Drives Us": item(Care - We look after people.) item(Pride - We do it well.) item(Trust - We keep our word.)`}},
		"after a line ending in a colon": {
			`<p>We run a busy depot.</p><p>You can choose from these:</p><p><b>Early:</b> 06:00 - 14:00</p><p><b>Late:</b> 14:00 - 22:00</p>`,
			[]string{`summary "": text(We run a busy depot.)`, `unmapped "You can choose from these:": item(Early: 06:00 - 14:00) item(Late: 14:00 - 22:00)`}},
		"after a sentence ending in a colon": {
			`<p>We run a busy depot, and we work in two shifts, which you can choose between:</p><p><b>Early:</b> 06:00 - 14:00</p><p><b>Late:</b> 14:00 - 22:00</p>`,
			[]string{`summary "": text(We run a busy depot, and we work in two shifts, which you can choose between:) item(Early: 06:00 - 14:00) item(Late: 14:00 - 22:00)`}},
		"a label of a known kind among them": {
			`<p><b>The Package</b></p><p><b>Health:</b> Private cover.</p><p><b>Car:</b> A company car.</p><p><b>Benefits:</b> A gym on site.</p>`,
			[]string{`benefits "The Package": item(Health: Private cover.) item(Car: A company car.) item(Benefits: A gym on site.)`}},
		"a bold line amid them": {
			`<p><b>Rota Options</b></p><p><b>Early:</b> 06:00 - 14:00</p><p><b>Weekend Cover</b></p><p><b>Late:</b> 14:00 - 22:00</p>`,
			[]string{`details "Rota Options": item(Early: 06:00 - 14:00) item(Weekend Cover) item(Late: 14:00 - 22:00)`}},
		"mostly known kinds": {
			`<p><b>The Detail</b></p><p><b>Benefits:</b> A gym on site.</p><p><b>Responsibilities:</b> Running the depot.</p>`,
			[]string{`unmapped "The Detail":`, `benefits "Benefits:": text(A gym on site.)`, `responsibilities "Responsibilities:": text(Running the depot.)`}},
		"mixed marks": {
			`<p><b>What Drives Us</b></p><p><b>Care</b> - We look after people.</p><p><b>Pride:</b> We do it well.</p>`,
			[]string{`unmapped "What Drives Us":`, `unmapped "Care": text(- We look after people.)`, `unmapped "Pride:": text(We do it well.)`}},
		"no mark": {
			`<p><b>What Drives Us</b></p><p><b>Acme Staffing</b> is hiring now.</p><p><b>Beta Recruitment</b> is hiring too.</p>`,
			// Not a list, but since roadmap 2026-0067 each is a sentence.
			[]string{`unmapped "What Drives Us": text(Acme Staffing is hiring now.) text(Beta Recruitment is hiring too.)`}},
		"a lone label": {
			`<p><b>What Drives Us</b></p><p><b>Care</b> - We look after people.</p><p>That's all.</p>`,
			[]string{`unmapped "What Drives Us":`, `unmapped "Care": text(- We look after people.) text(That's all.)`}},
		"after a code": {
			`<p><b>#LI-AB1</b></p><p><b>Care</b> - We look after people.</p><p><b>Pride</b> - We do it well.</p>`,
			// A job board's code is text, no heading (roadmap 2026-0042).
			[]string{`summary "": text(#LI-AB1)`, `unmapped "Care": text(- We look after people.)`, `unmapped "Pride": text(- We do it well.)`}},
		"after a field": {
			`<p>Location: Leeds</p><p><b>Care</b> - We look after people.</p><p><b>Pride</b> - We do it well.</p>`,
			[]string{`summary "": field(Location: Leeds)`, `unmapped "Care": text(- We look after people.)`, `unmapped "Pride": text(- We do it well.)`}},
	} {
		if got := show(tt.html); !slices.Equal(got, tt.want) {
			t.Errorf("%s:\n got: %q\nwant: %q", what, got, tt.want)
		}
	}
}

// A line whose bold opening, of no known kind, runs on into its sentence,
// in lower case or after a comma or semicolon, is one line of text where
// it is, not a heading over the rest (roadmap 2026-0067).
func TestDivideBoldOpenings(t *testing.T) {
	show := func(html string) []string {
		var got []string
		for _, s := range Divide(headings.Read(blocks.Split(html), "Manager")) {
			line := fmt.Sprintf("%s %q:", s.Kind, s.Heading)
			for _, p := range s.Parts {
				line += fmt.Sprintf(" %s(%s)", p.Role, p.Text)
			}
			got = append(got, line)
		}
		return got
	}
	for what, tt := range map[string]struct {
		html string
		want []string
	}{
		"an ad's first line": {
			`<p><b>Acme Staffing</b> are working with a growing firm in Leeds.</p><p><b>The Role</b></p><p>Driving vans.</p>`,
			[]string{`summary "": text(Acme Staffing are working with a growing firm in Leeds.)`, `role "The Role": text(Driving vans.)`}},
		"after a comma": {
			`<p><b>About Us</b></p><p>We build homes.</p><p><b>Acme Staffing</b>, a trusted agency, is hiring.</p>`,
			[]string{`company "About Us": text(We build homes.) text(Acme Staffing, a trusted agency, is hiring.)`}},
		"amid a section": {
			`<p><b>The Role</b></p><p>Driving vans.</p><p><b>Previous warehouse work</b> is welcome but not needed.</p>`,
			[]string{`role "The Role": text(Driving vans.) text(Previous warehouse work is welcome but not needed.)`}},
		"going on with a capital": {
			`<p><b>The Role</b></p><p>Driving vans.</p><p><b>Ready to start?</b> Send us your CV today.</p>`,
			[]string{`role "The Role": text(Driving vans.)`, `unmapped "Ready to start?": text(Send us your CV today.)`}},
		"a bracket after it": {
			`<p><b>Full Stack Developer</b> (Python &amp; React)</p><p>We build apps.</p>`,
			[]string{`unmapped "Full Stack Developer": text((Python & React)) text(We build apps.)`}},
		"a known kind": {
			`<p><b>The Role</b></p><p>Driving vans.</p><p><b>Apply now</b> with your CV.</p>`,
			[]string{`role "The Role": text(Driving vans.)`, `apply "Apply now": text(with your CV.)`}},
	} {
		if got := show(tt.html); !slices.Equal(got, tt.want) {
			t.Errorf("%s:\n got: %q\nwant: %q", what, got, tt.want)
		}
	}
}

// A short plain line wholly of headings' phrases, its other words only
// joiners, is a heading by its words (record 2026-0121).
func TestWholly(t *testing.T) {
	for text, want := range map[string]Kind{
		"Desirable Skills":                     Desirable,
		"Employee Benefits":                    Benefits,
		"Skills & Experience":                  Requirements,
		"Excellent communication skills":       "",
		"Experience with relational databases": "",
		"Knowledge of Django REST Framework":   "",
	} {
		got, ok := wholly(text)
		if got != want || ok != (want != "") {
			t.Errorf("wholly(%q) = %q, %t; want %q", text, got, ok, want)
		}
	}
}
