package chunk

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/nukopian/jdc-lab/internal/facts"
	"github.com/nukopian/jdc-lab/internal/sections"
	"go.yaml.in/yaml/v3"
)

// YAML writes an ad's chunks as YAML that reads back as written, a
// chunk's text a block of its lines, whatever the text holds.
func TestYAML(t *testing.T) {
	tricky := []string{
		"📢 Calling all teachers 📢\nnext line", "✏️ Pencils", "a: b", "# not a comment", "yes", "42",
		"it's \"quoted\"", " leading space\nsecond", "control\x02character", "trailing ", "-", "",
		"Pay: £130 - £170 per day", "tab\tin it",
	}
	a := Ad{ID: "225682916", Title: "Part-Time Teacher: Supply", Tokens: 525, Embedded: 143, Unclassified: 60}
	for i, s := range tricky {
		a.Chunks = append(a.Chunks, Chunk{
			Kind: sections.Summary, Heading: s, PlacedBy: s, Use: Embed, Text: s, Tokens: i,
			Fields: []Field{{Label: "pay", Value: s}},
			Facts:  []facts.Fact{{Kind: "pay", Text: s, Values: map[string]string{"min": "50000", "period": "year", "note": s}}},
		})
	}
	var b strings.Builder
	if err := a.WriteYAML(&b); err != nil {
		t.Fatal(err)
	}
	var back Ad
	if err := yaml.Unmarshal([]byte(b.String()), &back); err != nil {
		t.Fatalf("not YAML: %v\n%s", err, b.String())
	}
	if !reflect.DeepEqual(a, back) {
		t.Errorf("read back differs.\nwrote:\n%s\ngot %+v", b.String(), back)
	}
	for _, want := range []string{
		"id: '225682916'\n", "tokens: 525\nembedded_tokens: 143\nunclassified_tokens: 60\nchunks:\n",
		"    text: |-\n      📢 Calling all teachers 📢\n      next line\n", "    use: embed\n",
	} {
		if !strings.Contains(b.String(), want) {
			t.Errorf("the YAML lacks %q; it was:\n%s", want, b.String())
		}
	}
}

// An ad's totals: all its tokens, those embedded, and those unclassified.
func TestTotals(t *testing.T) {
	cs := []Chunk{{Use: Embed, Tokens: 10}, {Kind: Boilerplate, Use: LeaveOut, Tokens: 9, Unmapped: 4}, {Use: LeaveOut, Tokens: 6}, {Use: Embed, Tokens: 1}}
	a := Totalled(Ad{Chunks: cs}, 30)
	if a.Tokens != 30 || a.Embedded != 11 || a.Unclassified != 4 {
		t.Errorf("got %d, %d, %d; want 30, 11, 4", a.Tokens, a.Embedded, a.Unclassified)
	}
}

// Lines of facts leave the chunks they're in for a details chunk of
// facts, each with its values; a details chunk keeps its lines, and
// gains their facts.
// Sentences, and lines with a work pattern in them among other words,
// aren't lines of facts.
func TestFactLine(t *testing.T) {
	for line, want := range map[string]bool{
		"40hrs pw":                                               true,
		"Bromsgrove | Full-time | Permanent":                     true,
		"- Hybrid working":                                       true,
		"Mon - Fri 8:30am till 5:30pm":                           true,
		"Monday - Friday, 9:00am - 5:00pm.":                      true,
		"Contract administration and commercial risk management": false,
		"You'll work 40 hours per week on a shift pattern, including sleep-ins.":   false,
		"is hiring temporary School Cleaning Staff for schools in Chester. If you": false,
		"Canteen on site": false,
	} {
		if got := FactLine(line, facts.Find(line)); got != want {
			t.Errorf("FactLine(%q) = %t, want %t", line, got, want)
		}
	}
}

// Lines of a summary, and a role's list items, that say by their opening
// what they are go to a chunk of that kind; a role's prose stays.
// Faults found in the wash-up: a work pattern with a word or two after
// it is no line of facts, unless the line is laid out as a list of them.
func TestFactLineWashUp(t *testing.T) {
	for line, want := range map[string]bool{
		"Contract administration": false,
		"Remote team":             false,
		"Temporary staff":         false,
		"Leeds | Permanent":       true,
		"Permanent":               true,
	} {
		if got := FactLine(line, facts.Find(line)); got != want {
			t.Errorf("FactLine(%q) = %t, want %t", line, got, want)
		}
	}
	// A block of text that starts with a line break keeps its first line.
	if got := block("\n x\ny", "      "); !strings.Contains(got, "x") {
		t.Errorf("block lost text: %q", got)
	}
}

// A permanent job that's only offered, later or perhaps, isn't the job's
// work pattern (WithoutOffered); and a sentence naming two kinds of
// contract or more is an agency's range, not one job's terms
// (ContractKinds), as the sieve reads them.
func TestPermanentOnlyOffered(t *testing.T) {
	for s, want := range map[string][]string{
		"In some cases, the option to make this role permanent may become available.":       nil,
		"There may be an opportunity for the position to become permanent in time.":         nil,
		"Long-term work, with the opportunity to go permanent after 16 weeks.":              nil,
		"Potential for a permanent position for the right candidate.":                       nil,
		"The work can lead to longer-term and permanent positions.":                         nil,
		"This is a temporary role with the possibility of becoming permanent.":              {"temporary"},
		"This is a permanent position, based in our head office in the centre of town.":     {"permanent"},
		"Enjoy a permanent role with the potential to earn more through overtime.":          {"permanent"},
		"A fantastic opportunity to join our team on a permanent basis.":                    {"permanent"},
		"We place staff in temporary, contract and permanent roles across the region.":      nil,
		"We recruit for temporary and permanent jobs, with the potential to become a lead.": nil,
	} {
		fs := WithoutOffered(s, facts.Find(s))
		if ContractKinds(fs) >= 2 {
			fs = nil // an agency's range
		}
		var got []string
		for _, f := range fs {
			if f.Kind == "pattern" {
				got = append(got, f.Values["value"])
			}
		}
		if !slices.Equal(got, want) {
			t.Errorf("%q: patterns %q, want %q", s, got, want)
		}
	}
}
