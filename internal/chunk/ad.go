package chunk

import (
	"github.com/nukopian/jdc-lab/internal/ads"
	"github.com/nukopian/jdc-lab/internal/blocks"
	"github.com/nukopian/jdc-lab/internal/headings"
	"github.com/nukopian/jdc-lab/internal/sections"
	"github.com/nukopian/jdc-lab/internal/walls"
)

// SectionsOf returns an ad's sections, from its HTML, through the stages
// before roadmap 2026-0079's sieve places its lines: blocks, walls,
// headings and sections.
func SectionsOf(a ads.Ad) []sections.Section {
	return sections.Divide(headings.Read(walls.Split(blocks.Split(a.HTML)), a.Title, a.Locations()...))
}
