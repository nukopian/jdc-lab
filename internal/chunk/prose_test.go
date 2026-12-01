package chunk

import (
	"slices"
	"strings"
	"testing"

	"github.com/nukopian/jdc-lab/internal/headings"
	"github.com/nukopian/jdc-lab/internal/sections"
)

// The sentences of a details section are embedded, where their wording
// places them or with the summary, unless they're boilerplate; its fields,
// lines of facts and short lines stay, and a moved sentence's facts are
// listed still (roadmap 2026-0070).
func TestProseUnderDetails(t *testing.T) {
	notice := "Acme Staffing acts as an employment business for this temporary role."
	ss := []sections.Section{
		{Kind: sections.Summary, Parts: []headings.Part{text("We are hiring a site manager.")}},
		{Kind: sections.Details, Heading: "Key Details", Parts: []headings.Part{
			{Role: headings.Field, Text: "Salary: £30,000", Key: "salary", Value: "£30,000"},
			text("Monday to Friday, 8am - 5pm"),
			text("Immediate start"),
			text("The role will involve assisting on a large civil engineering project."),
			text("You will be responsible for keeping the site's safety records up to date."),
			text("Experience of working on a busy site is essential for this role."),
			text("The site runs Monday to Friday, with a contract of 12 months."),
			text(notice),
		}},
	}
	got := map[string][]string{}
	var facts []string
	for _, c := range Of(ss, func(s string) bool { return s == notice }) {
		got[string(c.Kind)] = append(got[string(c.Kind)], strings.Split(c.Text, "\n")...)
		for _, f := range c.Facts {
			facts = append(facts, f.Kind+" "+f.Text)
		}
	}
	for kind, want := range map[string][]string{
		"summary":          {"We are hiring a site manager.", "The role will involve assisting on a large civil engineering project.", "The site runs Monday to Friday, with a contract of 12 months."},
		"responsibilities": {"You will be responsible for keeping the site's safety records up to date."},
		"requirements":     {"Experience of working on a busy site is essential for this role."},
		"details":          {"Key Details", "Salary: £30,000", "Monday to Friday, 8am - 5pm", "Immediate start"},
		"boilerplate":      {"details: " + notice},
	} {
		if !slices.Equal(got[kind], want) {
			t.Errorf("%s:\n got %q\nwant %q", kind, got[kind], want)
		}
	}
	for _, f := range []string{"schedule Monday to Friday, 8am - 5pm", "pattern contract"} {
		if !slices.Contains(facts, f) {
			t.Errorf("no %q in the details' facts %q", f, facts)
		}
	}
}
