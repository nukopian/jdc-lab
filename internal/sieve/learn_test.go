package sieve

import (
	"fmt"
	"strings"
	"testing"

	"github.com/nukopian/jdc-lab/internal/ads"
	"github.com/nukopian/jdc-lab/internal/chunk"
	"github.com/nukopian/jdc-lab/internal/sections"
)

func TestPropose(t *testing.T) {
	var ls []Labelled
	add := func(n int, ad, heading, kind, by string) {
		for i := range n {
			ls = append(ls, Labelled{Ad: fmt.Sprint(ad, i%3), Heading: heading, Text: fmt.Sprint(heading, " line ", i), Kind: kind, By: by})
		}
	}
	add(9, "a", "Our Promise", "benefits", ByClassifier)
	add(1, "a", "Our Promise", "summary", ByClassifier) // 90% benefits: it clears
	add(8, "b", "What We Offer You", "benefits", ByClassifier)
	add(3, "b", "What We Offer You", "role", ByClassifier) // 73%: it doesn't
	add(9, "c", "The Rota", "details", ByHeading)          // no line the classifier's
	ls = append(ls, Labelled{Ad: "d", Heading: "Once", Kind: "role", By: ByClassifier})
	got := Propose(ls, Bar{Lines: 5, Ads: 3, Share: 0.9})
	if len(got) != 1 || got[0].Key != "our promise" || got[0].Kind != "benefits" || got[0].Lines != 10 || got[0].Ads != 3 || len(got[0].Examples) != 3 {
		t.Errorf("Propose = %+v, want only Our Promise, benefits, 10 lines in 3 ads, three examples", got)
	}
}

func TestLearnedPlacesBeforeTheClassifier(t *testing.T) {
	learned := map[string]sections.Kind{"odds and ends": "benefits"}
	h := `<p><b>Odds and Ends</b></p><p>The workshop sits by the canal.</p><p>The pay is £14.50 per hour, and the crew of fabricators you join is friendly and patient.</p>`
	ss := chunk.SectionsOf(ads.Ad{ID: "1", Title: "Welder", HTML: h})
	var asked []string
	f := func(headings, texts []string) ([][]string, error) {
		asked = append(asked, texts...)
		out := make([][]string, len(texts))
		for i := range out {
			out[i] = SixKinds
		}
		return out, nil
	}
	off, _ := Options{Classify: f}.Lines(ss, "Welder")
	if len(asked) != 2 || off[0].By != ByClassifier {
		t.Fatalf("without Learned, asked of %q, the first by %q: want both asked", asked, off[0].By)
	}
	asked = nil
	on, _ := Options{Classify: f, Learned: learned}.Lines(ss, "Welder")
	if len(asked) != 0 {
		t.Errorf("with Learned, asked of %q: want none", asked)
	}
	for _, l := range on {
		if l.Kind != "benefits" || !strings.Contains(l.By, ByLearned) {
			t.Errorf("%q: %s by %q, want benefits by the learned heading", l.Text, l.Kind, l.By)
		}
	}
	on, _ = Options{Learned: map[string]sections.Kind{"odds and ends": "boilerplate"}}.Lines(ss, "Welder")
	if on[0].Kind != "boilerplate" || on[1].Kind == "boilerplate" {
		t.Errorf("a learned boilerplate heading: %s and %s, want the first boilerplate, the job's line not (D4)", on[0].Kind, on[1].Kind)
	}
}

func TestTheLearnedListReads(t *testing.T) {
	m, err := ReadLearned(strings.NewReader("# a comment\n\nour promise\tbenefits\n"))
	if err != nil || m["our promise"] != "benefits" || len(m) != 1 {
		t.Errorf("ReadLearned = %v, %v", m, err)
	}
	if _, err := ReadLearned(strings.NewReader("our promise\tperks\n")); err == nil {
		t.Error("a kind not of the six read without an error")
	}
}

// Without the private data store, there are no learned headings: the
// programs say so and place without them.
func TestLearnedMissing(t *testing.T) {
	m, missing, err := LoadLearned(t.TempDir() + "/none.txt")
	if m != nil || !missing || err != nil {
		t.Errorf("LoadLearned of no file = %v, %t, %v; want none, missing", m, missing, err)
	}
	var warned string
	if m, err := LearnedIf(false, func(s string) { warned = s }); m != nil || err != nil || warned != "" {
		t.Errorf("LearnedIf(false) = %v, %v, warned %q; want none, silently", m, err, warned)
	}
}
