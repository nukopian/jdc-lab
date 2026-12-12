package chunk

import (
	"maps"
	"slices"
	"strings"

	"github.com/nukopian/jdc-lab/internal/facts"
	"github.com/nukopian/jdc-lab/internal/headings"
	"github.com/nukopian/jdc-lab/internal/sections"
	"github.com/nukopian/jdc-lab/internal/sentences"
)

// Listed returns the facts an ad's details list, from the facts fs its
// lines' and fields' facts, as the sieve read them line by line: those
// without remote and hybrid, and without pay that another says more of;
// then the facts read from the whole ad, each not listed already: where
// the job is worked, remote or hybrid, weighed across the ad (see
// arrangements); the checks it requires (see checks); and on-target pay
// with no currency sign (see bareTargets). The chunker read these from
// the whole ad (roadmap 2026-0047, 2026-0062, 2026-0066), and the sieve
// took them over in roadmap 2026-0119.
func Listed(ss []sections.Section, fs []facts.Fact) []facts.Fact {
	lines, bare := arrangementless(slices.Clone(fs)), bareTargets(ss)
	all := slices.Concat(lines, bare)
	// Each once by its values, "Full Time" and "full-time" one, after
	// the plainer pay has given way to the fuller.
	out := once(givenWay(lines, all))
	seen := map[string]bool{}
	for _, f := range out {
		seen[FactKey(f)] = true
	}
	for _, f := range slices.Concat(givenWay(bare, all), arrangements(ss), checks(ss)) {
		if k := FactKey(f); !seen[k] {
			seen[k] = true
			out = append(out, f)
		}
	}
	return out
}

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
	return once(placeless(out))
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
	fs = once(placeless(fs))
	// "A DBS check", with no level, is the enhanced one the ad also names.
	return slices.DeleteFunc(fs, func(f facts.Fact) bool {
		return f.Values["level"] == "" && slices.ContainsFunc(fs, func(g facts.Fact) bool {
			return g.Values["check"] == f.Values["check"] && g.Values["level"] != ""
		})
	})
}

// bareTargets returns the on-target pay an ad's sections give with no
// currency sign (see facts.BareOnTarget), not from what's said of the
// employer or of applying.
func bareTargets(ss []sections.Section) []facts.Fact {
	var out []facts.Fact
	for _, s := range ss {
		if aboutTheEmployer(s.Kind) {
			continue
		}
		for _, p := range s.Parts {
			if p.Role == headings.Text || p.Role == headings.Field {
				out = append(out, facts.BareOnTarget(p.Text)...)
			}
		}
	}
	return once(placeless(out))
}

// givenWay returns fs without the pay that others in all say more of: the
// same figure with a basis, or uncapped, "£35,000" beside "£35,000 basic"
// (roadmap 2026-0066).
func givenWay(fs, all []facts.Fact) []facts.Fact {
	return slices.DeleteFunc(fs, func(f facts.Fact) bool {
		return f.Kind == "pay" && slices.ContainsFunc(all, func(g facts.Fact) bool { return saysMore(g, f) })
	})
}

// saysMore reports whether g, pay, says all that f, pay, does, and its
// basis or that it's uncapped besides.
func saysMore(g, f facts.Fact) bool {
	if g.Kind != "pay" || len(g.Values) <= len(f.Values) || f.Values["basis"] == "" && g.Values["basis"] == "" {
		return false
	}
	v := g.Values
	if f.Values["basis"] == "" && f.Values["min"] != "" && f.Values["max"] == "" && v["min"] == "" {
		// A lone figure is the least, but on target the most.
		v = maps.Clone(v)
		v["min"] = v["max"]
		delete(v, "max")
	}
	for k, x := range f.Values {
		if v[k] != x {
			return false
		}
	}
	return v["min"] == f.Values["min"] && v["max"] == f.Values["max"]
}

// once returns fs with each fact listed once, by its kind and values: an
// ad states that the job is full time in more than one place, and writes
// it differently ("Full Time", "full-time"), but the values are the same.
func once(fs []facts.Fact) []facts.Fact {
	seen := map[string]bool{}
	var out []facts.Fact
	for _, f := range fs {
		if k := FactKey(f); !seen[k] {
			seen[k] = true
			out = append(out, f)
		}
	}
	return out
}

// FactKey is a fact's kind and values as one string, each part apart
// from the next by a byte no text holds, so no two differing facts share
// one.
func FactKey(f facts.Fact) string {
	var b strings.Builder
	b.WriteString(f.Kind)
	for _, k := range slices.Sorted(maps.Keys(f.Values)) {
		b.WriteString("\x00" + k + "=" + f.Values[k])
	}
	return b.String()
}
