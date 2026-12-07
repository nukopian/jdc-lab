package main

import (
	"fmt"
	"math/rand/v2"
	"testing"
)

func TestGatherTakesEachSourceAsD2Says(t *testing.T) {
	lines := []line{
		{ID: "1:1", Ad: "1", Kind: "benefits"},
		{ID: "1:2", Ad: "1", Kind: "benefits"},
		{ID: "1:3", Ad: "1", Kind: "benefits"},
		{ID: "1:4", Ad: "1", Flag: "unmapped", Kind: "summary"},             // model: role, kept
		{ID: "1:5", Ad: "1", Flag: "unmapped", Kind: "summary"},             // model: details, not kept
		{ID: "1:6", Ad: "1", Flag: "header", Kind: "summary"},               // judged: details
		{ID: "1:7", Ad: "1", Flag: "header", Kind: "summary"},               // judged: can't tell
		{ID: "2:1", Ad: "2", Held: true, Kind: "benefits"},                  // held back
		{ID: "2:2", Ad: "2", Held: true, Flag: "unmapped", Kind: "summary"}, // held back
	}
	model := map[string]string{"1:4": "role", "1:5": "details", "1:6": "role", "2:2": "role"}
	byHand := map[string]string{"1:6": "details", "1:7": "cant_tell"}
	kept := map[string]bool{"role": true}
	set := gather(lines, model, byHand, kept, 2, rand.New(rand.NewPCG(1, 1)))

	got := map[string]string{}
	for _, e := range set {
		got[e.ID] = e.Source + " " + e.Kind
	}
	want := map[string]string{"1:4": "model role", "1:6": "judged details"}
	for id, w := range want {
		if got[id] != w {
			t.Errorf("%s: got %q, want %q", id, got[id], w)
		}
	}
	for _, id := range []string{"1:5", "1:7", "2:1", "2:2"} {
		if _, ok := got[id]; ok {
			t.Errorf("%s taken, as %s", id, got[id])
		}
	}
	rules := 0
	for _, e := range set {
		if e.Source == "rules" {
			rules++
		}
	}
	if rules != 2 {
		t.Errorf("took %d of the rules' 3 benefits, want per, 2", rules)
	}
	again := gather(lines, model, byHand, kept, 2, rand.New(rand.NewPCG(1, 1)))
	if fmt.Sprint(again) != fmt.Sprint(set) {
		t.Error("the same seed gathered a different set")
	}
}

func TestSplitSendsATenthOfAdsToVal(t *testing.T) {
	val := 0
	for i := range 10000 {
		if split(fmt.Sprint(225600000+i)) == "val" {
			val++
		}
	}
	if val < 800 || val > 1200 {
		t.Errorf("%d of 10,000 ads in val, want about 1,000", val)
	}
}
