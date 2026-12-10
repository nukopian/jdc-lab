package facts

import (
	"strings"
	"testing"
)

// sums shows a line's pay facts by their text, each marked "sum" where
// it isn't the job's pay: "£30,000; sum £4,500".
func sums(line string) string {
	var out []string
	for _, f := range Find(line) {
		if f.Kind != "pay" {
			continue
		}
		s := f.Text
		if NotTheJobs(f) {
			s = "sum " + s
		}
		out = append(out, s)
	}
	return strings.Join(out, "; ")
}

// A sum that isn't the job's pay, a one-off or a bonus or an allowance,
// or a project's value, is marked so; the job's pay beside it isn't
// (roadmap 2026-0090, D1 and D2).
func TestNotTheJobsPay(t *testing.T) {
	for line, want := range map[string]string{
		// One-offs.
		"A £750 Golden Hello is just one of the ways we'll reward you.":                       "sum £750",
		"£30,000 - £36,000 + Full Teacher Training + £4,500 Golden Hello":                     "£30,000 - £36,000; sum £4,500",
		"- Sign-on bonus of £1,500 - £2,500":                                                  "sum £1,500 - £2,500",
		"£1,500 joining bonus, paid in two instalments (£750 at 6 months, £750 at 12 months)": "sum £750; sum £750",
		"Up to £5,000 relocation package":                                                     "sum Up to £5,000",
		"Relocation support of up to £5,000 to help you settle in":                            "sum up to £5,000",
		// Bonuses and allowances on top.
		"KPI Bonus - £150 per month":                                      "sum £150 per month",
		"- Ofsted performance bonus: £3,000 for an Outstanding judgement": "sum £3,000",
		"£58,000 - £61,000 + £8,000 Car Allowance + 10% Bonus":            "£58,000 - £61,000; sum £8,000",
		"Attendance allowance up to £1,400 per year":                      "sum up to £1,400 per year",
		// A project's value.
		"typical project values around £5m and opportunities nationwide": "sum £5",
		"with project values typically £25,000 to £250,000":              "sum £25,000 to £250,000",
		// The job's pay, though a bonus is named after it; and what's
		// earned on target, though bonus and commission make it.
		"- Bonus and Commission for an OTE of circa £75,000":           "£75,000",
		"£38,000 Basic Salary + £22,000 Bonus (OTE £60,000)":           "£38,000; £60,000",
		"Salary: £34,255 + Overtime + Bonus":                           "£34,255",
		"£35000 - £40000 per annum (bonus scheme available)":           "£35000 - £40000 per annum",
		"You will attract a salary of £36,723 and a bonus of 3%.":      "£36,723",
		"You will receive £30,000 per annum":                           "£30,000 per annum",
		"Pay rates including shift allowance £16.64 - £19.61 per hour": "£16.64 - £19.61 per hour",
		"A package worth £40,000":                                      "£40,000",
	} {
		if got := sums(line); got != want {
			t.Errorf("%q:\n got %q\nwant %q", line, got, want)
		}
	}
}
