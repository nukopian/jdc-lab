package chunk

import (
	"maps"
	"slices"

	"github.com/nukopian/jdc-lab/internal/facts"
	"github.com/nukopian/jdc-lab/internal/headings"
	"github.com/nukopian/jdc-lab/internal/sections"
)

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
	return once(placeless(out), nil)
}
