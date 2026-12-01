package facts

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/nukopian/grammar"

	"github.com/nukopian/jdc-lab/internal/grammars"
)

// said writes checks as "check level=enhanced; …", to compare.
func said(fs []Fact) string {
	var out []string
	for _, f := range fs {
		s := f.Values["check"]
		for _, k := range slices.Sorted(maps.Keys(f.Values)) {
			if k != "check" {
				s += fmt.Sprintf(" %s=%s", k, f.Values[k])
			}
		}
		out = append(out, s)
	}
	return strings.Join(out, "; ")
}

// Every check, in the ways ads ask for it.
func TestChecks(t *testing.T) {
	for s, want := range map[string]string{
		"An enhanced DBS check is required.":                                    "DBS level=enhanced",
		"You must hold an Enhanced Disclosure and Barring Service certificate.": "DBS level=enhanced",
		"DBS (Basic)":                                         "DBS level=basic",
		"All staff need a valid DBS.":                         "DBS",
		"Membership of the PVG scheme is needed.":             "PVG",
		"You'll need an AccessNI check.":                      "AccessNI",
		"Hold an enhanced child barred list DBS certificate.": "DBS level=enhanced; barred list",
		"You must have the right to live and work in the UK.": "right to work",
		"Candidates must be eligible to work in the UK.":      "right to work",
		"Two satisfactory employment references.":             "references",
		"All offers are subject to reference checks.":         "references",
		"SC clearance is needed for this role.":               "security clearance level=SC",
		"You must be able to obtain UK security clearance.":   "security clearance",
		"BPSS": "security clearance level=BPSS",
		"The offer is subject to police vetting.": "security clearance level=police",
		"You must be over 18 to apply.":           "minimum age min=18",
		"Applicants must be aged 21 or over.":     "minimum age min=21",
		"18+":                                     "minimum age min=18",
		"25 years or over, for insurance, so only older drivers please.":   "minimum age min=25",
		"An overseas police check if you have lived abroad.":               "overseas police",
		"You'll take a drug and alcohol test before you start.":            "drug test",
		"We're unable to offer visa sponsorship for this role.":            "sponsorship offered=no",
		"Must be over the age of 21.":                                      "minimum age min=21",
		"Be 21 or over, as children's homes require it.":                   "minimum age min=21",
		"Enhanced DBS required (paid for by Acme).":                        "DBS level=enhanced",
		"You must complete a DBS, the cost of which is met.":               "DBS",
		"Pass random drug and alcohol screenings.":                         "drug test",
		"We don't hold a sponsorship licence.":                             "sponsorship offered=no",
		"A DBS is desirable, or you must be willing to obtain one.":        "DBS",
		"Sponsorship is unavailable.":                                      "sponsorship offered=no",
		"You have repair experience and have the right to work in the UK.": "right to work",
		"No sponsorship": "sponsorship offered=no",
		"You must have the right to work in the UK and not require sponsorship.":                 "right to work; sponsorship offered=no",
		"Offers are subject to an enhanced DBS, two professional references and a health check.": "DBS level=enhanced; references",
	} {
		if got := said(Checks(s)); got != want {
			t.Errorf("%q: got %q, want %q%s", s, got, want, why(s))
		}
	}
}

// A check that's the job's work, a benefit, knowledge, desirable or only
// perhaps required isn't one the job requires, nor are words like a
// check's that mean something else.
func TestChecksTurnedDown(t *testing.T) {
	for s, want := range map[string]string{
		"Carry out DBS and right to work checks for new starters.":                "",
		"Managing pre-employment screening, including references and DBS checks.": "",
		"Free DBS check for all new starters.":                                    "",
		"We will reimburse the cost of your DBS.":                                 "",
		"A good understanding of right to work legislation.":                      "",
		"SC clearance is desirable but can be arranged.":                          "",
		"No DBS required": "",
		"Registration may involve an enhanced DBS check, depending on the role.":                                          "",
		"An enhanced DBS, and overseas police clearances (if applicable).":                                                "DBS level=enhanced",
		"Our school supports pupils from 5 to 18 years old.":                                                              "",
		"We have over 25 years of experience.":                                                                            "",
		"You will support adults aged 18 and over with their daily lives.":                                                "",
		"You'll support clients through drug testing and recovery.":                                                       "",
		"Manage the team's event sponsorship budget.":                                                                     "",
		"Visa sponsorship is available for this role.":                                                                    "",
		"Please quote the reference number.":                                                                              "",
		"We start on 1 May, and an enhanced DBS check is required.":                                                       "DBS level=enhanced",
		"You'll work 25 hours a week.":                                                                                    "",
		"Safeguarding and DBS Compliance":                                                                                 "",
		"To learn more, click the link: National Security Vetting":                                                        "",
		"Security Clearance:":                                                                                             "",
		"Suitable references and, if requested by Acme, a DBS check.":                                                     "references",
		"Offers depend, on receipt of satisfactory references and if requested by the Company, a satisfactory DBS check.": "references",
		"Our support line is open to you and household members aged 16+.":                                                 "",
		"Disclosure of information is an offence.":                                                                        "",
	} {
		if got := said(Checks(s)); got != want {
			t.Errorf("%q: got %q, want %q%s", s, got, want, why(s))
		}
	}
}

// why names the rules of the Check grammar that match s, for a failure.
func why(s string) string {
	var out []string
	for _, r := range checkRules {
		if m := grammars.Check.Find(s, grammar.Rule(r.rule)); m.Defined() {
			out = append(out, r.rule+" matched "+fmt.Sprintf("%q", m.At("~").Str()))
		}
	}
	return " (" + strings.Join(out, ", ") + ")"
}

// A line skipped for holding no check's word holds no check.
func TestChecksSkipped(t *testing.T) {
	defer func(was bool) { skipLines = was }(skipLines)
	for _, s := range []string{"An enhanced DBS check.", "Enhanced Disclosure & Barring.", "A PVG.", "AccessNI check needed.", "Access NI", "Barred lists.",
		"Right to work in the UK.", "ELIGIBLE TO WORK", "Entitled to work", "Work permit needed", "Permission to work", "Authorised to work in the UK.",
		"Two suitable references", "Reference checks", "Satisfactory referencing", "SC cleared", "DV check", "BPSS", "NPPV3", "Security vetting",
		"Over 18s: must be over 18", "Applicants 18+", "Must be 25yrs", "Aged 21 or over", "A certificate of good conduct", "Overseas police check", "Drug testing", "No sponsorship."} {
		skipLines = false
		want := said(Checks(s))
		skipLines = true
		if got := said(Checks(s)); got != want {
			t.Errorf("%q: skipping lines reads %q, and not skipping %q", s, got, want)
		}
	}
}
