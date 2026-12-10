package facts

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

// read shows a line's facts, each as its kind, text and values in order:
// "pay £30,000 basis=base min=30000".
func read(line string) string {
	var out []string
	for _, f := range Find(line) {
		s := f.Kind + " " + f.Text
		keys := make([]string, 0, len(f.Values))
		for k := range f.Values {
			if k != "currency" {
				keys = append(keys, k)
			}
		}
		slices.Sort(keys)
		for _, k := range keys {
			s += fmt.Sprintf(" %s=%s", k, f.Values[k])
		}
		out = append(out, s)
	}
	return strings.Join(out, "; ")
}

// Pay's basis and ranges, and hours, read as they're meant (roadmap
// 2026-0090, from 2026-0069): an extra that can be earned is a sum, not
// the total; a figure with the chance to boost it is the base; "uncapped
// OTE" and "estimated earnings" are on target; "£42-48,000" is from
// £42,000; "Hours: 40 Per week" is hours, not pay; "2 hours away" is a
// distance; a postcode's "0PA" isn't per annum.
func TestMisreads(t *testing.T) {
	for line, want := range map[string]string{
		"£30,000 basic, with earning potential by up to a further £8,000":                     "pay £30,000 basis=base min=30000; pay £8,000 max=8000 sum=yes",
		"Earn £35,517 annually, with the opportunity to boost your earnings through overtime": "pay £35,517 annually basis=base min=35517 period=year",
		"£90k-120k uncapped OTE":                            "pay £90k-120k basis=on target max=120000 min=90000 uncapped=yes",
		"Salary £28,000 with estimated earnings of £40,000": "pay £28,000 basis=base min=28000; pay £40,000 basis=on target max=40000",
		"£42-48,000 per annum":                              "pay £42-48,000 per annum max=48000 min=42000 period=year",
		"£25-28k":                                           "pay £25-28k max=28000 min=25000",
		"£12-14 per hour":                                   "pay £12-14 per hour max=14 min=12 period=hour",
		"Hours: 40 Per week":                                "hours 40 Per week per_week=40",
		"Moving from more than 2 hours away":                "",
		"Location: Glasgow G2 0PA":                          "location G2 0PA postcode=G2 0PA",
	} {
		if got := read(line); got != want {
			t.Errorf("%q:\n got %q\nwant %q", line, got, want)
		}
	}
}
