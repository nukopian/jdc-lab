package facts

import (
	"maps"
	"slices"
	"strings"
	"testing"
)

// bases shows a line's pay facts by their figures and what's said of them:
// "base 30000-35000; on target -60000 uncapped".
func bases(line string) string {
	var out []string
	for _, f := range Find(line) {
		if f.Kind != "pay" {
			continue
		}
		v := f.Values
		s := v["min"] + "-" + v["max"]
		if v["basis"] != "" {
			s = v["basis"] + " " + s
		}
		if v["uncapped"] != "" {
			s += " uncapped"
		}
		out = append(out, s)
	}
	return strings.Join(out, "; ")
}

// Pay says whether it's the base or what can be earned on target, by the
// words beside its figure (roadmap 2026-0066).
func TestPayBasis(t *testing.T) {
	tests := []struct {
		name  string
		lines map[string]string
	}{
		{"named", map[string]string{
			"£35,000 basic":                                                 "base 35000-",
			"£30k - £35k base salary":                                       "base 30000-35000",
			"Basic Salary: £46,000":                                         "base 46000-",
			"Base salary up to £25,000":                                     "base -25000",
			"£45,000+ basic salary":                                         "base 45000-",
			"Base salary: approx. £53,900 per annum":                        "base 53900-",
			"The basic salary will range between £37,500 - £45,000":         "base 37500-45000",
			"You will receive a basic salary of £35,000":                    "base 35000-",
			"Total OTE c.£100,000":                                          "on target -100000",
			"Realistic first-year earnings of £70k - £80k":                  "on target 70000-80000",
			"£27,000 to £32,000 average annual earnings":                    "on target 27000-32000",
			"£60,000 (£30,000 Basic + £30,000 Top-up)":                      "on target -60000; base 30000-; 30000-",
			"£17.93 per hour (£16.00 basic + £2.00 holiday pay)":            "17.93-; base 16-; 2-",
			"£52,000 (basic salary plus shift allowance)":                   "base 52000-",
			"£38,000 per annum basic salary":                                "base 38000-",
			"OTE: £42,000 - £56,500":                                        "on target 42000-56500",
			"£60,000 - £70,000 OTE":                                         "on target 60000-70000",
			"On-target earnings up to £40,910":                              "on target -40910",
			"with the potential to earn up to £64,120":                      "on target -64120",
			"Total earnings: £50,000":                                       "on target -50000",
			"Realistic earning potential of £45k":                           "on target -45000",
			"£55,000 OTE.":                                                  "on target -55000",
			"£40k including bonus":                                          "on target -40000",
			"£50,000 (this includes basic salary, overtime and commission)": "on target -50000",
		}},
		{"each figure by its own words", map[string]string{
			"£15 - £17 OTE £40,000":                                                  "base 15-17; on target -40000",
			"£35,000 basic £60,000 OTE":                                              "base 35000-; on target -60000",
			"£35,000 basic, £60,000 OTE":                                             "base 35000-; on target -60000",
			"Basic £35,000, OTE £60,000":                                             "base 35000-; on target -60000",
			"£33k base + uncapped commission (£50K - £60K OTE)":                      "base 33000-; on target 50000-60000 uncapped",
			"Base salary of £40,170, with on-target earnings of up to £52,000":       "base 40170-; on target -52000",
			"£35,000 and £45,000 basic":                                              "base 35000-; base 45000-",
			"OTE £90,000 in year 1, year 2 £100,000+":                                "on target -90000; on target 100000-",
			"£27,000 basic salary, £2,500 car allowance, £55,000 on target earnings": "base 27000-; 2500-; on target -55000",
			"£40,000 OTE - £27,500 basic plus bonus":                                 "on target -40000; base 27500-",
			"£40,170 OTE: in excess of £52,000":                                      "base 40170-; on target 52000-",
			"Basic salary £25k OTE 35k":                                              "base 25000-",
			"£80k OTE (last year's best: £250,000)":                                  "on target -80000; 250000-",
			"Earning £45,000 - £55,000, OTE £70,000":                                 "base 45000-55000; on target -70000",
			"Base salary to £28,000 and a generous commission of £40,000":            "base 28000-; 40000-",
		}},
		{"a plain figure beside an on-target one is base", map[string]string{
			"£39,700 pa (OTE £50k)":                             "base 39700-; on target -50000",
			"£45,000 - £50,000 (OTE ~ £70,000)":                 "base 45000-50000; on target -70000",
			"Between £40,000 and £41,000 and an OTE of £53,000": "base 40000-; base 41000-; on target -53000",
			"£33,000 - £35,000 (OTE £50,000+) + Training":       "base 33000-35000; on target 50000-",
			"£35,000 - £40,000 (OTE 50,000) + Progression":      "base 35000-40000",
			"£30,000 + OTE":                                          "base 30000-",
			"Joining bonus of £1,000. OTE £50,000":                   "1000-; on target -50000",
			"£500 retention allowance, OTE £50,000":                  "500-; on target -50000",
			"We have a £30,000 role. Others have an OTE of £60,000.": "30000-; on target -60000",
		}},
		{"a lone figure on target is the most, unless it's a floor", map[string]string{
			"OTE £60,000":                    "on target -60000",
			"OTE £60,000+":                   "on target 60000-",
			"OTE £60,000 + car":              "on target -60000",
			"OTE in excess of £60,000":       "on target 60000-",
			"OTE over £60,000 per annum":     "on target 60000-",
			"Earning potential from £60,000": "on target 60000-",
			"OTE £39,500 & over":             "on target 39500-",
			"£60,000+ OTE":                   "on target 60000-",
		}},
		{"uncapped", map[string]string{
			"Uncapped commission, OTE £60,000": "on target -60000 uncapped",
			"£30,000 basic + uncapped bonus":   "base 30000-",
		}},
		{"nothing said", map[string]string{
			"£30,000 per annum":                                        "30000-",
			"£40,000 + commission":                                     "40000-",
			"£40,000 plus bonus":                                       "40000-",
			"Earn up to £16 per hour":                                  "-16",
			"Earn up to £5,000 extra a year in overtime":               "-5000",
			"Bonus scheme: earn £12k - £15k on top of your base":       "12000-15000",
			"Earning £400+ per month in bonuses":                       "400-",
			"Earn £44,000 per year + overtime":                         "44000-",
			"£15 - £16 per hour (including production bonus)":          "15-16",
			"Uncapped: you can earn up to 10k a month commission":      "-10000",
			"Bonus: our top performer earns £250,000 per annum":        "250000-",
			"OTE of £40K and the best exceeding £100k":                 "on target -40000; 100000-",
			"Increase your earning potential by an additional £10,000": "10000-",
			"An OTE of £3,600 - £5,800 as an individual bonus":         "3600-5800",
			"Refer a friend and earn up to £750":                       "-750",
			"Based in Leeds, £30,000":                                  "30000-",
			"Home-based role, £30,000":                                 "30000-",
			"You'll have basic IT skills. The salary is £30,000":       "30000-",
			"Experience of a £2m project budget":                       "2-",
		}},
	}
	for _, tt := range tests {
		for _, line := range slices.Sorted(maps.Keys(tt.lines)) {
			if got := bases(line); got != tt.lines[line] {
				t.Errorf("%s: %q: %q, want %q", tt.name, line, got, tt.lines[line])
			}
		}
	}
}

// An on-target figure with no currency sign is read apart, as it's no pay
// without its words.
func TestBareOnTarget(t *testing.T) {
	for line, want := range map[string]string{
		"£35,000 - £40,000 (OTE 50,000)":         "-50000",
		"£40,000 + up to 10% (OTE circa 44,000)": "-44000",
		"up to £43,000 basic (OTE 52k+)":         "52000-",
		"Up to £36,000 Base, 40K OTE":            "-40000",
		"45K+ OTE":                               "45000-",
		"Uncapped, OTE 35K-45K":                  "35000-45000 uncapped",
		"OTE £50,000":                            "",
		"£50,000 OTE":                            "",
		"£45,000 - £50,000 OTE":                  "",
		"Performance bonus (OTE up to 11%)":      "",
		"Hit 50k on target accounts":             "",
		"OTE in year 2026":                       "",
	} {
		var got []string
		for _, f := range BareOnTarget(line) {
			s := f.Values["min"] + "-" + f.Values["max"]
			if f.Values["uncapped"] != "" {
				s += " uncapped"
			}
			if f.Kind != "pay" || f.Values["basis"] != "on target" {
				t.Errorf("%q: a fact of %s, %s", line, f.Kind, f.Values["basis"])
			}
			got = append(got, s)
		}
		if s := strings.Join(got, "; "); s != want {
			t.Errorf("%q: %q, want %q", line, s, want)
		}
	}
}

// Found in the wash-up, by fuzzing: a line that isn't valid UTF-8 made
// payBasis slice past its end. Cleaned text is always valid, but Find
// mustn't panic on any line.
func TestPayBasisInvalidUTF8(t *testing.T) {
	for _, line := range []string{
		"£35,000 basic, OTE \u0099\x89\xf8\xa2ؒ\xa3$000000",
		"\xff\xfe OTE £40,000",
		"£30k basic \xc3 OTE £40k",
	} {
		Find(line)
		BareOnTarget(line)
	}
}
