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
// boilerplate or anything else (roadmap 2026-0073); but for the lines of
// pay, the details' and those the sieve put in the benefits, which open
// the benefits, as what's offered (roadmap 2026-0087, 2026-0088). The
// chunks are one to a kind (see together), so each kind is a part at
// most once.
func normalised(cs []Chunk) []Part {
	var ps []Part
	pay := payFacts(cs)
	var lead []string
	for _, c := range cs {
		if c.Kind == sections.Details {
			lead, _ = splitPay(c.Text, pay, lead, nil)
		}
	}
	for _, k := range normalOrder {
		found := false
		for _, c := range cs {
			if c.Kind != k || c.Text == "" {
				continue
			}
			found = true
			t := c.Text
			if k == sections.Benefits {
				first, rest := splitPay(c.Text, pay, slices.Clone(lead), nil)
				t = strings.Join(append(first, rest...), "\n")
			}
			ps = append(ps, Part{Kind: c.Kind, Heading: c.Heading, Text: t})
		}
		if k == sections.Benefits && !found && len(lead) > 0 {
			ps = append(ps, Part{Kind: sections.Benefits, Text: strings.Join(lead, "\n")})
		}
	}
	return ps
}

// payFacts returns the pay facts of the details chunks in cs, which hold
// every line's facts, with text to find them by.
func payFacts(cs []Chunk) []facts.Fact {
	var pay []facts.Fact
	for _, c := range cs {
		if c.Kind != sections.Details {
			continue
		}
		for _, f := range c.Facts {
			if f.Kind == "pay" && f.Text != "" {
				pay = append(pay, f)
			}
		}
	}
	return pay
}

// splitPay appends text's lines to pay, those stating one of the pay
// facts, or to rest, the others, and returns both.
func splitPay(text string, fs []facts.Fact, pay, rest []string) ([]string, []string) {
	for line := range strings.SplitSeq(text, "\n") {
		if slices.ContainsFunc(fs, func(f facts.Fact) bool { return strings.Contains(line, f.Text) }) {
			pay = append(pay, line)
		} else {
			rest = append(rest, line)
		}
	}
	return pay, rest
}
