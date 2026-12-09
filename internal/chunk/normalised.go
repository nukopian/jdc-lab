package chunk

import (
	"slices"
	"strings"

	"github.com/nukopian/jdc-lab/internal/facts"
	"github.com/nukopian/jdc-lab/internal/sections"
)

// A Part is a part of an ad's normalised job description: a chunk's kind,
// its heading, if it has one, and its text, as the chunk has them.
type Part struct {
	Kind    sections.Kind `json:"kind"`
	Heading string        `json:"heading,omitempty"`
	Text    string        `json:"text"`
}

// normalOrder are the kinds of chunk in a normalised job description, in
// its order.
var normalOrder = []sections.Kind{Title, sections.Summary, sections.Role, sections.Responsibilities, sections.Requirements, sections.Benefits}

// normalised returns the job description an ad's chunks make, whatever
// order the ad wrote them in: its title, then its summary, role,
// responsibilities, requirements (the desirable among them) and
// benefits, in that order, each a part, and none of its details,
// boilerplate or anything else (roadmap 2026-0073); but for the details'
// lines of pay, which open the benefits, as what's offered (roadmap
// 2026-0087). The chunks are one to a kind (see together), so each kind
// is a part at most once.
func normalised(cs []Chunk) []Part {
	var ps []Part
	pay := payLines(cs)
	for _, k := range normalOrder {
		found := false
		for _, c := range cs {
			if c.Kind != k || c.Text == "" {
				continue
			}
			found = true
			t := c.Text
			if k == sections.Benefits && pay != "" {
				t = pay + "\n" + t
			}
			ps = append(ps, Part{Kind: c.Kind, Heading: c.Heading, Text: t})
		}
		if k == sections.Benefits && !found && pay != "" {
			ps = append(ps, Part{Kind: sections.Benefits, Text: pay})
		}
	}
	return ps
}

// payLines returns the lines of the details chunk in cs that state pay,
// one of its pay facts in each, joined, or "".
func payLines(cs []Chunk) string {
	var pay []string
	for _, c := range cs {
		if c.Kind != sections.Details {
			continue
		}
		for line := range strings.SplitSeq(c.Text, "\n") {
			if slices.ContainsFunc(c.Facts, func(f facts.Fact) bool {
				return f.Kind == "pay" && f.Text != "" && strings.Contains(line, f.Text)
			}) {
				pay = append(pay, line)
			}
		}
	}
	return strings.Join(pay, "\n")
}
