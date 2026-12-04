package chunk

import "github.com/nukopian/jdc-lab/internal/sections"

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
// boilerplate or anything else (roadmap 2026-0073). The chunks are one
// to a kind (see together), so each kind is a part at most once.
func normalised(cs []Chunk) []Part {
	var ps []Part
	for _, k := range normalOrder {
		for _, c := range cs {
			if c.Kind == k && c.Text != "" {
				ps = append(ps, Part{Kind: c.Kind, Heading: c.Heading, Text: c.Text})
			}
		}
	}
	return ps
}
