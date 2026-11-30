package chunk

import (
	"reflect"
	"strings"
	"testing"

	"github.com/nukopian/jdc-lab/internal/ads"
	"github.com/nukopian/jdc-lab/internal/blocks"
	"github.com/nukopian/jdc-lab/internal/headings"
	"github.com/nukopian/jdc-lab/internal/sections"
	"github.com/nukopian/jdc-lab/internal/walls"
)

// OfAd chunks a whole ad as its stages would, one after another.
func TestOfAd(t *testing.T) {
	place := "Leeds"
	a := ads.Ad{ID: "7", Title: "Delivery Driver", Location: &place, HTML: "<p>We deliver parcels across Leeds every day of the week.</p>" +
		"<p><strong>What you'll do</strong></p><ul><li>Drive a van on a set route</li><li>Load and unload parcels</li></ul>" +
		"<p><strong>Benefits</strong></p><p>Monday to Friday, 8am to 4pm, £12.50 an hour.</p>" +
		"<p>Acme is an equal opportunities employer and welcomes applications from everyone.</p>"}
	isBoilerplate := func(s string) bool { return strings.HasPrefix(s, "Acme is") }
	ss := sections.Divide(headings.Read(walls.Split(blocks.Split(a.HTML)), a.Title, a.Locations()...))
	want := AdOf(a.ID, a.Title, ss, isBoilerplate)
	if got := OfAd(a, isBoilerplate); !reflect.DeepEqual(got, want) {
		t.Errorf("OfAd = %+v\nwant %+v", got, want)
	}
}
