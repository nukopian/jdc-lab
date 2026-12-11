package errorrate

import (
	"strings"
	"testing"

	"github.com/nukopian/jdc-lab/internal/judgepage"
)

// The wash-up before v0.13.0's findings in errorrate.
func TestWashUp0130(t *testing.T) {
	// 7. A negative n draws nothing, not a panic.
	if got := Draw([]int{1, 2, 3}, -1, seeded()); len(got) != 0 {
		t.Errorf("7. Draw with -1: %v", got)
	}
	// 11. Only a note saying the title is said again marks it so.
	if e, _ := (Verdict{Kind: "role", Note: "mentions the job title but describes duties"}).Embeds(); !e {
		t.Error("11. a note naming the title but not its repeat left the line out")
	}
	for _, note := range []string{"Title again", "job title again", "Title restated", "restates the job title and can be dropped"} {
		if e, _ := (Verdict{Kind: "summary", Note: note}).Embeds(); e {
			t.Errorf("11. %q not read as the title again", note)
		}
	}
	// 12. The context's own label is kept after "Judged before".
	page := []judgepage.Line{{ID: "1:1", Text: "x", Context: ">> x", Label: "Around it in the ad, the line marked >>"}}
	got := Disagreements(page, map[string]Verdict{"1:1": {Kind: "benefits"}}, map[string]Verdict{"1:1": {Kind: "boilerplate"}})
	if len(got) != 1 || !strings.Contains(got[0].Label, "the line marked >>") {
		t.Errorf("12. label %q", got[0].Label)
	}
}
