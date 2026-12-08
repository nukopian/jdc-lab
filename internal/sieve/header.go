package sieve

import (
	"regexp"
	"strings"

	"github.com/nukopian/jdc-lab/internal/chunk"
	"github.com/nukopian/jdc-lab/internal/headings"
	"github.com/nukopian/jdc-lab/internal/sections"
)

// The rules of the header step.
const (
	ByPlace = "a place atop the ad"
	ByTitle = "the title again"
)

// TitleAgain is the kind of a line that's the ad's title again, left out,
// as the title's own chunk embeds it.
const TitleAgain sections.Kind = "title again"

// atHeader says, for each of an ad's lines, whether it's in its header
// block: in its first section, the summary, before its first sentence,
// a list's item or a line shorter than a sentence, as chunk.Lines flags
// the header.
func atHeader(ss []sections.Section) []bool {
	var at []bool
	for i, s := range ss {
		opened := false
		for _, p := range s.Parts {
			if p.Role != headings.Text {
				continue
			}
			short := p.Item || len(strings.Fields(p.Text)) < chunk.MinProseWords
			at = append(at, i == 0 && s.Kind == sections.Summary && !opened && short)
			if s.Kind == sections.Summary && !p.Item && !short {
				opened = true
			}
		}
	}
	return at
}

// placeByHeader places a line of the header block the facts step left
// (D7): a line only of places' names is the details, the job's location;
// and the title again, in other words or with a few more, is the title's,
// left out, as the title chunk embeds it.
func placeByHeader(l *Line, title string) {
	switch {
	case l.Kind != Uncategorised || l.By != "":
	case chunk.PlacesLine(l.Text):
		l.Kind, l.By = sections.Details, ByPlace
	case titleAgain(l.Text, title):
		l.Kind, l.By = TitleAgain, ByTitle
	}
}

// speaks matches a line in which someone speaks, to the reader or for
// the employer: "We're hiring", "Are you a welder".
var speaks = regexp.MustCompile(`(?i)\b(we|we're|we've|you|you're|your|our|us|i|i'm)\b`)

// titleAgain reports whether a line is the title again: not a sentence,
// nor anyone speaking (see speaks), it has at least two of the title's
// content words, or all of a title of one, and adds at most three of
// its own ("Legionella Remedial Plumber" for "Plumber
// Legionella", "Registered Manager - South Shields" for "Registered
// Manager - Adult social care").
func titleAgain(line, title string) bool {
	t := strings.TrimSpace(line)
	if strings.HasSuffix(t, ".") || strings.HasSuffix(t, "!") || strings.HasSuffix(t, "?") || speaks.MatchString(t) {
		return false // a sentence, or someone speaking: what the job is, not its title
	}
	tw := chunk.ContentWords(title)
	lw := chunk.ContentWords(line)
	shared, more := 0, 0
	for w := range lw {
		if tw[w] {
			shared++
		} else {
			more++
		}
	}
	return len(tw) > 0 && shared >= min(2, len(tw)) && more <= 3
}
