package main

import (
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestJoinNeedsALabelForEveryLine(t *testing.T) {
	lines := []line{{ID: "1:1"}, {ID: "1:2"}}
	got, err := join(lines, []label{{ID: "1:2", Kind: "role"}, {ID: "1:1", Kind: "", Answer: "unsure"}})
	if err != nil {
		t.Fatal(err)
	}
	if got[0].Label != "" || got[0].Answer != "unsure" || got[1].Label != "role" {
		t.Errorf("join gave %+v", got)
	}
	if _, err := join(lines, []label{{ID: "1:1", Kind: "role"}}); err == nil {
		t.Error("join took a line with no label")
	}
}

func TestDrawTakesPerOfEachLabelOrAll(t *testing.T) {
	var lines []line
	for i := range 10 {
		lines = append(lines, line{ID: fmt.Sprint("b", i), Label: "benefits"})
	}
	lines = append(lines, line{ID: "r0", Label: "role"}, line{ID: "n0", Label: ""})
	set, counts := draw(lines, 4, rand.New(rand.NewPCG(1, 1)))
	if len(set) != 6 {
		t.Fatalf("drew %d lines, want 4 + 1 + 1", len(set))
	}
	want := []count{{"", 1, 1}, {"benefits", 10, 4}, {"role", 1, 1}}
	if fmt.Sprint(counts) != fmt.Sprint(want) {
		t.Errorf("counts %v, want %v", counts, want)
	}
	seen := map[string]bool{}
	for _, l := range set {
		if seen[l.ID] {
			t.Errorf("%s drawn twice", l.ID)
		}
		seen[l.ID] = true
	}
	again, _ := draw(lines, 4, rand.New(rand.NewPCG(1, 1)))
	if fmt.Sprint(again) != fmt.Sprint(set) {
		t.Error("the same seed drew a different set")
	}
}

func TestPageKeepsTheDataInItsScript(t *testing.T) {
	path := filepath.Join(t.TempDir(), "p.html")
	set := []line{{ID: "1:1", Title: "Chef", Text: "</script><b>x</b>", Label: "role"}}
	if err := writePage(path, "2026-0040-d2", set); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	if strings.Contains(s, "</script><b>") || strings.Contains(s, "@@") {
		t.Error("the page holds unescaped text or a placeholder")
	}
	if !strings.Contains(s, `const name="2026-0040-d2"`) || !strings.Contains(s, `"label":"role"`) || !strings.Contains(s, `id="load"`) {
		t.Error("the page lacks its name, the label or its Load button")
	}
}
