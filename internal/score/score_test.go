package score

import (
	"math"
	"testing"
)

func TestSixMergesThePairsOnly(t *testing.T) {
	for k, want := range map[string]string{
		"role": "role", "responsibilities": "role",
		"requirements": "requirements", "desirable": "requirements",
		"summary": "summary", "benefits": "benefits", "details": "details", "boilerplate": "boilerplate",
	} {
		if got := Six(k); got != want {
			t.Errorf("Six(%q) = %q, want %q", k, got, want)
		}
	}
}

func TestRightInSixAndWithD11(t *testing.T) {
	task := Line{Flag: "wording", Section: "role"}
	other := Line{Flag: "unmapped", Section: "role"}
	for _, c := range []struct {
		o             Options
		l             Line
		judged, given string
		want          bool
	}{
		{Options{}, other, "role", "role", true},
		{Options{}, other, "role", "responsibilities", false},
		{Options{Six: true}, other, "role", "responsibilities", true},
		{Options{Six: true}, other, "desirable", "requirements", true},
		{Options{Six: true}, other, "summary", "role", false},
		{Options{D11: true}, task, "role", "responsibilities", true},
		{Options{D11: true}, other, "role", "responsibilities", false}, // not the wording's
		{Options{D11: true}, task, "role", "summary", false},
	} {
		if got := c.o.Right(c.l, c.judged, c.given); got != c.want {
			t.Errorf("%+v %+v: Right(%q, %q) = %v, want %v", c.o, c.l, c.judged, c.given, got, c.want)
		}
	}
}

func TestScoreWeightsDisagreementAndFlags(t *testing.T) {
	// Flag a: two lines the two disagreed on, one right, and two they
	// agreed on, both right; disagreement is a quarter of the flag, so
	// 0.25*0.5 + 0.75*1 = 0.875. Flag b: one agreed line, wrong, so 0.
	// a has 3 lines to b's 1: 0.75*0.875 = 0.65625.
	lines := []Line{
		{ID: "1", Flag: "a", Kind: "summary", Wordcount: "role"},
		{ID: "2", Flag: "a", Kind: "summary", Wordcount: "role"},
		{ID: "3", Flag: "a", Kind: "summary", Wordcount: "summary"},
		{ID: "4", Flag: "a", Kind: "summary", Wordcount: "summary"},
		{ID: "5", Flag: "b", Kind: "details", Wordcount: "details"},
		{ID: "6", Flag: "b", Kind: "details", Wordcount: "details"}, // can't tell
	}
	judged := map[string]string{"1": "summary", "2": "role", "3": "summary", "4": "summary", "5": "benefits", "6": CantTell}
	given := map[string]string{"1": "summary", "2": "summary", "3": "summary", "4": "summary", "5": "details", "6": "details"}
	flags, all := Score(lines, judged, given, map[string]float64{"a": 0.25, "b": 0.5}, map[string]int{"a": 3, "b": 1}, Options{})
	if f := flags["a"]; f.Judged != 4 || f.Disagree != 2 || f.Right != 3 || math.Abs(f.Score-0.875) > 1e-9 {
		t.Errorf("flag a: %+v, want 4 judged, 2 disagreeing, 3 right, 0.875", f)
	}
	if f := flags["b"]; f.Judged != 1 || f.Score != 0 {
		t.Errorf("flag b: %+v, want 1 judged, the can't tell left out, 0", f)
	}
	if math.Abs(all-0.65625) > 1e-9 {
		t.Errorf("all: %v, want 0.65625", all)
	}
}
