package sieve

import (
	"strings"
	"testing"

	"github.com/nukopian/jdc-lab/internal/ads"
	"github.com/nukopian/jdc-lab/internal/chunk"
	"github.com/nukopian/jdc-lab/internal/sections"
)

// An ad pasted as plain text has no bold and no list tags, so its
// headings are known only by how they stand (record 2026-0121): a short
// line set off by a blank line, with "&" in it, in title case, or with a
// known heading's phrase.
const pastedText = `Overview

A global data-driven technology company is looking for a Python developer to join its team.

Responsibilities

Design, build and maintain full stack web applications
Develop and consume RESTful APIs

Skills & Experience

Strong commercial experience as a Software Developer with Python
Experience with relational databases
Comfortable working in an agile environment`

func TestHeadingsInPlainText(t *testing.T) {
	// Each line a paragraph, as the try page sent text before and as
	// HTML copied from a page may be, says nothing of which lines are set
	// off; but "Skills & Experience" is a heading by name, "&" read as
	// "and", however it stands.
	forms := map[string]string{
		"text, laid out by its newlines": pastedText,
		"each line a paragraph":          "<p>" + strings.ReplaceAll(strings.ReplaceAll(pastedText, "\n\n", "\n"), "\n", "</p><p>") + "</p>",
	}
	want := map[string]sections.Kind{
		"Develop and consume RESTful APIs":                                 sections.Role,
		"Strong commercial experience as a Software Developer with Python": sections.Requirements,
		"Experience with relational databases":                             sections.Requirements,
		"Comfortable working in an agile environment":                      sections.Requirements,
	}
	for name, src := range forms {
		a := ads.Ad{ID: "1", Title: "Software Developer - Python (Contract)", HTML: src}
		ls, err := Options{}.Lines(chunk.SectionsOf(a), a.Title)
		if err != nil {
			t.Fatal(err)
		}
		for _, l := range ls {
			if k, ok := want[l.Text]; ok && l.Kind != k {
				t.Errorf("%s: %q is %s under %q, want %s", name, l.Text, l.Kind, l.Heading, k)
			}
		}
	}
}

// A short line in title case, in an ad whose headings are bold, is no
// heading: the ad's markup says which lines are.
func TestPlainLineInAMarkedAdIsNoHeading(t *testing.T) {
	a := ads.Ad{ID: "1", Title: "Welder", HTML: `<p><b>Requirements</b></p>
<p>Coded Welding Experience</p>
<p>You will need a forklift licence.</p>`}
	ls, err := Options{}.Lines(chunk.SectionsOf(a), a.Title)
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range ls {
		if l.Text == "You will need a forklift licence." && l.Heading != "Requirements" {
			t.Errorf("%q under %q, want Requirements: a plain line in a marked ad is text", l.Text, l.Heading)
		}
	}
}

// An item that carries its own number shows it alone in its chunk, not
// after an item's "- " too (record 2026-0121).
func TestNumberedItemsShowTheirNumberOnce(t *testing.T) {
	a := OfAd(ads.Ad{ID: "1", Title: "Labourer", HTML: "We need a labourer for a site in Reading this month.\n\nRequirements\n1. Right to work in the UK\n2. A valid CSCS card"})
	for _, c := range a.Chunks {
		if c.Kind == sections.Requirements {
			if want := "Essential\n\n1. Right to work in the UK\n2. A valid CSCS card"; c.Text != want {
				t.Errorf("requirements %q, want %q", c.Text, want)
			}
			return
		}
	}
	t.Errorf("no requirements chunk: %+v", a.Chunks)
}

// A line wholly of heading phrases, "Desirable Skills", heads what
// follows in an ad with no markup, however it stands: with no blank line
// before it, or a paragraph a line (record 2026-0121). Its lines, with
// no bullets, read as the desirable's prose.
func TestDesirableSkillsInPlainText(t *testing.T) {
	text := "We are looking for a Python developer to join a growing team in London.\n\n" +
		"Skills & Experience\nStrong commercial experience with Python\nExcellent communication skills\n" +
		"Desirable Skills\nExperience in retail platforms\nKnowledge of Django REST Framework"
	forms := map[string]string{
		"no blank lines":        text,
		"each line a paragraph": "<p>" + strings.ReplaceAll(strings.ReplaceAll(text, "\n\n", "\n"), "\n", "</p><p>") + "</p>",
	}
	for name, src := range forms {
		a := OfAd(ads.Ad{ID: "1", Title: "Python Developer", HTML: src})
		for _, c := range a.Chunks {
			if c.Kind != sections.Requirements {
				continue
			}
			want := "Strong commercial experience with Python\nExcellent communication skills\n\nDesirable\n\nExperience in retail platforms\nKnowledge of Django REST Framework"
			if c.Text != want {
				t.Errorf("%s: requirements\n%s\nwant\n%s", name, c.Text, want)
			}
		}
	}
}
