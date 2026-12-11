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
		{CueInclusion, "We want everyone to feel welcome, valued, and supported.", true},
		{CueInclusion, "We are committed to providing equality of opportunity for all.", true},
		{CueInclusion, "A diverse range of infrastructure projects.", false},
		{CueInclusion, "You will deliver projects valued at £4m-£6m.", false},
		{CueInclusion, "You will help children feel safe, valued and understood.", false},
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
		{CueInterested, "If you are considering your next teaching role, get in touch.", true},
		{CueInterested, "If you'd like to know more, call us.", true},
		{CueNotice, "If you require reasonable adjustments at any stage, please let us know.", true},
		{CueApplying, "When registering to this job board you will be redirected to the online application form.", true},
		{CueSpeaks, "Are you a welder", true},
		{CueSpeaksOfItself, "The company makes frames.", true},
		{CueSafeguarding, "The school is committed to safeguarding and promoting the welfare of children.", true},
		{CueSafeguarding, "All appointments are subject to an enhanced DBS check.", true},
		{CueSafeguarding, "We are an equal opportunities employer.", false},
		{CuePolicy, "The school is committed to safeguarding and promoting the welfare of children.", false}, // a requirement now (D15)
		{CueEnhancedPay, "Premium overtime rates at an additional £1 per hour", true},
		{CueEnhancedPay, "Enhanced evening and weekend pay at an additional 50p per hour", true},
		{CueEnhancedPay, "£13.45 per hour", false},
		{CueDescribedPay, "£45,000 - £50,000 basic + commission, Company car or car allowance, 2x Death in Service", true},
		{CueDescribedPay, "£750 annual tool allowance added to your salary.", true},
		{CueDescribedPay, "OTE Circa £90,000", true},
		{CueDescribedPay, "£28,000 - £30,000 + Company Benefits + Progression + Training", true},
		{CueDescribedPay, "£17.38 per hour including holiday pay", false},
		{CueDescribedPay, "Salary £28,000 - £35,000 dependent on experience.", false},
		{CueDescribedPay, "£15.45 per hour | 30-35 days holiday (pro rata)", true},
		{CueDescribedPay, "Weekday Lates OT £25.32", true},
		{CueJobRef, "JOB REF - 5464 - (url removed)", true},
		{CueJobRef, "Vacancy Reference: 62471 AB", true},
		{CueJobRef, "Job ID: 36982", true},
		{CueJobRef, "Manage the job costing and referencing", false},
		{CueQuoteRef, "please contact Sam at Example Skills UK, quoting job reference number 54183.", true},
		{CueRecruiterItself, "Acme Sourcing is a specialist recruiter for Engineering, IT, and Science roles ranging from mid to senior-level positions.", true},
		{CueRecruiterItself, "We're an award-winning recruitment agency covering the South West.", true},
		{CueRecruiterItself, "Experience in a recruitment agency is essential.", false},
		{CueRecruiterItself, "You will be a specialist recruiter within our IT team.", false},
		{CueDescribedPay, "£100 joining fee when you register and start work", true},
		{CueRightToWork, "NOTE: Only candidates with permanent, unrestricted UK working rights will be considered, as visa sponsorship is not offered for this position.", true},
		{CueRightToWork, "Right to work in the UK", true},
		{CueChecks, "Successful applicants will be required to undergo drug and alcohol testing.", true},
		{CueChecks, "The College is exempt from the Rehabilitation of Offenders Act 1974.", true},
		{CueChecks, "We are an equal opportunities employer.", false},
		{CueItIsOrDoes, "Our school supports pupils with SEMH needs.", true},
		{CueItIsOrDoes, "Acme is a manufacturer of vascular access products.", true},
		{CueItIsOrDoes, "We want to build a better future for all.", false},
		{CueRightToWork, "Hold Right to Work in the UK", true},
		{CueRightToWork, "All applicants must have the legal right to work in the UK.", true},
		{CueRightToWork, "We are unable to offer any kind of visa sponsorship for this role.", true},
		{CueRightToWork, "We can't offer sponsorship.", true},
		{CueRightToWork, "Visa sponsorship: not available", true},
		{CueRightToWork, "Please be aware that we will only accept applications from candidates that have a valid work permit to work in the UK.", true},
		{CueRightToWork, "Run compliance reporting and reminders (right to work, document renewals, security checks)", false}, // a duty
		{CueRightToWork, "Visa sponsorship is available for the right candidate.", false},
		{CueRightToWork, "Excellent staff development including professional qualification sponsorship", false},
		{CueSponsorship, "Visa sponsorship is available for the right candidate.", true},
		{CueSponsorship, "Excellent staff development including professional qualification sponsorship", false},
		{CueRightToWork, "Visa Sponsorship Available: No", true},
		{CueSponsorship, "We can consider visa sponsorship for the right candidate.", true},
		{CueSponsorship, "The employer will sponsor the clearance process.", false},
		{CueRightToWork, "Ability to meet the requirements for UK visa sponsorship.", true},
		{CueSponsorship, "Any website or individual requesting money for a Certificate of Sponsorship (CoS) is a fraud.", false},
		{CueSponsorship, "Ability to meet the requirements for UK visa sponsorship.", false},
	} {
		if got := Holds(c.cue, c.line); got != c.want {
			t.Errorf("Holds(%s, %q) = %v, want %v", c.cue, c.line, got, c.want)
		}
	}
}

func TestEveryCueCompiles(t *testing.T) {
	for _, cue := range []string{CueApplying, CueNotice, CuePolicy, CueInclusion, CuePitch, CueSpeaksOfItself, CueSpeaks, CueSought, CueOffered,
		CueFlexibility, CueCompany, CueNotTheJobs, CueLaterPermanent, CueQualified, CueOfTheJob, CueWhoSuits, CueInterested,
		CueSafeguarding, CueChecks, CueItIsOrDoes, CueEnhancedPay, CueRightToWork, CueSponsorship, CueDescribedPay, CueRecruiterItself, CueJobRef, CueQuoteRef} {
		if cues[cue] == nil {
			t.Errorf("no grammar for %s in cues.txt", cue)
		}
	}
	if len(cues) != 27 {
		t.Errorf("%d cues in cues.txt, want the 27 named", len(cues))
	}
}
