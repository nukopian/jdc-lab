package judgepage

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestWriteChoices(t *testing.T) {
	path := filepath.Join(t.TempDir(), "page.html")
	choices := []Choice{{"right", "The job's, and read rightly?"}, {"cant_tell", "Can't tell"}}
	lines := []Line{{ID: "1:f1", Title: "Chef", Heading: "pay", Text: "£28,000 </script>"}}
	if err := WriteChoices(path, "Facts", "k", "f.jsonl", "Is each <b>fact</b> right?", choices, lines); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	page := string(b)
	for _, want := range []string{
		`[["right","The job's, and read rightly?"],["cant_tell","Can't tell"]]`,
		"Is each <b>fact</b> right?",
		`</script>`, // the text can't end its script
	} {
		if !strings.Contains(page, want) {
			t.Errorf("page lacks %s", want)
		}
	}
	if strings.Contains(page, "@@") {
		t.Error("page keeps a placeholder")
	}
}

func TestWriteKeepsTheKinds(t *testing.T) {
	path := filepath.Join(t.TempDir(), "page.html")
	if err := Write(path, "Lines", "k", "l.jsonl", []Line{{ID: "1:1", Text: "x"}}); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(path)
	for _, want := range []string{`["boilerplate","Would read the same for another job?"]`, KindsHelp} {
		if !strings.Contains(string(b), want) {
			t.Errorf("page lacks %s", want)
		}
	}
}

func TestWriteChoicesRefusesTooMany(t *testing.T) {
	path := filepath.Join(t.TempDir(), "page.html")
	ten := make([]Choice, 10)
	if err := WriteChoices(path, "t", "k", "f", "h", ten, nil); err == nil {
		t.Error("ten choices written; keys reach only nine")
	}
}

func TestAContextsLabel(t *testing.T) {
	path := filepath.Join(t.TempDir(), "page.html")
	lines := []Line{{ID: "1:1", Text: "x", Context: "the line before", Label: "Around it in the ad"}}
	if err := Write(path, "t", "k", "f", lines); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(path)
	for _, want := range []string{`"label":"Around it in the ad"`, `(l.label||'In its paragraph')`} {
		if !strings.Contains(string(b), want) {
			t.Errorf("page lacks %s", want)
		}
	}
}
