package chunk

import (
	"reflect"
	"testing"

	"github.com/nukopian/jdc-lab/internal/headings"
	"github.com/nukopian/jdc-lab/internal/sections"
)

// The checks of all an ad's text are listed in its details, each once, a
// level's in place of the one with none; and no other chunk changes.
func TestChecksInDetails(t *testing.T) {
	const notice = "All staff must have an enhanced DBS check, and two professional references are required."
	const line = "Enhanced DBS required"
	ss := []sections.Section{
		{Kind: sections.Role, Heading: "The Role", Parts: []headings.Part{text("You'll deliver parcels to homes across the city."), text(notice)}},
		{Kind: sections.Requirements, Heading: "Requirements", Parts: []headings.Part{text(line), text("A valid DBS is needed.")}},
		{Kind: sections.Apply, Heading: "How to apply", Parts: []headings.Part{text("You must have the right to work in the UK.")}},
	}
	var got []map[string]string
	for _, c := range Of(ss, func(s string) bool { return s == notice }) {
		if c.Kind == sections.Details {
			for _, f := range c.Facts {
				if f.Kind == "check" {
					got = append(got, f.Values)
				}
			}
			if c.Text != "" {
				t.Errorf("the details have text: %q", c.Text)
			}
		}
		if c.Kind == sections.Requirements && c.Text != "Requirements\n"+line+"\nA valid DBS is needed." {
			t.Errorf("the requirements changed: %q", c.Text)
		}
	}
	want := []map[string]string{
		{"check": "DBS", "level": "enhanced"}, {"check": "references"}, {"check": "right to work"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}
