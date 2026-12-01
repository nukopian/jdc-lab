package facts

import "testing"

// Remote is a job with nothing required on site; hybrid, one with some
// of both, or a promise of home working; a choice of the two is both.
func TestArrangements(t *testing.T) {
	for s, want := range map[string]string{
		// Remote.
		"This is a fully remote role.":                                               "remote",
		"Data Engineer -- Remote":                                                    "remote",
		"You're looking for a remote UK-based role.":                                 "remote",
		"Location: Remote":                                                           "remote",
		"Location: Remote (UK)":                                                      "remote",
		"Remote | 10-month contract":                                                 "remote",
		"Software Engineer | Up to £145,000 | Remote":                                "remote",
		"Fully Remote - Part-time":                                                   "remote",
		"You'll join a remote contract role, supporting a major project.":            "remote",
		"This is a fully remote position with no requirement for office attendance.": "remote",
		"The manager will work from home and supervise 10 families.":                 "remote",
		"Work from home":                                                             "remote",
		"Home-based":                                                                 "remote",
		"A home based position.":                                                     "remote",
		"Fully remote (UK), London office access available if required.":             "remote",
		"Join our homeworking team as a travel advisor, fully remote.":               "remote",
		"Home working with access to regional office.":                               "remote",
		// Hybrid.
		"Hybrid and flexible working":                                               "hybrid",
		"Flexible and agile working (inc WFH)":                                      "hybrid",
		"Laptops for occasional home working":                                       "hybrid",
		"Cross-border remote working opportunities":                                 "hybrid",
		"Location: Onsite/Hybrid in central London":                                 "hybrid",
		"Flexible/remote working":                                                   "hybrid",
		"The role offers flexibility to work from home / remote working.":           "hybrid",
		"Data Engineer -- Hybrid":                                                   "hybrid",
		"Hybrid flexibility":                                                        "hybrid",
		"Monday to Friday, hybrid 50/50":                                            "hybrid",
		"12 Month Contract | London Hybrid":                                         "hybrid",
		"Remote with travel to Europe":                                              "hybrid remote=with visits",
		"Home-based, covering the southern region.":                                 "hybrid remote=with visits",
		"Hybrid working":                                                            "hybrid",
		"Location: Leeds (Hybrid)":                                                  "hybrid",
		"Hybrid - 2 days a week in the office":                                      "hybrid",
		"3 days office / 2 days WFH":                                                "hybrid",
		"2 days' remote per week":                                                   "hybrid",
		"Work from home 3 days per week":                                            "hybrid",
		"This is a predominantly remote role.":                                      "hybrid",
		"A mix of remote and onsite working.":                                       "hybrid",
		"Remote & office working":                                                   "hybrid",
		"You can work from home two days a week.":                                   "hybrid",
		"The role offers flexibility to work from home.":                            "hybrid",
		"Opportunities to work from home.":                                          "hybrid",
		"Mainly working from home, with some meetings.":                             "hybrid",
		"Remote working options":                                                    "hybrid",
		"Location: Remote (once a month in the Kent office)":                        "hybrid remote=with visits",
		"Location: Remote with occasional travel to London":                         "hybrid remote=with visits",
		"Home based with weekly meetings at the Leeds office":                       "hybrid remote=with visits",
		"This position is remote with travel about 20% of the time, a remote role.": "hybrid remote=with visits",
		"A remote role, with visits to customers' sites.":                           "hybrid remote=with visits",
		// A choice.
		"Location: London - Remote / Hybrid": "remote; hybrid choice",
		"Hybrid or remote working":           "remote; hybrid choice",
	} {
		if got := arranged(s); got != want {
			t.Errorf("%q: got %q, want %q", s, got, want)
		}
	}
}

// Other senses, and what the job isn't, are no arrangement.
func TestArrangementsTurnedDown(t *testing.T) {
	for _, s := range []string{
		"This is NOT a hybrid or remote role.",
		"Fully on site role (no hybrid or remote working).",
		"An office-based role with no remote working opportunities.",
		"This role is not suitable for remote or hybrid working.",
		"This isn't a fully remote or home-based position.",
		"You'll provide remote support to customers.",
		"Fast remote access to a GP for you and your family.",
		"Own transport is essential, due to the remote location of the site.",
		"Experience of remote monitoring and diagnostics.",
		"Radio remote and pendant controls.",
		"Configure and install remote signalling devices.",
		"Servicing hybrid and electric vehicles.",
		"Hybrid cloud infrastructure and Azure.",
		"You'll work 5 days a week in the office.",
		"Home-based care for older people.",
		"Deliver care to people in their own homes.",
		"Help with working from home equipment for customers.",
		"We welcome you to our home.",
		"There is no option for hybrid working, remote working, or working from home.",
		"If you're seeking a hybrid or remote position, this role will not be suitable.",
		"Payroll for home-based staff.",
		"Hybrid/remote working is not currently available.",
		"Products supported by remote and on-site monitoring.",
		"Working from home will not be considered.",
		"Experience in a home-based nursing role.",
		"Whether it's the school run, working remotely, or study, we'll support you.",
	} {
		if got := arranged(s); got != "" {
			t.Errorf("%q: got %q, want none", s, got)
		}
	}
}

func arranged(s string) string {
	out := ""
	for _, f := range Arrangements(s) {
		if out != "" {
			out += "; "
		}
		out += f.Values["value"]
		if v := f.Values["remote"]; v != "" {
			out += " remote=" + v
		}
		if f.Values["value"] == "hybrid" && f.Choice {
			out += " choice"
		}
	}
	return out
}
