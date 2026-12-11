package judgepage_test

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/nukopian/jdc-lab/internal/judgepage"
)

// A page to judge facts on offers its own choices, not the kinds.
func ExampleWriteChoices() {
	dir, _ := os.MkdirTemp("", "judgepage")
	defer os.RemoveAll(dir)
	err := judgepage.WriteChoices(filepath.Join(dir, "facts.html"), "Judging facts", "facts", "facts-judged.jsonl",
		"Is each fact the job's, and read rightly?",
		[]judgepage.Choice{{Name: "right", Question: "The job's, read rightly?"}, {Name: "wrong", Question: "Not the job's, or misread?"}, {Name: "cant_tell", Question: "Can't tell"}},
		[]judgepage.Line{{ID: "225682916:f1", Title: "Chef", Heading: "pay", Text: "min 28000, max 32000, per year"}})
	fmt.Println(err)
	// Output: <nil>
}
