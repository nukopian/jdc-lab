// Package sieve places an ad's lines another way than the chunker does
// (roadmap 2026-0079): it takes out first what's surely the job's, the
// facts, the header block and the lines under known headings, reads the
// rest in order, and leaves what's left as boilerplate where that's sure,
// and uncategorised otherwise. It shares every stage before placement
// with the chunker (chunk.SectionsOf), and gives chunks as the chunker
// does, so that every program can show either, and the two can be
// compared on the same ads.
//
// So far it has no step: every line of an ad is uncategorised, in one
// chunk, left out and counted as what's left to place.
package sieve

import (
	"strings"

	"github.com/nukopian/jdc-lab/internal/ads"
	"github.com/nukopian/jdc-lab/internal/chunk"
	"github.com/nukopian/jdc-lab/internal/sections"
)

// Uncategorised is the kind of the chunk of lines no step of the sieve
// could place.
const Uncategorised sections.Kind = "uncategorised"

// OfAd returns an ad's chunks, from its HTML, as the sieve places them:
// chunk.OfAd's counterpart. boilerplate says whether a text was found to
// be boilerplate.
func OfAd(a ads.Ad, boilerplate func(string) bool) chunk.Ad {
	return AdOf(a.ID, a.Title, chunk.SectionsOf(a), boilerplate)
}

// AdOf returns an ad's chunks from its sections, as the sieve places
// them, with its title first and its totals: chunk.AdOf's counterpart.
func AdOf(id, title string, ss []sections.Section, boilerplate func(string) bool) chunk.Ad {
	return chunk.Titled(id, title, ss, Of(ss))
}

// Of places an ad's sections' lines in chunks. Every line, headings
// included, is uncategorised for now, in the ad's order, a list's items
// as "- " entries, as the chunker writes them.
func Of(ss []sections.Section) []chunk.Chunk {
	var lines []string
	for _, s := range ss {
		if s.Heading != "" {
			lines = append(lines, s.Heading)
		}
		for _, p := range s.Parts {
			if p.Item {
				lines = append(lines, "- "+p.Text)
			} else {
				lines = append(lines, p.Text)
			}
		}
	}
	if len(lines) == 0 {
		return nil
	}
	text := strings.Join(lines, "\n")
	n := chunk.Tokens(text)
	return []chunk.Chunk{{
		Kind:     Uncategorised,
		PlacedBy: "the sieve: no step placed it",
		Use:      chunk.LeaveOut,
		Text:     text,
		Unmapped: n,
		Tokens:   n,
	}}
}
