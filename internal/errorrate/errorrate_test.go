package errorrate

import (
	"math"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"

	"github.com/nukopian/jdc-lab/internal/chunk"
	"github.com/nukopian/jdc-lab/internal/facts"
	"github.com/nukopian/jdc-lab/internal/judgepage"
)

func seeded() *rand.Rand { return rand.New(rand.NewPCG(1, 1)) }

func TestDrawTakesEachItemOnce(t *testing.T) {
	items := []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}
	got := Draw(items, 6, seeded())
	if len(got) != 6 {
		t.Fatalf("drew %d, want 6", len(got))
	}
	seen := map[int]bool{}
	for _, v := range got {
		if seen[v] {
			t.Errorf("drew %d twice", v)
		}
		seen[v] = true
	}
	if !slices.Equal(Draw(items, 6, seeded()), got) {
		t.Error("the same seed drew differently")
	}
	if len(Draw(items, 50, seeded())) != 10 {
		t.Error("drew more than there are")
	}
	if !slices.Equal(items, []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}) {
		t.Error("Draw changed the items")
	}
}

func TestDrawIsUniform(t *testing.T) {
	// Each of 10 items is drawn 3 times in 10 on average; over 20,000
	// draws of 3, each count is near 6,000.
	r := seeded()
	counts := make([]int, 10)
	for range 20000 {
		for _, v := range Draw([]int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}, 3, r) {
			counts[v]++
		}
	}
	for v, c := range counts {
		if c < 5700 || c > 6300 {
			t.Errorf("item %d drawn %d times, want about 6,000", v, c)
		}
	}
}

func TestDrawLinesTakesEachPoolAndLeavesTheDetails(t *testing.T) {
	var lines []Line
	for _, k := range []string{"role", "summary", "benefits", "boilerplate", "title again", "details"} {
		for i := range 5 {
			lines = append(lines, Line{ID: k + string(rune('a'+i)), Kind: k})
		}
	}
	got := DrawLines(lines, 4, seeded())
	pools := map[string]int{}
	for _, d := range got {
		if d.Kind == "details" {
			t.Errorf("drew a details line, %s", d.ID)
		}
		if d.Pool != PoolOf(d.Kind) {
			t.Errorf("%s in pool %q, its kind's is %q", d.ID, d.Pool, PoolOf(d.Kind))
		}
		pools[d.Pool]++
	}
	if pools[Embedded] != 4 || pools[LeftOut] != 4 {
		t.Errorf("pools %v, want 4 of each", pools)
	}
	// Mixed, not all of one pool and then the other.
	first := got[0].Pool
	if !slices.ContainsFunc(got[:4], func(d Drawn) bool { return d.Pool != first }) {
		t.Errorf("the first four are all %s: the pools aren't mixed", first)
	}
}

func TestFactsOfNumbersEachAdsFactsAndFindsItsLine(t *testing.T) {
	pay := facts.Fact{Kind: "pay", Text: "£28,000", Values: map[string]string{"min": "28000", "period": "year"}}
	hours := facts.Fact{Kind: "hours", Text: "37.5 hours", Values: map[string]string{"per_week": "37.5"}}
	ads := []chunk.Ad{
		{ID: "1", Title: "Chef", Chunks: []chunk.Chunk{{Kind: "details", Facts: []facts.Fact{pay, hours}}}},
		{ID: "2", Title: "Cook", Chunks: []chunk.Chunk{{Kind: "details", Facts: []facts.Fact{hours}}}},
	}
	lines := []Line{{Ad: "1", Text: "Salary: £28,000 a year"}, {Ad: "1", Text: "37.5 hours a week"}}
	got := FactsOf(ads, lines)
	want := []struct{ id, line string }{{"1:f1", "Salary: £28,000 a year"}, {"1:f2", "37.5 hours a week"}, {"2:f1", ""}}
	if len(got) != len(want) {
		t.Fatalf("%d facts, want %d", len(got), len(want))
	}
	for i, w := range want {
		if got[i].ID != w.id || got[i].Line != w.line {
			t.Errorf("fact %d: %s in %q, want %s in %q", i, got[i].ID, got[i].Line, w.id, w.line)
		}
	}
}

func TestFactsOfFindsAFieldsFact(t *testing.T) {
	pay := facts.Fact{Kind: "pay", Text: "£33,155.89", Values: map[string]string{"min": "33155.89"}}
	ads := []chunk.Ad{{ID: "1", Chunks: []chunk.Chunk{{
		Kind:   "details",
		Fields: []chunk.Field{{Label: "hours", Value: "44 per week"}, {Label: "salary", Value: "£33,155.89 basic salary per year"}},
		Facts:  []facts.Fact{pay},
	}}}}
	got := FactsOf(ads, nil)
	if len(got) != 1 || got[0].Line != "salary: £33,155.89 basic salary per year" {
		t.Errorf("FactsOf = %+v, want the salary field as its line", got)
	}
}

func TestValuesInTheirNamesOrder(t *testing.T) {
	f := facts.Fact{Values: map[string]string{"period": "year", "min": "28000", "ote": ""}}
	if got, want := Values(f), "min 28000, ote, period year"; got != want {
		t.Errorf("Values = %q, want %q", got, want)
	}
}

func TestFactPageLineShowsWhatWasRead(t *testing.T) {
	f := Fact{ID: "1:f1", Title: "Chef", Line: "Salary: £28,000", Fact: facts.Fact{Kind: "pay", Text: "£28,000", Values: map[string]string{"min": "28000"}}}
	p := f.PageLine()
	if p.Heading != "pay" || p.Text != `"£28,000" read as min 28000` || p.Context != "Salary: £28,000" {
		t.Errorf("PageLine = %+v", p)
	}
}

func TestHeadedIsWhatAKnownHeadingPlacedInTheEmbedded(t *testing.T) {
	for _, c := range []struct {
		l    Line
		want bool
	}{
		{Line{Kind: "benefits", By: "its heading"}, true},
		{Line{Kind: "role", By: "pay, work pattern, its heading"}, true},
		{Line{Kind: "role", By: "its heading, which heads the role"}, true},
		{Line{Kind: "benefits", By: "its heading", Item: true}, true},       // a list's item too
		{Line{Kind: "boilerplate", By: "its heading"}, false},               // left out
		{Line{Kind: "role", By: "its heading, then its wording"}, false},    // its wording placed it
		{Line{Kind: "summary", By: "a learned heading (2026-0081)"}, false}, // learned from the classifier
		{Line{Kind: "summary", By: "the classifier (2026-0040)"}, false},    // seen already
		{Line{Kind: "benefits", By: "pay, a line of pay, a benefit, whatever its heading"}, false},
	} {
		if got := Headed(c.l); got != c.want {
			t.Errorf("Headed(%+v) = %v, want %v", c.l, got, c.want)
		}
	}
}

func TestAroundShowsTheLineInItsPlace(t *testing.T) {
	lines := []Line{
		{Ad: "1", Text: "Other ad"},
		{Ad: "2", Text: "What We Offer:"},
		{Ad: "2", Text: "25 days' holiday", Item: true},
		{Ad: "2", Text: "Ready to Join Us?"},
		{Ad: "2", Text: "Apply now", Item: true},
		{Ad: "3", Text: "Next ad"},
	}
	want := "What We Offer:\n- 25 days' holiday\n>> Ready to Join Us?\n- Apply now"
	if got := Around(lines, 3, 2); got != want {
		t.Errorf("Around = %q, want %q", got, want)
	}
}

func TestProbsSumToOneAndKeepTheOrder(t *testing.T) {
	ps := Probs([]float32{2, 0, 5})
	sum := ps[0] + ps[1] + ps[2]
	if math.Abs(sum-1) > 1e-9 || !(ps[2] > ps[0] && ps[0] > ps[1]) {
		t.Errorf("Probs = %v", ps)
	}
	if ps := Probs([]float32{0, 1000}); ps[1] != 1 || math.IsNaN(ps[0]) {
		t.Errorf("a huge logit: %v, want all its own, no overflow", ps)
	}
	if ps := Probs([]float32{0, 0}); ps[0] != 0.5 {
		t.Errorf("equal logits: %v, want halves", ps)
	}
}

func TestSpreadAndAbove(t *testing.T) {
	os := []Opinion{{Boilerplate: 0}, {Boilerplate: 0.05}, {Boilerplate: 0.55}, {Boilerplate: 0.9}, {Boilerplate: 1}}
	if got := Spread(os); got != [10]int{2, 0, 0, 0, 0, 1, 0, 0, 0, 2} {
		t.Errorf("Spread = %v", got)
	}
	if got := len(Above(os, 0.9)); got != 2 {
		t.Errorf("Above 0.9: %d, want 2", got)
	}
}

func TestEmbeds(t *testing.T) {
	for _, c := range []struct {
		v            Verdict
		embeds, told bool
	}{
		{Verdict{Kind: "benefits"}, true, true},
		{Verdict{Kind: "desirable"}, true, true},
		{Verdict{Kind: "boilerplate"}, false, true},
		{Verdict{Kind: "details"}, false, true},
		{Verdict{Kind: "summary", Note: "Title restated"}, false, true},
		{Verdict{Kind: "cant_tell"}, false, false},
	} {
		if e, told := c.v.Embeds(); e != c.embeds || told != c.told {
			t.Errorf("%+v: Embeds %v, %v; want %v, %v", c.v, e, told, c.embeds, c.told)
		}
	}
}

func TestDisagreementsShowBothVerdicts(t *testing.T) {
	page := []judgepage.Line{
		{ID: "1:1", Text: "Refer a friend for £250", Context: ">> Refer a friend for £250"},
		{ID: "1:2", Text: "25 days' holiday"},
		{ID: "1:3", Text: "Overtime"},
	}
	mine := map[string]Verdict{"1:1": {ID: "1:1", Kind: "benefits"}, "1:2": {ID: "1:2", Kind: "benefits"}, "1:3": {ID: "1:3", Kind: "role"}}
	theirs := map[string]Verdict{"1:1": {ID: "1:1", Kind: "boilerplate", Note: "a referral"}, "1:2": {ID: "1:2", Kind: "benefits"}, "1:3": {ID: "1:3", Kind: "benefits"}}
	got := Disagreements(page, mine, theirs)
	if len(got) != 1 || got[0].ID != "1:1" {
		t.Fatalf("Disagreements = %+v, want 1:1 alone (1:3 differs only in kind)", got)
	}
	want := "Your verdict: benefits. The Claude judge's: boilerplate (a referral).\n\n>> Refer a friend for £250"
	if got[0].Context != want || got[0].Label != "Judged before" {
		t.Errorf("context %q, label %q; want %q", got[0].Context, got[0].Label, want)
	}
}

func TestPageLinesShowTheLinesAround(t *testing.T) {
	lines := []Line{
		{ID: "1:1", Ad: "1", Text: "What We Offer:"},
		{ID: "1:2", Ad: "1", Text: "25 days' holiday", Item: true, Kind: "benefits"},
		{ID: "1:3", Ad: "1", Text: "Pension", Item: true},
	}
	got := PageLines(lines, []Drawn{{Line: lines[1], Pool: Embedded}})
	want := "What We Offer:\n>> - 25 days' holiday\n- Pension"
	if len(got) != 1 || got[0].Context != want || !strings.Contains(got[0].Label, ">>") {
		t.Errorf("PageLines = %+v, want context %q", got, want)
	}
}
