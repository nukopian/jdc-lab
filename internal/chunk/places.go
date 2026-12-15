package chunk

import (
	"regexp"
	"strings"

	"github.com/nukopian/jdc-lab/internal/ads"
	"github.com/nukopian/jdc-lab/internal/grammars"
	"github.com/nukopian/jdc-lab/internal/headings"
)

// Places are the names of places the sieve knows, by key, so that a
// lone line naming one atop the summary is read as the job's location.
// A nil Places, in internal/sieve's options, means those UsePlaces set;
// an empty one, none.
type Places map[string]bool

// NewPlaces gives the places of names, such as a run's ads' locations
// (see PlacesOf); but not a work pattern an ad gives as its location
// ("Hybrid", "Remote").
func NewPlaces(names []string) Places {
	p := Places{}
	for _, n := range names {
		if k := headings.Key(n); k != "" && !grammars.Pattern.Find(n).Defined() {
			p[k] = true
		}
	}
	return p
}

// places are the places UsePlaces set, for the lab's programs.
var places Places

// UsePlaces tells the lab's programs' sieve the names of places, as
// NewPlaces reads them. It's set once, as a program starts, before any
// ad is chunked; nil forgets them. The library, pkg/sieve, takes its
// places as an option instead, and never reads these.
func UsePlaces(names []string) {
	places = nil
	if len(names) > 0 {
		places = NewPlaces(names)
	}
}

// UsedPlaces gives the places UsePlaces set.
func UsedPlaces() Places { return places }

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
func (p Places) placeLine(s string) bool {
	k := placeLead.ReplaceAllString(headings.Key(s), "")
	return p[k] && headings.KeyWords(k) <= 4
}

// placesSep splits a line naming places: "Derby or Glasgow", "Leeds /
// Bradford", "Kent, Surrey".
var placesSep = regexp.MustCompile(`\s+(?:or|and|&|-|/|\|)\s+|\s*[,/|]\s*`)

// PlacesLine reports whether a line is no more than a place's name, as
// placeLine has it, or the names of places, each a placeLine: places
// UsePlaces set.
func PlacesLine(s string) bool { return places.Line(s) }

// Line reports whether a line is no more than a place's name, of at
// most four words, perhaps after "Area" or "Location", or the names of
// places, each such a line: "Warrington", "Derby or Glasgow".
func (p Places) Line(s string) bool {
	if p.placeLine(s) {
		return true
	}
	parts := placesSep.Split(strings.TrimSpace(s), -1)
	if len(parts) < 2 {
		return false
	}
	for _, part := range parts {
		if !p.placeLine(part) {
			return false
		}
	}
	return true
}
