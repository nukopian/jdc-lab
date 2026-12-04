package chunk

import (
	"strings"

	"github.com/nukopian/jdc-lab/internal/headings"
	"github.com/nukopian/jdc-lab/internal/sections"
	"github.com/nukopian/jdc-lab/internal/wording"
)

// The flags the rules give a line they're unsure of, for a classifier to
// place (roadmap 2026-0040, D9).
const (
	FlagUnmapped = "unmapped" // in a section of no known kind
	FlagHeader   = "header"   // in the header block atop the ad, before its first sentence
	FlagEmployer = "employer" // the employer's prose, a pitch or an account of what it does
	FlagWording  = "wording"  // placed by its wording alone
)

// A Line is one line of text of an ad, as the chunker reads it, with the
// heading of the section it's in, the kind the rules gave it, one of
// docs/KINDS.md's eight, and a flag if the rules are unsure of it.
type Line struct {
	Text    string        `json:"text"`
	Heading string        `json:"heading,omitempty"`
	Section sections.Kind `json:"section"` // the section's kind, before any guess
	Flag    string        `json:"flag,omitempty"`
	Kind    string        `json:"kind"`
}

// Lines returns an ad's lines of text, from its sections ss, with the kind
// its chunks cs (see AdOf) gave each, and the rules' flags. A line in no
// chunk, as the title again or a heading that only names its section is,
// is boilerplate: neither embedded nor metadata.
func Lines(ss []sections.Section, cs []Chunk, title string) []Line {
	where := placed(cs)
	read := factReader{}
	var out []Line
	for i, s := range ss {
		opened := false // a sentence of the summary has been read
		for _, p := range s.Parts {
			if p.Role != headings.Text {
				continue
			}
			l := Line{Text: p.Text, Heading: s.Heading, Section: s.Kind, Kind: where.kindOf(p.Text, s.Kind)}
			switch {
			case s.Kind == sections.Unmapped:
				l.Flag = FlagUnmapped
			case i == 0 && s.Kind == sections.Summary && !opened && (p.Item || len(strings.Fields(p.Text)) < MinProseWords):
				l.Flag = FlagHeader
			case s.Kind == sections.Company && !p.Item, s.Kind == sections.Benefits && employerPitch(s, p, read):
				l.Flag = FlagEmployer
			case s.Kind == sections.Summary || s.Kind == sections.Role && p.Item:
				if _, _, ok := wording.Of(p.Text); ok {
					l.Flag = FlagWording
				}
			}
			if s.Kind == sections.Summary && !p.Item && len(strings.Fields(p.Text)) >= MinProseWords {
				opened = true
			}
			out = append(out, l)
		}
	}
	return out
}

// chunkLines are the kinds of the lines of an ad's chunks, by key, but
// for the boilerplate chunk's, which are the lines in no other.
type chunkLines struct {
	kinds map[string]string
}

// placed returns where an ad's chunks put each line.
func placed(cs []Chunk) chunkLines {
	w := chunkLines{kinds: map[string]string{}}
	for _, c := range cs {
		kind := string(c.Kind)
		if c.Kind == Title || c.Kind == Boilerplate {
			continue
		}
		// A line made the job's location is details, though its text is
		// only a field's value.
		for _, f := range c.Fields {
			if k := headings.Key(f.Value); f.Label == "location" && w.kinds[k] == "" {
				w.kinds[k] = string(sections.Details)
			}
		}
		desirable := false
		for l := range strings.SplitSeq(c.Text, "\n") {
			k := headings.Key(strings.TrimPrefix(l, "- "))
			// The desirable follow the requirements in one chunk, under
			// their own heading (see together).
			if c.Kind == sections.Requirements && k == "desirable" {
				desirable = true
			}
			if desirable {
				kind = string(sections.Desirable)
			}
			if _, ok := w.kinds[k]; !ok {
				w.kinds[k] = kind
			}
		}
	}
	return w
}

// kindOf returns the kind the chunks gave a line from a section of kind
// sk: a desirable section's lines are desirable, though in the
// requirements' chunk; a line in no chunk but the boilerplate's, or in
// none, is boilerplate.
func (w chunkLines) kindOf(text string, sk sections.Kind) string {
	kind, ok := w.kinds[headings.Key(text)]
	switch {
	case !ok:
		return string(Boilerplate)
	case kind == string(sections.Requirements) && sk == sections.Desirable:
		return string(sections.Desirable)
	}
	return kind
}
