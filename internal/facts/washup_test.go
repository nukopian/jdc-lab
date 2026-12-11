package facts

import "testing"

// The wash-up before v0.13.0's findings in the facts, each reproduced.
func TestWashUp0130(t *testing.T) {
	for line, want := range map[string]string{
		// 3. A label after the salary isn't a sum on top.
		"Salary: £28,000 Additional benefits: 25 days holiday": "pay £28,000 min=28000",
		// 4. Projects named near the salary aren't the salary's.
		"Working on varied projects with a salary of £45,000": "pay £45,000 min=45000",
		// 6. Two figures of different periods aren't one range.
		"between £12 an hour and £25,000 a year": "pay £12 an hour min=12 period=hour; pay £25,000 a year min=25000 period=year",
	} {
		if got := read(line); got != want {
			t.Errorf("%q:\n got %q\nwant %q", line, got, want)
		}
	}
}
