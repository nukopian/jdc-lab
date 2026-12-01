package chunk

import (
	"slices"

	"github.com/nukopian/jdc-lab/internal/facts"
	"github.com/nukopian/jdc-lab/internal/headings"
	"github.com/nukopian/jdc-lab/internal/sections"
	"github.com/nukopian/jdc-lab/internal/sentences"
)

// arrangements returns where an ad's sections say its job is worked,
// remote, hybrid or both, read sentence by sentence (see
// facts.Arrangements), in place of the words facts.Find reads (roadmap
// 2026-0047): not from what's said of the employer or of applying.
//
// Remote is with nothing required on site, so a sentence that makes the
// job hybrid, by days or the word, takes away remote said elsewhere,
// unless what it says is a choice of the two; one that needs its worker
// somewhere, by travel, visits or a site, makes it hybrid, remote but for
// that; and one that says it isn't remote takes it away. A promise of
// some home working counts only where nothing else is said.
func arrangements(ss []sections.Section) []facts.Fact {
	var remote, choice, hybrid, visits, promises []facts.Fact
	firm := false    // whether a sentence makes the job hybrid
	refused := false // or says it isn't remote
	eachSentence(ss, facts.MayArrange, func(sentence string) bool {
		refused = refused || facts.NotRemote(sentence)
		for _, a := range facts.Arrangements(sentence) {
			switch {
			case a.Promise:
				promises = append(promises, a.Fact)
			case a.Values["remote"] != "":
				visits = append(visits, a.Fact)
			case a.Values["value"] == "remote" && a.Choice:
				choice = append(choice, a.Fact)
			case a.Values["value"] == "remote":
				remote = append(remote, a.Fact)
			default:
				hybrid = append(hybrid, a.Fact)
				firm = firm || !a.Choice
			}
		}
		return true
	})
	if refused || firm {
		remote, choice = nil, nil
	}
	if refused && len(hybrid) == 0 {
		visits = nil
	}
	if len(remote) > 0 {
		onSite, days := len(visits) > 0, false
		eachSentence(ss, nil, func(sentence string) bool {
			needed, d := facts.OnSite(sentence)
			onSite, days = onSite || needed, d
			return !d
		})
		if onSite {
			for _, f := range remote {
				f.Values = map[string]string{"value": "hybrid", "remote": "with visits"}
				if days {
					f.Values = map[string]string{"value": "hybrid"}
					hybrid = append(hybrid, f)
				} else {
					visits = append(visits, f)
				}
			}
			remote = nil
		}
	}
	if len(hybrid) == 0 {
		hybrid = visits // only then is it remote but for visits
	}
	out := slices.Concat(hybrid, remote, choice)
	if len(out) == 0 && !refused {
		out = promises
	}
	return once(placeless(out), nil)
}

// eachSentence calls f with each sentence of an ad's sections, those of
// the lines may takes, if it's given, until f returns false: not of what's
// said of the employer or of applying, nor of the benefits, where travel
// is a perk, unless may picks the line.
func eachSentence(ss []sections.Section, may func(string) bool, f func(string) bool) {
	for _, s := range ss {
		if aboutTheEmployer(s.Kind) || may == nil && s.Kind == sections.Benefits {
			continue
		}
		for _, p := range s.Parts {
			if p.Role != headings.Text && p.Role != headings.Field || may != nil && !may(p.Text) {
				continue
			}
			for _, sentence := range sentences.Split(p.Text) {
				if !f(sentence) {
					return
				}
			}
		}
	}
}

// arrangementless returns fs, as facts.Find reads a line, without remote
// and hybrid, which arrangements reads.
func arrangementless(fs []facts.Fact) []facts.Fact {
	return slices.DeleteFunc(fs, func(f facts.Fact) bool {
		return f.Kind == "pattern" && (f.Values["value"] == "remote" || f.Values["value"] == "hybrid")
	})
}
