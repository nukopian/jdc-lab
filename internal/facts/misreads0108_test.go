package facts

import "testing"

// The facts 2026-0097's sample found misread, by the maintainer and the
// Claude judge (roadmap 2026-0108): a period after the figure, a range
// said "between", hours a week, and sums that aren't the job's pay.
func TestADoubledSignIsItsCurrency(t *testing.T) {
	fs := Find("Earn £12.71 - ££19.07 per hour")
	if len(fs) != 1 || fs[0].Values["currency"] != "GBP" {
		t.Errorf("Find = %+v, want one range in GBP", fs)
	}
}

func TestMisreadsOf0108(t *testing.T) {
	for line, want := range map[string]string{
		"Earn £12.71 - ££19.07 per hour":      "pay £12.71 - ££19.07 per hour max=19.07 min=12.71 period=hour",
		"The rate of pay is £12.71 per hour.": "pay £12.71 per hour min=12.71 period=hour",
		"£33,155.89 basic salary per year":    "pay £33,155.89 basic salary per year basis=base min=33155.89 period=year",
		"Day Rate: £320-345 Inside":           "pay £320-345 max=345 min=320 period=day",
		"The rates of pay will be between £170 and £280 a day, depending on qualifications.":        "pay between £170 and £280 a day max=280 min=170 period=day",
		"A salary between £50,000 and £60,000 (dependent on experience)":                            "pay between £50,000 and £60,000 max=60000 min=50000",
		"You will do an average of 10 hours work a week Monday-Friday":                              "hours 10 hours work a week per_week=10; schedule Monday-Friday days=Monday-Friday",
		"Realistic earnings with overtime: about £40,000-£44,000":                                   "pay £40,000-£44,000 max=44000 min=40000",
		"Experience managing projects from approximately £50k to several million pounds.":           "pay £50k min=50000 sum=yes",
		"Overtime paid at £27.44 per hour":                                                          "pay £27.44 per hour min=27.44 period=hour sum=yes",
		"Just one extra day a month could earn you £3,000 more per year on top of your base salary": "pay £3,000 min=3000 sum=yes",
		"Basic Salary: £27,000, increasing to £28,000 after 12 months":                              "pay £27,000 basis=base min=27000; pay £28,000 min=28000 sum=yes",
		"£18.29 + £2.21 holiday pay = £20.50":                                                       "pay £18.29 min=18.29; pay £2.21 min=2.21 sum=yes; pay £20.50 min=20.5",
	} {
		if got := read(line); got != want {
			t.Errorf("%q:\n got %q\nwant %q", line, got, want)
		}
	}
}
