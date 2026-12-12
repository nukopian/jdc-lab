// Package chunk holds an ad's chunks, as an embedding job would ask for
// them: each with its kind and heading, its text, what to do with it
// (embed it, keep it as metadata, or leave it out), about how many tokens
// it is, and what placed it in its section; and the ad's normalised job
// description, the parts its chunks make. Roadmap 2026-0079's sieve
// places an ad's lines in chunks (see internal/sieve); this package gives
// it the stages before (SectionsOf), the ad's title and totals (Titled),
// the ways to write an ad out (WriteText, WriteYAML), and the tests of a
// line it reads by: lines of facts, terms atop the ad, prose under
// details, places, an agency's notice and the like.
package chunk

import (
	"slices"
	"strings"
	"unicode"

	"github.com/nukopian/jdc-lab/internal/facts"
	"github.com/nukopian/jdc-lab/internal/headings"
	"github.com/nukopian/jdc-lab/internal/sections"
)

// Boilerplate is the kind of the chunk of an ad's boilerplate.
const Boilerplate sections.Kind = "boilerplate"

// Title is the kind of the chunk of an ad's title: its title field.
const Title sections.Kind = "title"

// What to do with a chunk.
const (
	Embed    = "embed"
	Metadata = "metadata"
	LeaveOut = "leave out"
)

// A Field is a label and its value: "salary", "£30,000".
type Field struct {
	Label string `json:"label" yaml:"label"`
	Value string `json:"value" yaml:"value"`
}

// A Chunk is one section of an ad, ready for what's done with it.
type Chunk struct {
	Kind    sections.Kind `json:"kind" yaml:"kind"`
	Heading string        `json:"heading,omitempty" yaml:"heading,omitempty"`
	// PlacedBy says what gave the chunk its kind.
	PlacedBy string `json:"placed_by" yaml:"placed_by"`
	// Use is Embed, Metadata or LeaveOut.
	Use string `json:"use" yaml:"use"`
	// Text is the chunk's heading and text, a line each, a list's items
	// as "- " entries.
	Text   string  `json:"text" yaml:"text"`
	Fields []Field `json:"fields,omitempty" yaml:"fields,omitempty"`
	// Facts are the facts a details chunk lists (see internal/facts): pay,
	// with its basis, hours, work pattern, remote or hybrid, schedule,
	// location, and the checks the job requires.
	Facts []facts.Fact `json:"facts,omitempty" yaml:"facts,omitempty"`
	// Unmapped is how many of the boilerplate chunk's tokens are text of
	// unmapped sections: what's left to map.
	Unmapped int `json:"unmapped_tokens,omitempty" yaml:"unmapped_tokens,omitempty"`
	// Tokens is about how many tokens Text is: four for every three
	// words, as models' tokenizers make of English.
	Tokens int `json:"tokens" yaml:"tokens"`
}

// Titled returns an ad whose sections ss were placed in chunks cs, with
// its title, the ad's title field, as a chunk of its own, first and
// embedded, and its totals, the title counted in the ad's tokens: how
// roadmap 2026-0079's sieve ends.
func Titled(id, title string, ss []sections.Section, cs []Chunk) Ad {
	if title != "" {
		cs = append([]Chunk{{Kind: Title, Use: Embed, Text: title, Tokens: Tokens(title), PlacedBy: "the ad's title field"}}, cs...)
	}
	return Totalled(Ad{ID: id, Title: title, Chunks: cs}, Whole(ss)+Tokens(title))
}

// notContent are words that say nothing of what a job is.
var notContent = map[string]bool{"the": true, "and": true, "for": true, "with": true, "our": true, "you": true,
	"your": true, "job": true, "role": true, "needed": true, "required": true, "wanted": true, "new": true, "urgently": true}

// ContentWords returns the words of s that can say what a job is: three
// letters or more, a plural's s dropped.
func ContentWords(s string) map[string]bool {
	ws := map[string]bool{}
	for _, w := range strings.FieldsFunc(strings.ToLower(s), func(r rune) bool { return r < 'a' || r > 'z' }) {
		if len(w) > 2 && !notContent[w] {
			ws[strings.TrimSuffix(w, "s")] = true
		}
	}
	return ws
}

// Standard reports whether a section's heading only names its kind, in
// a phrase of headings.txt and no more ("Requirements", "The Role",
// "Key Responsibilities"), so that its chunk, of that kind, needn't say
// it again in its text; the chunk keeps it as its heading. "Essential"
// and "Desirable" mark a requirements chunk's sub-lists, so they stay,
// and so does a details section's heading, which may be a field's label
// (roadmap 2026-0071).
func Standard(s sections.Section) bool {
	key := headings.Key(s.Heading)
	kind, named := sections.Named(key)
	return named && s.Kind != sections.Details && kind != sections.Desirable && !strings.HasPrefix(key, "essential")
}

// FactLine reports whether a line, with the facts fs found in it, is a
// line of facts, to be details. One with a postcode in it, of at most 30
// words, is. Otherwise it must start with a fact, in its first three
// words, be at most 25 words, and not be a sentence or a question; and if
// its only facts are work patterns, words such as "contract" and
// "temporary" that sentences use too, they must be all of it, or set
// apart by "|", "," or "/" from at most two other words. "50,000pa +
// excellent bonus" and "Bromsgrove | Full-time | Permanent" are lines of
// facts; "This is a permanent role working with…" and "Contract
// administration" aren't.
func FactLine(text string, fs []facts.Fact) bool {
	text = strings.TrimSpace(text)
	words := strings.Fields(text)
	if len(fs) == 0 || strings.HasSuffix(text, "?") {
		return false
	}
	for _, f := range fs {
		if f.Kind == "location" && len(words) <= 30 {
			return true
		}
	}
	sentence := strings.Contains(text, ". ") || strings.HasSuffix(text, ".") && len(words) > 10
	runes := []rune(text)
	before := len(strings.Fields(string(runes[:min(fs[0].From, len(runes))])))
	if sentence || before >= 3 || len(words) > 25 {
		return false
	}
	if slices.ContainsFunc(fs, func(f facts.Fact) bool { return f.Kind != "pattern" }) {
		return true
	}
	rest := text
	for _, f := range fs {
		rest = strings.Replace(rest, f.Text, " ", 1)
	}
	others := 0
	for _, w := range strings.Fields(rest) {
		if strings.ContainsFunc(w, func(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }) {
			others++
		}
	}
	return others == 0 || others <= 2 && strings.ContainsAny(rest, "|,/")
}

// TermsLine reports whether a short line atop the ad, with the facts fs
// read in it, states the job's terms: a term other than a work pattern
// ("Typical Shifts are 7.30am-2.30pm", "Administrator | Crawley |
// £30,000"), or a work pattern in a line of none of the title's words
// ("Harrow - Full-Time - October Start", not "Part-Time Flatbed Driver"
// for a Flatbed Driver), the pattern's own words aside. Not a question.
func TermsLine(text string, fs []facts.Fact, title string) bool {
	if len(fs) == 0 || strings.HasSuffix(strings.TrimSpace(text), "?") {
		return false
	}
	if slices.ContainsFunc(fs, func(f facts.Fact) bool { return f.Kind != "pattern" }) {
		return true
	}
	rest := text
	for _, f := range fs {
		rest = strings.Replace(rest, f.Text, " ", 1)
	}
	ws := ContentWords(title)
	for w := range ContentWords(rest) {
		if ws[w] {
			return false
		}
	}
	return true
}

// placeless returns facts without where they were in their line, which a
// chunk's reader has no use for.
func placeless(fs []facts.Fact) []facts.Fact {
	for i := range fs {
		fs[i].From = 0
	}
	return fs
}

// listed returns a line's facts as the details list them: without where
// they were in it, and without remote and hybrid, which are read of a
// whole sentence (see arrangements).
func listed(fs []facts.Fact) []facts.Fact { return placeless(arrangementless(fs)) }

// FieldFacts returns the facts of a field's line, as the details list
// them, for a field in a section of kind k: none in what the employer
// says of itself or of applying.
func FieldFacts(k sections.Kind, line string) []facts.Fact {
	if aboutTheEmployer(k) {
		return nil
	}
	return listed(facts.Find(line))
}

// aboutTheEmployer reports whether a kind of section is about the employer
// or applying, not the job: its facts are seldom the job's.
func aboutTheEmployer(k sections.Kind) bool {
	return k == sections.Company || k == sections.Apply || k == sections.Legal
}

// Tokens returns about how many tokens text is: four for every three
// words, a word being something with a letter or figure in it, so that a
// list's "- " isn't one.
func Tokens(text string) int {
	n := 0
	for _, w := range strings.Fields(text) {
		if strings.ContainsFunc(w, func(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }) {
			n++
		}
	}
	return (n*4 + 1) / 3 // to the nearest
}

// Whole returns about how many tokens an ad's sections are, all of them:
// the whole ad, as an embedding of it would take it.
func Whole(ss []sections.Section) int {
	n := 0
	for _, s := range ss {
		n += Tokens(s.Heading)
		for _, p := range s.Parts {
			n += Tokens(p.Text)
		}
	}
	return n
}

// MaxLabelledWords is the most words under a heading ending in a colon
// for the section to be a label and its value: "IR35 Status:" over
// "Inside IR35".
const MaxLabelledWords = 15

// MinProseWords is the fewest words a line has to be a sentence, prose,
// not a term or a list's item: for a details section's lines to be
// embedded (see Prose), and for the sieve's tests of an ad's header, its
// subject and its order.
const MinProseWords = 8

// Prose reports whether a line of a details section, with its facts fs,
// is a sentence: at least MinProseWords words, and not a line of facts.
func Prose(line string, fs []facts.Fact) bool {
	return len(strings.Fields(line)) >= MinProseWords && !FactLine(line, fs)
}
