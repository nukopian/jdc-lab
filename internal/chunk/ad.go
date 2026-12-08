package chunk

import (
	"github.com/nukopian/jdc-lab/internal/ads"
	"github.com/nukopian/jdc-lab/internal/blocks"
	"github.com/nukopian/jdc-lab/internal/headings"
	"github.com/nukopian/jdc-lab/internal/sections"
	"github.com/nukopian/jdc-lab/internal/walls"
)

// OfAd returns a whole ad's chunks (see AdOf), from its HTML, through
// every stage: blocks, walls, headings and sections. boilerplate says
// whether a text was found to be boilerplate.
func OfAd(a ads.Ad, boilerplate func(string) bool) Ad {
	return AdOf(a.ID, a.Title, SectionsOf(a), boilerplate)
}

// SectionsOf returns an ad's sections, from its HTML, through the stages
// before its lines are placed: blocks, walls, headings and sections. The
// chunker and roadmap 2026-0079's sieve share them.
func SectionsOf(a ads.Ad) []sections.Section {
	return sections.Divide(headings.Read(walls.Split(blocks.Split(a.HTML)), a.Title, a.Locations()...))
}
