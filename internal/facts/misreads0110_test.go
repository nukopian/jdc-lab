package facts

import "testing"

// The facts the fresh draw at v0.13.0 found misread (roadmap 2026-0110).
func TestMisreadsOf0110(t *testing.T) {
	for line, want := range map[string]string{
		"You'll get paid from £12.25 - £14.75 / hour (inclusive of holiday pay)": "pay £12.25 - £14.75 / hour max=14.75 min=12.25 period=hour",
		"48 hours x £15.00 per hour = £720.00 gross per week":                    "hours 48 hours hours=48; pay £15.00 per hour min=15 period=hour; pay £720.00 gross per week min=720 period=week",
		"£16.50p/hr-£17.50 p/hr + Progression + 4 day work week":                 "pay £16.50p/hr-£17.50 p/hr max=17.5 min=16.5 period=hour",
	} {
		if got := read(line); got != want {
			t.Errorf("%q:\n got %q\nwant %q", line, got, want)
		}
	}
}
