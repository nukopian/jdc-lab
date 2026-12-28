package facts

import (
	"testing"

	"github.com/nukopian/grammar"

	"github.com/nukopian/jdc-lab/internal/grammars"
)

// TestPaths checks that every path Find reads from a match is one its
// grammar can define: a misspelt capture reads as nothing, as one that
// didn't match does, so it would fail silently. A path "min.num.~" is
// m.Get("min").Get("num").Text().
func TestPaths(t *testing.T) {
	// fact reads ~ and from from every match.
	tests := []struct {
		name  string
		g     *grammar.Grammar
		paths []string
	}{
		{"pay", grammars.Pay, []string{"~", "from", "cur", "cur[0].~", "min", "max", "min.k", "max.k", "upto",
			"period", "period.~", "min.num.~", "max.num.~", "salary.~"}},
		{"hours", grammars.Hours, []string{"~", "from", "num.~", "per.week", "per.day"}},
		{"pattern", grammars.Pattern, []string{"~", "from", "made"}},
		{"schedule", grammars.Schedule, []string{"~", "from", "days", "days.mf", "days.first.~", "days.last.~",
			"times", "times.a.~", "times.b.~", "rota", "rota.~", "week", "week.n.~"}},
		{"postcode", grammars.Postcode, []string{"~", "from"}},
		{"check", grammars.Check, []string{"dbs.~", "dbs.from", "dbs.scheme.pvg", "dbs.scheme.ni", "dbs.lead.~", "dbs.trail.~",
			"clearance.level.~", "clearance.police", "age.years.~"}},
	}
	for _, tt := range tests {
		for _, p := range tt.paths {
			if err := tt.g.CheckPath(p); err != nil {
				t.Errorf("%s: %s: %v", tt.name, p, err)
			}
		}
	}
}
