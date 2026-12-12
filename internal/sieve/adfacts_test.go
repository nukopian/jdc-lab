package sieve

import (
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/nukopian/jdc-lab/internal/facts"
	"github.com/nukopian/jdc-lab/internal/headings"
	"github.com/nukopian/jdc-lab/internal/sections"
)

// listedOf returns the values of the facts of kind k the sieve's details
// list for an ad of sections ss, as strings.
func listedOf(ss []sections.Section, k string) []string {
	var got []string
	for _, c := range Of(ss, "Housing Officer") {
		if c.Kind != sections.Details {
			continue
		}
		for _, f := range c.Facts {
			if f.Kind == k {
				got = append(got, fmt.Sprint(f.Values))
			}
		}
	}
	return got
}

// textPart is a line of text, as the stages before give it.
func textPart(s string) headings.Part { return headings.Part{Role: headings.Text, Text: s} }

// role is an ad of one role section, its lines given.
func role(lines ...string) []sections.Section {
	var ps []headings.Part
	for _, l := range lines {
		ps = append(ps, textPart(l))
	}
	return []sections.Section{{Kind: sections.Role, Heading: "The Role", Parts: ps}}
}

// Remote is kept only where nothing in the ad makes the job hybrid or says
// it isn't remote; a choice of the two is both; and what's said of the
// employer, or of applying, isn't read (roadmap 2026-0047, brought back to
// the sieve by 2026-0119, with the cases 2026-0118's judging found).
func TestRemoteAndHybridOfTheWholeAd(t *testing.T) {
	for what, tt := range map[string]struct {
		ss   []sections.Section
		want []string
	}{
		"remote":              {role("This is a fully remote role."), []string{"map[value:remote]"}},
		"days said elsewhere": {role("Location: Remote", "You'll be in the office two days a week, and at home three."), []string{"map[value:hybrid]"}},
		"a choice":            {role("Remote or hybrid working"), []string{"map[value:hybrid]", "map[value:remote]"}},
		"a choice, with days": {role("Remote or hybrid working", "Hybrid - 2 days in the office"), []string{"map[value:hybrid]"}},
		"a promise":           {role("This is a fully remote role.", "Opportunities to work from home."), []string{"map[value:remote]"}},
		"visits":              {role("Location: Remote", "A remote role, with visits to customers' sites."), []string{"map[remote:with visits value:hybrid]"}},
		"a field job's":       {role("Home based, working 40 hours a week.", "You'll repair boilers in customers' homes, with a van."), []string{"map[remote:with visits value:hybrid]"}},
		"travel":              {role("This is a fully remote role.", "Extensive travel across England is required."), []string{"map[remote:with visits value:hybrid]"}},
		"on site":             {role("Location: Remote", "Location: London - On-site"), []string{"map[remote:with visits value:hybrid]"}},
		"a travel job":        {role("This is a fully remote role.", "You'll be a travel advisor, with travel insurance."), []string{"map[value:remote]"}},
		"not offered":         {role("This is a remote role.", "We don't offer remote contracts."), nil},
		"refused":             {role("Remote", "There is no remote working."), nil},
		"the employer's":      {[]sections.Section{{Kind: sections.Company, Heading: "About us", Parts: []headings.Part{textPart("We offer remote roles.")}}}, nil},
		// 2026-0118's judging, where the sieve read remote line by line:
		"a remote location": {role("A driver with access to a vehicle - essential due to the remote locations of some services"), nil},
		"the home's":        {role("Due to the remote location of the home, a full UK driving licence is preferred."), nil},
		"days at home":      {role("Temporary l 37.5 per week l 3 months l Hybrid", "3 days office / 2 days WFH"), []string{"map[value:hybrid]"}},
		// "x2 days" isn't read as days, so hybrid with visits: not remote.
		"days in office": {role("Flexibility: x2 days in office, 3 WFH"), []string{"map[remote:with visits value:hybrid]"}},
		"not suitable":   {role("This is an in-person role and is not suitable for remote or office-based working."), nil},
	} {
		got := listedOf(tt.ss, "pattern")
		got = slices.DeleteFunc(got, func(v string) bool {
			return v != "map[value:remote]" && v != "map[value:hybrid]" && v != "map[remote:with visits value:hybrid]"
		})
		slices.Sort(got)
		if !slices.Equal(got, tt.want) {
			t.Errorf("%s: got %q, want %q", what, got, tt.want)
		}
	}
}

// The checks of all an ad's text are listed in its details, each once, a
// level's in place of the one with none, what's said of applying too
// (roadmap 2026-0062); the lines stay where the sieve placed them.
func TestChecksInDetails(t *testing.T) {
	ss := []sections.Section{
		{Kind: sections.Role, Heading: "The Role", Parts: []headings.Part{textPart("You'll deliver parcels to homes across the city."),
			textPart("All staff must have an enhanced DBS check, and two professional references are required.")}},
		{Kind: sections.Requirements, Heading: "Requirements", Parts: []headings.Part{textPart("Enhanced DBS required"), textPart("A valid DBS is needed.")}},
		{Kind: sections.Apply, Heading: "How to apply", Parts: []headings.Part{textPart("You must have the right to work in the UK.")}},
	}
	got := listedOf(ss, "check")
	want := []string{"map[check:DBS level:enhanced]", "map[check:references]", "map[check:right to work]"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

// A figure of pay with no basis gives way to the same figure with one,
// wherever each is listed, and on-target pay with no currency sign is
// read (roadmap 2026-0066).
func TestPayBasisOfTheWholeAd(t *testing.T) {
	section := func(k sections.Kind, lines ...string) sections.Section {
		var ps []headings.Part
		for _, l := range lines {
			ps = append(ps, textPart(l))
		}
		return sections.Section{Kind: k, Heading: "Heading", Parts: ps}
	}
	for what, tt := range map[string]struct {
		ss   []sections.Section
		want []string
	}{
		"with no sign": {
			[]sections.Section{section(sections.Benefits, "The package is £35,000 for a year of it (OTE 50k).")},
			[]string{"map[basis:base currency:GBP min:35000]", "map[basis:on target max:50000]"}},
		"with a sign, and none": {
			[]sections.Section{section(sections.Benefits, "OTE £50,000", "The OTE 50k is what our people reach.")},
			[]string{"map[basis:on target currency:GBP max:50000]"}},
		// The same figure said plain, then with its basis: the basis wins,
		// not the first said (2026-0119's comparison with the chunker).
		"plain, then based, the same text": {
			[]sections.Section{section(sections.Benefits, "£48,000-£50,000 + 10% Bonus", "£48,000-£50,000 basic salary.")},
			[]string{"map[basis:base currency:GBP max:50000 min:48000]"}},
		"another figure is kept": {
			[]sections.Section{section(sections.Benefits, "£35,000 basic", "£36,000 after a year")},
			[]string{"map[basis:base currency:GBP min:35000]", "map[currency:GBP min:36000]"}},
	} {
		got := listedOf(tt.ss, "pay")
		slices.Sort(got)
		if !slices.Equal(got, tt.want) {
			t.Errorf("%s: got %q, want %q", what, got, tt.want)
		}
	}
}

// A fact written two ways ("Full Time", "full-time") is listed once, by
// its values, as the chunker listed it (the wash-up of 2026-12-12).
func TestAFactWrittenTwoWaysListedOnce(t *testing.T) {
	ss := []sections.Section{{Kind: sections.Details, Heading: "Details", Parts: []headings.Part{
		textPart("Full Time"), textPart("Hours: full-time"), textPart("£30,000 per annum"), textPart("Salary: £30,000 a year"),
	}}}
	for _, k := range []string{"pattern", "pay"} {
		if got := listedOf(ss, k); len(got) != 1 {
			t.Errorf("%s: listed %q, want once", k, got)
		}
	}
}

// Two facts of the same text whose values differ are both kept, however
// their values would print (the wash-up of 2026-12-12).
func TestJobsFactsKeyIsUnambiguous(t *testing.T) {
	fs := []facts.Fact{
		{Kind: "pay", Text: "x", Values: map[string]string{"a": "b c:d"}},
		{Kind: "pay", Text: "x", Values: map[string]string{"a": "b", "c": "d"}},
	}
	if got := jobsFacts(fs); len(got) != 2 {
		t.Errorf("jobsFacts kept %d, want both", len(got))
	}
}

// No chunk says it was placed by a flag a program no longer has: lines'
// -sieve went with the chunker (the wash-up of 2026-12-12).
func TestPlacedByNamesNoRetiredFlag(t *testing.T) {
	for _, c := range Of(role("We're hiring a welder in Leeds.", "You'll weld steel frames."), "Welder") {
		if strings.Contains(c.PlacedBy, "-sieve") {
			t.Errorf("%s placed by %q", c.Kind, c.PlacedBy)
		}
	}
}

// Blocks yields each ad's chunks in order, as ManyAds gives them, and
// stops at the classifier's error, yielding it (the wash-up of
// 2026-12-12, which made chunk and retrieval-set share it).
func TestBlocksInOrder(t *testing.T) {
	titles := []string{"Welder", "Driver", "Chef"}
	at := func(i int) (string, Sectioned) {
		return titles[i], Sectioned{Title: titles[i], Sections: role("We're hiring a " + titles[i] + ".")}
	}
	var got []string
	for c, err := range (Options{}).Blocks(len(titles), at) {
		if err != nil {
			t.Fatal(err)
		}
		got = append(got, c.ID)
	}
	if !slices.Equal(got, titles) {
		t.Errorf("got %v, want %v", got, titles)
	}
	failing := Options{Classify: func(_, _ []string) ([][]string, error) { return nil, errors.New("no model") }}
	for _, err := range failing.Blocks(1, func(int) (string, Sectioned) {
		return "1", Sectioned{Title: "Welder", Sections: []sections.Section{{Kind: sections.Unmapped, Heading: "Odds", Parts: []headings.Part{textPart("Something no rule places at all, said at length here.")}}}}
	}) {
		if err == nil {
			t.Error("no error from a failing classifier")
		}
		return
	}
	t.Error("Blocks yielded nothing for a failing classifier")
}
