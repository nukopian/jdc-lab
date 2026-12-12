package view_test

import (
	"log"
	"os"

	"github.com/nukopian/jdc-lab/internal/ads"
	"github.com/nukopian/jdc-lab/internal/chunk"
	"github.com/nukopian/jdc-lab/internal/sections"
	"github.com/nukopian/jdc-lab/internal/view"
)

// Render shows an ad's chunks, as the sieve placed them.
func ExampleRender() {
	ad := ads.Ad{ID: "1", Title: "Driver"}
	c := chunk.Totalled(chunk.Ad{ID: ad.ID, Title: ad.Title, Chunks: []chunk.Chunk{
		{Kind: sections.Summary, PlacedBy: "nothing before it: summary by default", Use: chunk.Embed, Text: "We deliver.", Tokens: 3},
		{Kind: sections.Benefits, Heading: "Benefits", PlacedBy: `the heading "Benefits": "benefits" in headings.txt`, Use: chunk.Embed, Text: "- A pension.\n- A van.", Tokens: 5},
	}}, 8)
	if err := view.Render(os.Stdout, ad, c, view.Lost{}); err != nil {
		log.Fatal(err)
	}
	// Output:
	// ## Driver · 1
	//
	// *about 8 tokens: 8 embedded (100%), 0 unclassified (0%)*
	//
	// ### summary · embed · 3 tokens
	//
	// *placed by nothing before it: summary by default*
	//
	// We deliver.
	//
	// ### benefits · “Benefits” · embed · 5 tokens
	//
	// *placed by the heading "Benefits": "benefits" in headings.txt*
	//
	// - A pension.
	// - A van.
}
