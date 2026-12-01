package chunk

import (
	"fmt"
	"slices"
	"testing"

	"github.com/nukopian/jdc-lab/internal/headings"
	"github.com/nukopian/jdc-lab/internal/sections"
)

// Remote is kept only where nothing in the ad makes the job hybrid or says
// it isn't remote; a choice of the two is both; and what's said of the
// employer, or of applying, isn't read.
func TestArrangementsOfAnAd(t *testing.T) {
	ad := func(lines ...string) []sections.Section {
		var ps []headings.Part
		for _, l := range lines {
			ps = append(ps, text(l))
		}
		return []sections.Section{{Kind: sections.Role, Heading: "The Role", Parts: ps}}
	}
	for what, tt := range map[string]struct {
		ss   []sections.Section
		want []string
	}{
		"remote":              {ad("This is a fully remote role."), []string{"map[value:remote]"}},
		"days said elsewhere": {ad("Location: Remote", "You'll be in the office two days a week, and at home three."), []string{"map[value:hybrid]"}},
		"a choice":            {ad("Remote or hybrid working"), []string{"map[value:hybrid]", "map[value:remote]"}},
		"a choice, with days": {ad("Remote or hybrid working", "Hybrid - 2 days in the office"), []string{"map[value:hybrid]"}},
		"a promise":           {ad("This is a fully remote role.", "Opportunities to work from home."), []string{"map[value:remote]"}},
		"visits":              {ad("Location: Remote", "A remote role, with visits to customers' sites."), []string{"map[remote:with visits value:hybrid]"}},
		"a field job's":       {ad("Home based, working 40 hours a week.", "You'll repair boilers in customers' homes, with a van."), []string{"map[remote:with visits value:hybrid]"}},
		"travel":              {ad("This is a fully remote role.", "Extensive travel across England is required."), []string{"map[remote:with visits value:hybrid]"}},
		"on site":             {ad("Location: Remote", "Location: London - On-site"), []string{"map[remote:with visits value:hybrid]"}},
		"a travel job":        {ad("This is a fully remote role.", "You'll be a travel advisor, with travel insurance."), []string{"map[value:remote]"}},
		"not offered":         {ad("This is a remote role.", "We don't offer remote contracts."), nil},
		"refused":             {ad("Remote", "There is no remote working."), nil},
		"the employer's":      {[]sections.Section{{Kind: sections.Company, Heading: "About us", Parts: []headings.Part{text("We offer remote roles.")}}}, nil},
	} {
		var got []string
		for _, c := range Of(tt.ss, func(string) bool { return false }) {
			if c.Kind != sections.Details {
				continue
			}
			for _, f := range c.Facts {
				if f.Kind == "pattern" {
					got = append(got, fmt.Sprint(f.Values))
				}
			}
		}
		if !slices.Equal(got, tt.want) {
			t.Errorf("%s: got %q, want %q", what, got, tt.want)
		}
	}
}
