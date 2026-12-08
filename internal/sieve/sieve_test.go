package sieve

import (
	"testing"

	"github.com/nukopian/jdc-lab/internal/ads"
	"github.com/nukopian/jdc-lab/internal/chunk"
)

const html = `<p>We're hiring a welder in Leeds.</p>
<p><b>Requirements</b></p>
<ul><li>Coded welding</li><li>A forklift licence</li></ul>
<p><b>Salary</b>: £30,000</p>`

func TestEveryLineUncategorisedInOrder(t *testing.T) {
	a := OfAd(ads.Ad{ID: "1", Title: "Welder", HTML: html}, func(string) bool { return false })
	if len(a.Chunks) != 2 || a.Chunks[0].Kind != chunk.Title || a.Chunks[1].Kind != Uncategorised {
		t.Fatalf("chunks %+v, want the title, then one uncategorised", a.Chunks)
	}
	c := a.Chunks[1]
	want := "We're hiring a welder in Leeds.\nRequirements\n- Coded welding\n- A forklift licence\n"
	if len(c.Text) < len(want) || c.Text[:len(want)] != want {
		t.Errorf("text %q, want it to open %q", c.Text, want)
	}
	if c.Use != chunk.LeaveOut || c.Unmapped != c.Tokens || c.Tokens == 0 {
		t.Errorf("chunk %+v, want it left out, its every token counted as unplaced", c)
	}
	if a.Unclassified != c.Tokens || a.Embedded != a.Chunks[0].Tokens {
		t.Errorf("totals: embedded %d, unclassified %d; want the title's %d and the chunk's %d", a.Embedded, a.Unclassified, a.Chunks[0].Tokens, c.Tokens)
	}
}

func TestSameSectionsAndTotalAsTheChunker(t *testing.T) {
	a := ads.Ad{ID: "1", Title: "Welder", HTML: html}
	none := func(string) bool { return false }
	s, c := OfAd(a, none), chunk.OfAd(a, none)
	if s.Tokens != c.Tokens {
		t.Errorf("the sieve's ad is %d tokens, the chunker's %d: they share the stages before placement", s.Tokens, c.Tokens)
	}
}

func TestNoLinesNoChunk(t *testing.T) {
	if cs := Of(nil); cs != nil {
		t.Errorf("Of(nil) = %+v, want none", cs)
	}
}
