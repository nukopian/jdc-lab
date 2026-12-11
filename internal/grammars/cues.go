package grammars

import (
	_ "embed"
	"fmt"
	"strings"

	"github.com/nukopian/grammar"
)

// The cues roadmap 2026-0079's sieve reads a line by (see cues.txt):
// whose it is, the recruiter's or the client's, and what a fact in it
// means. Holds says whether a line holds one.
const (
	CueApplying        = "applying"        // a call to apply or to get in touch
	CueNotice          = "notice"          // a notice to applicants
	CuePolicy          = "policy"          // a statement of policy: equal opportunities, diversity
	CueInclusion       = "inclusion"       // an employer's inclusion statement in other words (2026-0085)
	CuePitch           = "pitch"           // the employer's account of itself
	CueSpeaksOfItself  = "speaksOfItself"  // an employer speaking of itself
	CueSpeaks          = "speaks"          // someone speaking, to the reader or for the employer
	CueSought          = "sought"          // who's sought
	CueOffered         = "offered"         // something offered to the reader
	CueFlexibility     = "flexibility"     // a recruiter offering its range of work
	CueCompany         = "company"         // a company's legal address
	CueNotTheJobs      = "notTheJobs"      // hours or a schedule that aren't the job's
	CueLaterPermanent  = "laterPermanent"  // permanence only perhaps offered later
	CueQualified       = "qualified"       // a work pattern's words before "contract", at the text's end
	CueOfTheJob        = "ofTheJob"        // "contract" said of the job
	CueWhoSuits        = "whoSuits"        // a line opening by saying who'd suit
	CueInterested      = "interested"      // a line opening by saying the reader is interested
	CueSafeguarding    = "safeguarding"    // a statement of safeguarding, and its checks
	CueChecks          = "checks"          // a check the candidate must pass (2026-0107)
	CueItIsOrDoes      = "itIsOrDoes"      // what an employer is, does, serves, or where (2026-0106)
	CueEnhancedPay     = "enhancedPay"     // pay above the job's rate
	CueRightToWork     = "rightToWork"     // the right to work needed, or sponsorship not offered
	CueSponsorship     = "sponsorship"     // visa sponsorship, offered unless rightToWork says not
	CueDescribedPay    = "describedPay"    // pay described beyond a figure, as a perk
	CueRecruiterItself = "recruiterItself" // a recruiter saying what it is
	CueJobRef          = "jobRef"          // a job's reference number
	CueQuoteRef        = "quoteRef"        // asking for a reference to be quoted
)

//go:embed cues.txt
var cueRules string

// cues are the cues' grammars, by name.
var cues = compileCues(cueRules)

// Holds reports whether line holds the cue: any of its phrases, as whole
// words in any case, or its patterns. It panics on a cue cues.txt
// doesn't have, as that's a mistake in the code, not the text.
func Holds(cue, line string) bool {
	g, ok := cues[cue]
	if !ok {
		panic("grammars: no cue " + cue)
	}
	return g.Find(line).Defined()
}

// compileCues reads the rules of cues.txt (see its opening) into a
// grammar for each cue: its phrases as a word list, its patterns as a
// pattern list, either matching.
func compileCues(rules string) map[string]*grammar.Grammar {
	phrases := map[string][]string{} // a cue's word rules, as written
	patterns := map[string][]string{}
	var order []string
	seen := map[string]bool{}
	note := func(cue string) {
		if !seen[cue] {
			seen[cue] = true
			order = append(order, cue)
		}
	}
	for _, rule := range logicalLines(rules) {
		if cue, pat, ok := strings.Cut(rule, " ~ "); ok && !strings.Contains(cue, ",") && !strings.Contains(cue, "=>") {
			cue = strings.TrimSpace(cue)
			note(cue)
			patterns[cue] = append(patterns[cue], strings.TrimSpace(pat))
			continue
		}
		_, cue, ok := strings.Cut(rule, "=>")
		if !ok {
			panic(fmt.Sprintf("grammars: cues.txt: %q is neither phrases => cue nor cue ~ pattern", rule))
		}
		cue = strings.TrimSpace(cue)
		note(cue)
		phrases[cue] = append(phrases[cue], rule)
	}
	gs := map[string]*grammar.Grammar{}
	for _, cue := range order {
		var alts []string
		var lists []grammar.Use
		if rs := phrases[cue]; len(rs) > 0 {
			l := grammar.NewWordList(cue+"Phrases", grammar.FoldCase(), grammar.WholeWords(), grammar.MapOnly())
			if err := l.AddRules(strings.Join(rs, "\n")); err != nil {
				panic(fmt.Sprintf("grammars: cues.txt: %s: %v", cue, err))
			}
			alts = append(alts, "@"+cue+"Phrases")
			lists = append(lists, l)
		}
		if ps := patterns[cue]; len(ps) > 0 {
			l, err := grammar.NewPatternList(cue+"Patterns", ps...)
			if err != nil {
				panic(fmt.Sprintf("grammars: cues.txt: %s: %v", cue, err))
			}
			alts = append(alts, "<@"+cue+"Patterns>")
			lists = append(lists, l)
		}
		src := fmt.Sprintf("grammar Cue { token TOP { %s } }", strings.Join(alts, " | "))
		g, err := grammar.Compile(src, lists...)
		if err != nil {
			panic(fmt.Sprintf("grammars: cues.txt: %s: %v", cue, err))
		}
		gs[cue] = g
	}
	return gs
}

// logicalLines returns the rules of a file of them: a line indented
// carries on the rule before it; blank lines and lines opening with #
// are skipped.
func logicalLines(text string) []string {
	var out []string
	for _, l := range strings.Split(text, "\n") {
		t := strings.TrimSpace(l)
		switch {
		case t == "", strings.HasPrefix(t, "#"):
		case l[0] == ' ' || l[0] == '\t':
			if len(out) == 0 {
				panic(fmt.Sprintf("grammars: cues.txt: %q carries on no rule", t))
			}
			out[len(out)-1] += " " + t
		default:
			out = append(out, t)
		}
	}
	return out
}
