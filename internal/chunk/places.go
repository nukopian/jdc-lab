package chunk

import (
	"regexp"
	"strings"

	"github.com/nukopian/jdc-lab/internal/ads"
	"github.com/nukopian/jdc-lab/internal/grammars"
	"github.com/nukopian/jdc-lab/internal/headings"
)

// places are the names of places the chunker knows, by key (see UsePlaces).
var places map[string]bool

// UsePlaces tells the chunker the names of places, such as a run's ads'
// locations (see PlacesOf), so that a lone line naming one atop the
// summary is read as the job's location; but not a work pattern an ad
// gives as its location ("Hybrid", "Remote"). It's set once, as a
// program starts, before any ad is chunked; nil forgets them.
func UsePlaces(names []string) {
	places = nil
	for _, n := range names {
		if k := headings.Key(n); k != "" && !grammars.Pattern.Find(n).Defined() {
			if places == nil {
				places = map[string]bool{}
			}
			places[k] = true
		}
	}
}

// PlacesOf returns the places the ads of a file are in, from their
// locations: each part between commas, but none with a figure in it, as
// a postcode has.
func PlacesOf(path string) ([]string, error) {
	var p placeNames
	for a, err := range ads.File(path) {
		if err != nil {
			return nil, err
		}
		p.add(a)
	}
	return p.names, nil
}

// PlacesOfAds returns the places ads are in, as PlacesOf does.
func PlacesOfAds(as []ads.Ad) []string {
	var p placeNames
	for _, a := range as {
		p.add(a)
	}
	return p.names
}

// placeNames gathers the places ads are in, each once.
type placeNames struct {
	seen  map[string]bool
	names []string
}

func (p *placeNames) add(a ads.Ad) {
	if p.seen == nil {
		p.seen = map[string]bool{}
	}
	for _, l := range a.Locations() {
		for part := range strings.SplitSeq(l, ",") {
			part = strings.TrimSpace(part)
			if part != "" && !strings.ContainsAny(part, "0123456789") && !p.seen[part] {
				p.seen[part] = true
				p.names = append(p.names, part)
			}
		}
	}
}

// placeLead is what can come before a place's name on a line of its own.
var placeLead = regexp.MustCompile(`^(area|location|based in|located in) `)

// placeLine reports whether a line is no more than a place's name, of at
// most four words, perhaps after "Area" or "Location": "Warrington",
// "Area Camden".
func placeLine(s string) bool {
	k := placeLead.ReplaceAllString(headings.Key(s), "")
	return places[k] && headings.KeyWords(k) <= 4
}

// placesSep splits a line naming places: "Derby or Glasgow", "Leeds /
// Bradford", "Kent, Surrey".
var placesSep = regexp.MustCompile(`\s+(?:or|and|&|-|/|\|)\s+|\s*[,/|]\s*`)

// placesLine reports whether a line is no more than a place's name, as
// placeLine has it, or the names of places, each a placeLine.
func placesLine(s string) bool { return PlacesLine(s) }

// PlacesLine reports whether a line is no more than the names of places
// the chunker knows (see UsePlaces), as placesLine says: exported for
// roadmap 2026-0079's sieve.
func PlacesLine(s string) bool {
	if placeLine(s) {
		return true
	}
	parts := placesSep.Split(strings.TrimSpace(s), -1)
	if len(parts) < 2 {
		return false
	}
	for _, p := range parts {
		if !placeLine(p) {
			return false
		}
	}
	return true
}
