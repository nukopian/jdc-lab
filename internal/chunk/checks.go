package chunk

import (
	"slices"

	"github.com/nukopian/jdc-lab/internal/facts"
	"github.com/nukopian/jdc-lab/internal/headings"
	"github.com/nukopian/jdc-lab/internal/sections"
	"github.com/nukopian/jdc-lab/internal/sentences"
)

// checks returns the checks an ad's sections say its job requires, each
// once, sentence by sentence (see facts.Checks): from all of its text but
// its headings, boilerplate and what's said of applying too, as half the
// ads that state one state it only there (roadmap 2026-0062). They only
// add to the details: a check's line stays where it is.
func checks(ss []sections.Section) []facts.Fact {
	var fs []facts.Fact
	for _, s := range ss {
		for _, p := range s.Parts {
			if p.Role != headings.Text && p.Role != headings.Field || !facts.CheckedLine(p.Text) {
				continue
			}
			for _, sentence := range sentences.Split(p.Text) {
				fs = append(fs, facts.Checks(sentence)...)
			}
		}
	}
	fs = once(placeless(fs), nil)
	// "A DBS check", with no level, is the enhanced one the ad also names.
	return slices.DeleteFunc(fs, func(f facts.Fact) bool {
		return f.Values["level"] == "" && slices.ContainsFunc(fs, func(g facts.Fact) bool {
			return g.Values["check"] == f.Values["check"] && g.Values["level"] != ""
		})
	})
}
