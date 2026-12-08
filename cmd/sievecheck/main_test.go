package main

import (
	"fmt"
	"math/rand/v2"
	"testing"
)

func TestDrawTakesTheCommonestDifferencesHalfJudged(t *testing.T) {
	var chunker, sieve []line
	add := func(id, ck, sk string) {
		chunker = append(chunker, line{ID: id, Kind: ck})
		sieve = append(sieve, line{ID: id, Kind: sk})
	}
	for i := range 10 {
		add(fmt.Sprint("a", i), "boilerplate", "requirements") // the commonest difference
	}
	for i := range 6 {
		add(fmt.Sprint("b", i), "responsibilities", "summary") // the next, the chunker's kind in six: role
	}
	add("c", "boilerplate", "benefits")   // a third, left out with pairs 2
	add("d", "desirable", "requirements") // the same in six kinds: no difference
	add("e", "summary", "uncategorised")  // left for the classifier: no difference
	judged := map[string]string{"a0": "requirements", "a1": "boilerplate", "a2": "requirements", "b0": "role"}

	set, diffs := draw(chunker, sieve, judged, 2, 4, rand.New(rand.NewPCG(1, 1)))
	if len(diffs) != 2 || diffs[0] != (difference{"requirements", "boilerplate", 10}) || diffs[1] != (difference{"summary", "role", 6}) {
		t.Fatalf("differences %+v, want requirements/boilerplate 10, then summary/role 6", diffs)
	}
	if len(set) != 8 {
		t.Fatalf("%d drawn, want 4 of each of 2", len(set))
	}
	seen := map[string]int{}
	for _, d := range set {
		if d.Claude != "" {
			seen[d.Sieve]++
		}
		if d.ID == "c" || d.ID == "d" || d.ID == "e" {
			t.Errorf("drew %s, which isn't one of the 2 commonest differences", d.ID)
		}
	}
	if seen["requirements"] != 2 || seen["summary"] != 1 {
		t.Errorf("judged lines drawn %v, want half of each where there are enough: 2, and the 1 there is", seen)
	}
	again, _ := draw(chunker, sieve, judged, 2, 4, rand.New(rand.NewPCG(1, 1)))
	if fmt.Sprint(again) != fmt.Sprint(set) {
		t.Error("the same seed drew a different set")
	}
}

func TestParagraphOf(t *testing.T) {
	for id, want := range map[string]string{
		"225657272:3.2": "225657272:3",
		"225657272:3":   "225657272:3",
		"job.3E8i:4.1":  "job.3E8i:4", // a dot in the ad's own ID
	} {
		if got := paragraphOf(id); got != want {
			t.Errorf("paragraphOf(%q) = %q, want %q", id, got, want)
		}
	}
}

func TestDrawSentencesTakesWhereASentenceLeavesItsParagraph(t *testing.T) {
	ps := []line{{ID: "1:1", Kind: "requirements", Text: "A. B."}, {ID: "1:2", Kind: "summary", Text: "C. D."}}
	ss := []line{
		{ID: "1:1.1", Kind: "requirements"}, {ID: "1:1.2", Kind: "boilerplate"}, // one leaves its paragraph's kind
		{ID: "1:2.1", Kind: "summary"}, {ID: "1:2.2", Kind: "uncategorised"}, // left for the classifier: not drawn
	}
	set, _ := drawSentences(ps, ss, 5, 10, rand.New(rand.NewPCG(1, 1)))
	if len(set) != 1 || set[0].ID != "1:1.2" || set[0].Whole != "requirements" || set[0].Paragraph != "A. B." {
		t.Errorf("drew %+v, want the one sentence placed otherwise than its paragraph, with it", set)
	}
}
