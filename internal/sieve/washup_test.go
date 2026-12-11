package sieve

import (
	"slices"
	"testing"

	"github.com/nukopian/jdc-lab/internal/ads"
	"github.com/nukopian/jdc-lab/internal/chunk"
	"github.com/nukopian/jdc-lab/internal/facts"
	"github.com/nukopian/jdc-lab/internal/sections"
)

// The wash-up before v0.13.0's findings in the sieve, each reproduced.
func TestWashUp0130(t *testing.T) {
	kinds := func(h, title string) map[string]Line {
		got := map[string]Line{}
		for _, l := range Lines(chunk.SectionsOf(ads.Ad{ID: "1", Title: title, HTML: h}), title) {
			got[l.Text] = l
		}
		return got
	}
	// 1. A benefit naming a check is a benefit.
	got := kinds(`<p>We're hiring a driver.</p><p><b>Benefits</b></p><ul><li>Free annual medical check</li><li>25 days' holiday</li><li>Pension</li></ul>`, "Driver")
	if l := got["Free annual medical check"]; l.Kind != sections.Benefits {
		t.Errorf("1. a benefit naming a check: %s by %q", l.Kind, l.By)
	}
	// 2. The agency's kind is left out, the job's own pattern kept.
	l := Line{Text: "Unlike a permanent agency, this post is permanent."}
	placeByFacts(&l, false)
	if !slices.ContainsFunc(l.Facts, func(f facts.Fact) bool { return f.Kind == "pattern" }) {
		t.Errorf("2. the job's pattern lost: facts %+v", l.Facts)
	}
	// 5. A benefits list's last item keeps the guards: an offer worded as
	// a duty stays a benefit at the section's end too.
	got = kinds(`<p>We're hiring a nurse.</p><p><b>What We Offer</b></p><ul><li>25 days' holiday</li><li>Manage your shifts and timesheets on the go</li></ul>`, "Nurse")
	if l := got["Manage your shifts and timesheets on the go"]; l.Kind != sections.Benefits {
		t.Errorf("5. an offer at the benefits' end: %s by %q", l.Kind, l.By)
	}
	// 14. "then go on to manage permanent staff" isn't later permanence.
	l = Line{Text: "This is a permanent position; you will learn the systems and then go on to manage permanent staff."}
	placeByFacts(&l, false)
	if !slices.ContainsFunc(l.Facts, func(f facts.Fact) bool { return f.Kind == "pattern" && f.Values["value"] == "permanent" }) {
		t.Errorf("14. a permanent post read as later permanence: facts %+v", l.Facts)
	}
}

// 8. Who'd suit names the title's words, found without a regexp each.
func TestSpecificSuitByTheTitle(t *testing.T) {
	if !specificSuit("If you're a keen Welder looking for your next step, apply now", "Welder Fabricator") {
		t.Error("the title's word not found")
	}
	if specificSuit("If you're keen to grow, apply now", "Welder Fabricator") {
		t.Error("found what isn't there")
	}
}

// The wash-up's own run (before v0.13.0): under a benefits heading, a
// duty word followed by "from", "for" or "towards" is an offer, a duty
// word with its object a duty; and a check the candidate must pass stays
// a requirement there, item or prose.
func TestWashUp0130OnEveryAd(t *testing.T) {
	h := `<p>We're hiring a manager.</p><p><b>What We Offer</b></p><ul>` +
		`<li>Support from experienced education consultants</li>` +
		`<li>Support towards professional membership and chartership.</li>` +
		`<li>Support and mentoring from experienced colleagues</li>` +
		`<li>Support with professional memberships</li>` +
		`<li>Develop new skills and qualifications</li>` +
		`<li>Supporting with building compliance management</li>` +
		`<li>Subject to standard background checks</li>` +
		`<li>Lead continuous improvement initiatives to improve efficiency</li>` +
		`<li>25 days' holiday</li>` +
		`<li>Provide expert advice to officers on complex information requests</li></ul>` +
		`<p>By applying to this job you are confirming that you do not hold a criminal record.</p>`
	got := map[string]Line{}
	for _, l := range Lines(chunk.SectionsOf(ads.Ad{ID: "1", Title: "Manager", HTML: h}), "Manager") {
		got[l.Text] = l
	}
	for text, want := range map[string]sections.Kind{
		"Support from experienced education consultants":                                     sections.Benefits,
		"Support towards professional membership and chartership.":                           sections.Benefits,
		"Support and mentoring from experienced colleagues":                                  sections.Benefits,
		"Support with professional memberships":                                              sections.Benefits,
		"Develop new skills and qualifications":                                              sections.Benefits,
		"Supporting with building compliance management":                                     sections.Role,
		"Subject to standard background checks":                                              sections.Requirements,
		"Lead continuous improvement initiatives to improve efficiency":                      sections.Role,
		"Provide expert advice to officers on complex information requests":                  sections.Role,
		"By applying to this job you are confirming that you do not hold a criminal record.": sections.Requirements,
	} {
		if l := got[text]; l.Kind != want {
			t.Errorf("%q: %s by %q (section %s), want %s", text, l.Kind, l.By, l.Section, want)
		}
	}
}

// A line saying who's sought isn't the pitch, though it speaks with pride
// ("…is proud to be partnering with [Employer] to recruit an experienced
// Site Manager"); the TODO of 2026-12-11, step 1, narrowed.
func TestToRecruitIsWhosSought(t *testing.T) {
	text := "Example Recruitment is proud to be partnering with Northern Builders to recruit an experienced and commercially minded Site Manager."
	if l := lineOf(t, text, true); l.Kind == chunk.Boilerplate {
		t.Errorf("%q: %s by %q, want not the pitch", text, l.Kind, l.By)
	}
}

// A work pattern's word that isn't the job's: an agency's name, a career
// or training it qualifies, permanence only perhaps on offer (roadmap
// 2026-0110).
func TestPatternsThatArentTheJobs0110(t *testing.T) {
	for text, want := range map[string]bool{
		"Example Permanent Recruitment for Estate Agents are hiring a lettings negotiator in Leeds.":                    false,
		"This role suits someone looking to take their first step into an office-based career.":                       false,
		"You'll have access to hybrid training plus the ATA and MOT Tester qualifications.":                           false,
		"Supply work in local schools. Longer-term and permanent opportunities may also be available where suitable.": false,
		"This is a permanent, office-based role in our Leeds branch.":                                                 true,
		"We're hiring a permanent Recruitment Consultant for our Leeds office.":                                       true,
	} {
		l := lineOf(t, text, false)
		has := slices.ContainsFunc(l.Facts, func(f facts.Fact) bool { return f.Kind == "pattern" })
		if has != want {
			t.Errorf("%q: a pattern %v, want %v; facts %+v", text, has, want, l.Facts)
		}
	}
}

// The mini wash-up before v0.13.1: a pattern before a job title that
// opens with "training", "course" or the like is the job's; permanence
// only perhaps on offer is said of permanent work itself; "to recruit
// a…" is who's sought only when an agency works with an employer.
func TestWashUp0131(t *testing.T) {
	for text, want := range map[string]bool{
		"This is a full-time training role based in Leeds.":                      true,
		"We need a part-time Course Leader for our Leeds campus.":                true,
		"This is a temporary programme coordinator post in Leeds.":               true,
		"This is a permanent role; overtime may be available.":                   true,
		"You'll have access to hybrid training plus the MOT qualification.":      false,
		"Supply work in schools. Permanent opportunities may also be available.": false,
	} {
		l := lineOf(t, text, false)
		has := slices.ContainsFunc(l.Facts, func(f facts.Fact) bool { return f.Kind == "pattern" })
		if has != want {
			t.Errorf("%q: a pattern %v, want %v; facts %+v", text, has, want, l.Facts)
		}
	}
	for text, want := range map[string]sections.Kind{
		"We are delighted to be working with an award-winning housebuilder to recruit an experienced Site Manager.": sections.Summary,
		"We have used our network for over 20 years to recruit a diverse, award-winning workforce we are proud of.": chunk.Boilerplate,
	} {
		if l := lineOf(t, text, true); l.Kind != want {
			t.Errorf("%q: %s by %q, want %s", text, l.Kind, l.By, want)
		}
	}
}
