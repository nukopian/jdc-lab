package grammars

import "testing"

func TestCues(t *testing.T) {
	for _, c := range []struct {
		cue, line string
		want      bool
	}{
		{CueApplying, "Apply today with your CV.", true},
		{CueApplying, "Please forward an up to date CV.", true},
		{CueApplying, "Click 'Apply' below.", true},
		{CueApplying, "For more details, please contact Alan.", true},
		{CueApplying, "Applying chemical treatments to timber.", false},
		{CueNotice, "Acme are acting as an Employment Agency in relation to this role.", true},
		{CueNotice, "Thank you!", true},
		{CueNotice, "Thank you for reading about the role and the team.", false}, // not the whole line
		{CuePolicy, "We are an equal opportunities employer.", true},
		{CuePitch, "We have been family-run since 1987.", true},
		{CuePitch, "We were established in 1990.", true},
		{CuePitch, "Maintain the fire safety history log.", true}, // the word alone: the sieve asks for prose speaking of itself too
		{CueSought, "We are looking to appoint a Head Chef.", true},
		{CueOffered, "You'll enjoy 25 days' holiday.", true},
		{CueFlexibility, "We have over 40 years of experience.", true},
		{CueCompany, "Acme Ltd, 1 High Street, RG12 1RT.", true},
		{CueNotTheJobs, "If you have not heard within 48 hours, assume you've been unsuccessful.", true},
		{CueNotTheJobs, "Telephone Manpower between 0800 and 1700.", true},
		{CueNotTheJobs, "Working 40 hours a week.", false},
		{CueLaterPermanent, "There may be an opportunity to move to a permanent contract.", true},
		{CueQualified, "This is a permanent ", true},
		{CueQualified, "This is a fixed term ", true},
		{CueQualified, "This is a ", false},
		{CueOfTheJob, "This is a 6 month contract.", true},
		{CueOfTheJob, "Contract", true},
		{CueOfTheJob, "Support contract renewals.", false},
		{CueWhoSuits, "If you're an experienced welder, apply today.", true},
		{CueWhoSuits, "If you’re an experienced welder, apply today.", true}, // a curly apostrophe
		{CueInterested, "If you're interested, apply today.", true},
		{CueInterested, "If you're an experienced welder, apply today.", false},
		{CueSpeaks, "Are you a welder", true},
		{CueSpeaksOfItself, "The company makes frames.", true},
	} {
		if got := Holds(c.cue, c.line); got != c.want {
			t.Errorf("Holds(%s, %q) = %v, want %v", c.cue, c.line, got, c.want)
		}
	}
}

func TestEveryCueCompiles(t *testing.T) {
	for _, cue := range []string{CueApplying, CueNotice, CuePolicy, CuePitch, CueSpeaksOfItself, CueSpeaks, CueSought, CueOffered,
		CueFlexibility, CueCompany, CueNotTheJobs, CueLaterPermanent, CueQualified, CueOfTheJob, CueWhoSuits, CueInterested} {
		if cues[cue] == nil {
			t.Errorf("no grammar for %s in cues.txt", cue)
		}
	}
	if len(cues) != 16 {
		t.Errorf("%d cues in cues.txt, want the 16 named", len(cues))
	}
}
