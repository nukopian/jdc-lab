package chunk

import (
	"fmt"
	"slices"
	"testing"

	"github.com/nukopian/jdc-lab/internal/headings"
	"github.com/nukopian/jdc-lab/internal/sections"
)

// A figure of pay with no basis gives way to the same figure with one,
// wherever each is listed.
func TestPayBasisOfAnAd(t *testing.T) {
	section := func(k sections.Kind, lines ...string) sections.Section {
		var ps []headings.Part
		for _, l := range lines {
			ps = append(ps, text(l))
		}
		return sections.Section{Kind: k, Heading: "Heading", Parts: ps}
	}
	for what, tt := range map[string]struct {
		ss   []sections.Section
		want []string
	}{
		"plain, then said": {
			[]sections.Section{section(sections.Summary, "The salary for the post is £35,000, and more."), section(sections.Benefits, "£35,000 basic")},
			[]string{"map[basis:base currency:GBP min:35000]"}},
		"on target, then plain": {
			[]sections.Section{section(sections.Benefits, "OTE £60,000"), section(sections.Summary, "You could be paid £60,000 for all of it.")},
			[]string{"map[basis:on target currency:GBP max:60000]"}},
		"in the ad's own details": {
			[]sections.Section{section(sections.Details, "£35,000"), section(sections.Benefits, "We pay a basic salary of £35,000.")},
			[]string{"map[basis:base currency:GBP min:35000]"}},
		"uncapped said once": {
			[]sections.Section{section(sections.Benefits, "OTE £60,000", "An uncapped OTE of £60,000")},
			[]string{"map[basis:on target currency:GBP max:60000 uncapped:yes]"}},
		"with no sign": {
			[]sections.Section{section(sections.Benefits, "The package is £35,000 for a year of it (OTE 50k).")},
			[]string{"map[basis:base currency:GBP min:35000]", "map[basis:on target max:50000]"}},
		"with a sign, and none": {
			[]sections.Section{section(sections.Benefits, "OTE £50,000", "The OTE 50k is what our people reach.")},
			[]string{"map[basis:on target currency:GBP max:50000]"}},
		"both are kept": {
			[]sections.Section{section(sections.Benefits, "£35,000 basic", "OTE £60,000")},
			[]string{"map[basis:base currency:GBP min:35000]", "map[basis:on target currency:GBP max:60000]"}},
		"another figure is kept": {
			[]sections.Section{section(sections.Benefits, "£35,000 basic", "£36,000 after a year")},
			[]string{"map[basis:base currency:GBP min:35000]", "map[currency:GBP min:36000]"}},
		"another period is kept": {
			[]sections.Section{section(sections.Benefits, "£500 basic", "£500 per week")},
			[]string{"map[basis:base currency:GBP min:500]", "map[currency:GBP min:500 period:week]"}},
	} {
		var got []string
		for _, c := range Of(tt.ss, func(string) bool { return false }) {
			if c.Kind != sections.Details {
				continue
			}
			for _, f := range c.Facts {
				if f.Kind == "pay" {
					got = append(got, fmt.Sprint(f.Values))
				}
			}
		}
		slices.Sort(got)
		if !slices.Equal(got, tt.want) {
			t.Errorf("%s: got %q, want %q", what, got, tt.want)
		}
	}
}
