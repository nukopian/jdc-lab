package clean

import "testing"

func TestText(t *testing.T) {
	for in, want := range map[string]string{
		"✏️ Enjoy the flexibility":              "Enjoy the flexibility",
		"📢 Calling All Teachers 📢":              "Calling All Teachers",
		"“Quoted” and ‘single’":                 `"Quoted" and 'single'`,
		"Monday–Friday — 9am–5pm":               "Monday-Friday -- 9am-5pm",
		"a rest—then more":                      "a rest -- then more",
		"‹single› «double» „low“ ‚low‘ ′prime″": `'single' "double" "low" 'low' 'prime"`,
		"non‑breaking‐hyphen ‒figure":           "non-breaking-hyphen -figure",
		"full－width！ ？":                         "full-width! ?",
		"And there’s more…":                     "And there's more...",
		"Pay:\u00a0£30,000\u202fa year":         "Pay: £30,000 a year",
		"zero\u200bwidth\ufeff and \u0002ctl":   "zerowidth and ctl",
		"• point ✔ done ▪ more":                 "point done more",
		"Café Zoë, Señor":                       "Café Zoë, Señor",
		"broken \ufffd text":                    "broken text",
		"\uf0b7 Word's own bullet":              "Word's own bullet",
	} {
		if got := Text(in); got != want {
			t.Errorf("Text(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestLine(t *testing.T) {
	tests := []struct{ in, text, added string }{
		// A leading "*" or "- " is a bullet, and goes; one later stays.
		{"*Servicing, Installation and Maintenance", "Servicing, Installation and Maintenance", ""},
		{"- Full-time teaching position.", "Full-time teaching position.", ""},
		// An item's number or letter stays: it's the ad's text.
		{"1. Full-time teaching position.", "1. Full-time teaching position.", ""},
		{"(b) Two", "(b) Two", ""},
		{"£30,000* (Ts & Cs apply)", "£30,000* (Ts & Cs apply)", ""},
		{"📍 Leeds, West Yorkshire", "Location: Leeds, West Yorkshire", "Location: "},
		{"💷 £30,000 per annum", "Pay: £30,000 per annum", "Pay: "},
		{"💰Competitive salary", "Pay: Competitive salary", "Pay: "},
		{"⏰ Monday to Friday, 8am-5pm", "Hours: Monday to Friday, 8am-5pm", "Hours: "},
		// 📞 is no label: the emoji goes, and the sieve reads the text
		// (roadmap 2026-0027, D3), as "📞 Participate in an on-call rota"
		// is no contact.
		{"📞 Call Vicki on 0113", "Call Vicki on 0113", ""},
		{"📞 Participate in an on-call rota", "Participate in an on-call rota", ""},
		// Every clock face is Hours (D2).
		{"🕐 Monday to Friday, 8am-5pm", "Hours: Monday to Friday, 8am-5pm", "Hours: "},
		{"🕧 37.5 hours per week", "Hours: 37.5 hours per week", "Hours: "},
		// A line with a label symbol and bars is a strapline: no label (D1).
		{"📍 Scunthorpe | 💰 Up to £24 per hour + Bonus | 🕐 Monday to Friday", "Scunthorpe | Up to £24 per hour + Bonus | Monday to Friday", ""},
		{"📧 jobs@example.com", "Email: jobs@example.com", "Email: "},
		// A line with a label of its own keeps it, and takes no other.
		{"📍 Location: Leeds", "Location: Leeds", ""},
		{"💷 Salary - £30,000", "Salary - £30,000", ""},
		// Symbols with no one meaning just go.
		{"📅 Start date: ASAP", "Start date: ASAP", ""},
		{"✅ Long term work", "Long term work", ""},
		// A label symbol later in a line isn't a label.
		{"Based in 📍 Leeds", "Based in Leeds", ""},
		{"📍", "", ""},
		// A line ending as a heading does takes no label: it's a heading.
		{"💰 WHY APPLY?", "WHY APPLY?", ""},
		{"📞 Apply Today!", "Apply Today!", ""},
		{"💷 Benefits:", "Benefits:", ""},
		// A label only for a value it could be: a heading stays one.
		{"💷 What We Offer", "What We Offer", ""},
		{"💷 Salary", "Salary", ""},
		{"💰 Competitive salary + bonus", "Pay: Competitive salary + bonus", "Pay: "},
		{"⏰ Full time, 40 hours", "Hours: Full time, 40 hours", "Hours: "},
		{"⏰ Working with us", "Working with us", ""},
		{"📞 (phone number removed)", "(phone number removed)", ""},
		{"📧 Apply today", "Apply today", ""},
	}
	for _, tt := range tests {
		text, added := Line(tt.in)
		if text != tt.text || added != tt.added {
			t.Errorf("Line(%q) = %q, %q; want %q, %q", tt.in, text, added, tt.text, tt.added)
		}
	}
}

func TestBullet(t *testing.T) {
	for in, want := range map[string]string{
		"*Servicing and maintenance":    "*",
		"* Home based":                  "*",
		"- Full-time teaching position": "-",
		"-5 degrees at night":           "", // a minus, not a bullet
		"£30,000*":                      "",
		"✅ Long term work":              "✅",
		"  ✔️ Weekly pay":               "✔",
		"• A point":                     "•",
		"📢 Calling all teachers 📢":      "", // the same symbol at its end: decoration
		"Plain text":                    "",
		"📍 Leeds":                       "📍",
		"✅":                             "", // nothing after it
		// Numbers and letters mark a list's items in plain text, each
		// standing for its kind, so that "1." and "2." are the same mark
		// (record 2026-0121).
		"1. First thing":    "1.",
		"12) Twelfth thing": "1)",
		"(3) Third thing":   "(1)",
		"a) One":            "a)",
		"(b) Two":           "(a)",
		"c. Three":          "a.",
		"+ Pension":         "+",
		"> Free parking":    ">",
		"– Free parking":    "–",
		"2026. A year":      "", // too many figures for an item's number
		"1.5 days a week":   "", // a figure, not a number
		"Apple. Pie":        "", // a word, not a letter
		"A. N. Other":       "", // capitals and a full stop are initials
	} {
		if got := Bullet(in); got != want {
			t.Errorf("Bullet(%q) = %q, want %q", in, got, want)
		}
	}
}

// Faults found in the wash-up.
func TestWashUp(t *testing.T) {
	for in, want := range map[string]string{
		"don\u00b4t": "don't", // an acute accent used as an apostrophe
		"you`ll":     "you'll",
		"30\u00b0C":  "30\u00b0C", // the degree sign means something
	} {
		if got := Text(in); got != want {
			t.Errorf("Text(%q) = %q, want %q", in, got, want)
		}
	}
	for _, tt := range []struct{ in, text, added string }{
		{"* Hiring now *", "Hiring now", ""}, // decoration, both ends
		{"💷 What we offer in 2025", "What we offer in 2025", ""},
		{"💷 30,000 per annum", "Pay: 30,000 per annum", "Pay: "},
	} {
		if text, added := Line(tt.in); text != tt.text || added != tt.added {
			t.Errorf("Line(%q) = %q, %q; want %q, %q", tt.in, text, added, tt.text, tt.added)
		}
	}
}

func TestLead(t *testing.T) {
	for _, tt := range []struct{ lead, line, wantLead, wantLine string }{
		{"Salary:", "Salary: £30,000", "Salary:", "Salary: £30,000"},
		// The line lost a bullet the lead opened with.
		{"*Please note", "Please note:- We reserve the right", "Please note", "Please note:- We reserve the right"},
		// A lead in marks is in emphasis: both go.
		{"*Recommend a friend*", "Recommend a friend* - Do you know someone?", "Recommend a friend", "Recommend a friend - Do you know someone?"},
	} {
		lead, line := Lead(tt.lead, tt.line)
		if lead != tt.wantLead || line != tt.wantLine {
			t.Errorf("Lead(%q, %q) = %q, %q; want %q, %q", tt.lead, tt.line, lead, line, tt.wantLead, tt.wantLine)
		}
	}
}

// A strapline is a line with a label symbol and bars between its pieces
// (roadmap 2026-0027, D1), wherever the symbol is.
func TestStrapline(t *testing.T) {
	for s, want := range map[string]bool{
		"📍 Scunthorpe | 💰 Up to £24 per hour | 🕐 Monday to Friday": true,
		"Vehicle Technician📍 Cardiff | 💰 Up to £40,000 OTE":        true,
		"📍 Leeds, West Yorkshire":                                  false,
		"Uxbridge | Permanent | Full-time":                         false,
		"✅ Free parking | Pension":                                 false,
	} {
		if got := Strapline(s); got != want {
			t.Errorf("Strapline(%q) = %v, want %v", s, got, want)
		}
	}
}

// A job board's code is a hashtag alone, or one opening with a letter
// and whatever follows it, or an "IND…" code; capitals and figures alone
// ("HS2", "IR35"), words in capitals and a number opening prose ("#1
// rated") aren't.
func TestJobCode(t *testing.T) {
	for s, want := range map[string]bool{
		"INDPSAL": true, "IND-TEACH": true, "#LI-KC1": true, "#BB1": true, "#INDNOTTS": true, "HS2": false, "M25": false,
		"#LI-Hybrid #LI-DNI": true, "#INDPSAL Recruiter: Acme": true, "# Not a code": false,
		"IR35": false, "SUMMARY": false, "REWARDS PACKAGE": false, "Indeed": false, "INDUSTRY": false, "C++": false,
		"INDUSTRIES": false, "#1 rated estate agent in the county": false, "#2 We do what we say": false, "#2003": true, "#1": true,
	} {
		if got := JobCode(s); got != want {
			t.Errorf("JobCode(%q) = %v, want %v", s, got, want)
		}
	}
}
