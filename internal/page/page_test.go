package page

import (
	"strings"
	"testing"

	"github.com/nukopian/jdc-lab/internal/ads"
	"github.com/nukopian/jdc-lab/internal/chunk"
	"github.com/nukopian/jdc-lab/internal/sections"
)

func TestPosted(t *testing.T) {
	for in, want := range map[string]string{
		`<p class="x" onclick="evil()">Hi <b>there</b></p>`:     `<p>Hi <b>there</b></p>`,
		`<script>alert(1)</script><p>Text</p>`:                  `<p>Text</p>`,
		`<style>p { color: red }</style><a href="x">a link</a>`: `a link`,
		`<p>5 &lt; 6 &amp; <img src=x onerror=y>more</p>`:       `<p>5 &lt; 6 &amp; more</p>`,
		`Line one<br/>Line two`:                                 `Line one<br>Line two`,
	} {
		if got := string(Posted(in)); got != want {
			t.Errorf("Posted(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestWrite(t *testing.T) {
	c := chunk.Ad{ID: "1", Title: "Driver", Tokens: 20, Chunks: []chunk.Chunk{
		{Kind: sections.Summary, Use: chunk.Embed, Text: "We <deliver> parcels.", Tokens: 12, PlacedBy: "nothing before it"},
		{Kind: chunk.Boilerplate, Use: chunk.LeaveOut, Text: "summary: Apply now", Tokens: 8, PlacedBy: "found as boilerplate"},
	}}
	var b strings.Builder
	if err := Write(&b, Ad{Ad: ads.Ad{ID: "1", Title: "Driver", HTML: "<p>We deliver</p>"}, Chunks: c, Why: "a short ad"}, "Before and after"); err != nil {
		t.Fatal(err)
	}
	page := b.String()
	for _, want := range []string{
		`We &lt;deliver&gt; parcels.`, // the chunk's text, escaped
		`<span class="from">summary</span> Apply now`,
		`embedded 12 (60%)`, `boilerplate 8 (40%)`, `its chunks, about 20:`,
		`<div class="ad written"><p>We deliver</p></div>`,
		`a short ad`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("page lacks %q", want)
		}
	}
	b.Reset()
	if err := WriteIndex(&b, "Before and after", []Entry{{Ad: Ad{Ad: ads.Ad{ID: "1", Title: "Driver"}, Chunks: c}, File: "1.html"}}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(b.String(), `<a href="1.html">Driver</a>`) || !strings.Contains(b.String(), "width: 60%") {
		t.Errorf("index lacks the ad's link or its bar:\n%s", b.String())
	}
}

// Shares are rounded so they add up to 100.
func TestPercents(t *testing.T) {
	got := percents(Shares{1, 1, 3, 3})
	if sum := got[0] + got[1] + got[2] + got[3]; sum != 100 {
		t.Errorf("percents = %v, adding up to %d", got, sum)
	}
	if got := percents(Shares{}); got != [4]int{} {
		t.Errorf("percents of nothing = %v", got)
	}
}

// A page links back to index.html, as the pages cmd/chunk writes do, or
// wherever its Home says, as a service's pages link to its search.
func TestWriteHome(t *testing.T) {
	a := Ad{Ad: ads.Ad{ID: "1", Title: "Driver", HTML: "<p>We deliver</p>"}}
	for home, want := range map[string]string{"": `<a href="index.html">`, "/?q=driver": `<a href="/?q=driver">`} {
		a.Home = home
		var b strings.Builder
		if err := Write(&b, a, "Ads"); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(b.String(), want) {
			t.Errorf("Home %q: page lacks %s", home, want)
		}
	}
}

// Behind the ad as written, a tab shows it as its normalised job
// description: the title, then the summary as paragraphs with no heading,
// then each other part under its kind's name alone, not the ad's own
// heading, which the part's text doesn't repeat (roadmap 2026-0073); the
// role under its name too, to set it apart from the summary, but with no
// summary, none, taking the summary's place (the maintainer, 2026-12-08).
func TestWriteNormalised(t *testing.T) {
	c := chunk.Ad{ID: "1", Title: "Driver", Normalised: []chunk.Part{
		{Kind: chunk.Title, Text: "Driver"},
		{Kind: sections.Summary, Text: "We <deliver> parcels."},
		{Kind: sections.Role, Heading: "The Role", Text: "The Role\nDriving a van."},
		{Kind: sections.Requirements, Heading: "About You", Text: "About You\n- A licence"},
	}}
	var b strings.Builder
	if err := Write(&b, Ad{Ad: ads.Ad{ID: "1", Title: "Driver", HTML: "<p>We deliver</p>"}, Chunks: c}, "Ads"); err != nil {
		t.Fatal(err)
	}
	page := b.String()
	for _, want := range []string{
		`<input type="radio" name="view" id="written" class="switch" checked>`,
		`<label for="written">As written</label>`,
		`<label for="normalised">Normalised</label>`,
		`<div class="ad written"><p>We deliver</p></div>`,
		`<h3 class="title">Driver</h3>`,
		`<p>We &lt;deliver&gt; parcels.</p>`,
		`<p>Driving a van.</p>`,
		`<h4><span class="kind">requirements</span></h4>`,
		`<p class="item">A licence</p>`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("page lacks %q", want)
		}
	}
	if strings.Contains(page, "About You") || strings.Contains(page, "The Role") {
		t.Errorf("page shows the ad's own heading in the normalised description")
	}
	if strings.Contains(page, `<span class="kind">summary</span>`) {
		t.Errorf("the summary has a heading in the normalised description")
	}
	if !strings.Contains(page, `<h4><span class="kind">role</span></h4>`) {
		t.Errorf("the role, after a summary, has no heading in the normalised description")
	}

	// With no summary, the role takes its place, with no heading.
	c.Normalised = append(c.Normalised[:1:1], c.Normalised[2:]...)
	b.Reset()
	if err := Write(&b, Ad{Ad: ads.Ad{ID: "1", Title: "Driver", HTML: "<p>We deliver</p>"}, Chunks: c}, "Ads"); err != nil {
		t.Fatal(err)
	}
	if page := b.String(); strings.Contains(page, `<span class="kind">role</span></h4>`) || !strings.Contains(page, `<p>Driving a van.</p>`) {
		t.Errorf("with no summary, the role has a heading, or is gone")
	}
}

// A chunk's title is its kind alone: what placed it, its heading among
// it, is said a line below.
func TestChunkTitle(t *testing.T) {
	c := chunk.Ad{ID: "1", Title: "Driver", Chunks: []chunk.Chunk{
		{Kind: sections.Role, Heading: "The Role", Use: chunk.Embed, Text: "Drive the van.", Tokens: 4, PlacedBy: `the heading "The Role": "the role" in headings.txt`},
	}}
	var b strings.Builder
	if err := Write(&b, Ad{Ad: ads.Ad{ID: "1", Title: "Driver"}, Chunks: c}, "Ads"); err != nil {
		t.Fatal(err)
	}
	page := b.String()
	if !strings.Contains(page, `<h3><span class="kind">role</span></h3>`) {
		t.Errorf("the chunk's title isn't its kind alone")
	}
	if !strings.Contains(page, `placed by the heading &#34;The Role&#34;`) {
		t.Errorf("what placed the chunk isn't said")
	}
}

// With the sieve's chunks too, the page shows both placements in tabs,
// the sieve's first and chosen, each with its chunks, its normalised
// description and its shares (roadmap 2026-0079, D11).
func TestWriteBothPlacements(t *testing.T) {
	chunker := chunk.Ad{ID: "1", Title: "Driver", Tokens: 4, Chunks: []chunk.Chunk{
		{Kind: sections.Summary, Use: chunk.Embed, Text: "By the chunker", Tokens: 3, PlacedBy: "the chunker's rule"},
	}, Normalised: []chunk.Part{{Kind: sections.Summary, Text: "The chunker summary."}}}
	sieved := chunk.Ad{ID: "1", Title: "Driver", Tokens: 4, Chunks: []chunk.Chunk{
		{Kind: sections.Summary, Use: chunk.Embed, Text: "By the sieve", Tokens: 3, PlacedBy: "the sieve: its rule"},
	}, Normalised: []chunk.Part{{Kind: sections.Summary, Text: "The sieve summary."}}}
	var b strings.Builder
	if err := Write(&b, Ad{Ad: ads.Ad{ID: "1", Title: "Driver", HTML: "<p>We deliver</p>"}, Chunks: chunker, Sieved: &sieved}, "Ads"); err != nil {
		t.Fatal(err)
	}
	page := b.String()
	for _, want := range []string{
		`<input type="radio" name="by" id="by-sieve" class="switch" checked>`,
		`<input type="radio" name="by" id="by-chunker" class="switch">`,
		`<label for="by-sieve">By the sieve</label>`,
		`<label for="by-chunker">By the chunker</label>`,
		`<div class="placed-by by-sieve">`,
		`<div class="placed-by by-chunker">`,
		`<p>By the sieve</p>`,
		`<p>By the chunker</p>`,
		`<div class="ad normalised by-sieve">`,
		`<p>The sieve summary.</p>`,
		`<p>The chunker summary.</p>`,
		`<div class="per by-sieve">`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("page lacks %q", want)
		}
	}
	if strings.Index(page, `label for="by-sieve"`) > strings.Index(page, `label for="by-chunker"`) {
		t.Error("the chunker's tab comes first, want the sieve's")
	}
	if strings.Contains(page, "<h2>As chunks</h2>") {
		t.Error("a page of two placements has the one placement's heading, want tabs")
	}
}

// Without the sieve's chunks, the page shows the chunker's alone, under
// its heading, with no tabs to choose between them.
func TestWriteOnePlacement(t *testing.T) {
	var b strings.Builder
	if err := Write(&b, Ad{Ad: ads.Ad{ID: "1", Title: "Driver"}, Chunks: chunk.Ad{ID: "1"}}, "Ads"); err != nil {
		t.Fatal(err)
	}
	page := b.String()
	if !strings.Contains(page, "<h2>As chunks</h2>") || strings.Contains(page, `label for="by-`) {
		t.Error("a page of the chunker's placement alone has tabs, want its heading")
	}
	if !strings.Contains(page, `<input type="radio" name="by" id="by-chunker" class="switch" checked>`) {
		t.Error("the chunker's placement isn't chosen, so its chunks wouldn't show")
	}
}

// A blank line between two lines of text shows as a gap; those around a
// subheading are its own (the maintainer, 2026-12-10).
func TestABlankLineShowsAsAGap(t *testing.T) {
	got := lines(chunk.Chunk{Kind: "role", Text: "Responsibilities\n\n- Stock\n\nUndertake the job as follows:\n- Achieves results"})
	gaps := 0
	for _, l := range got {
		if l.Gap {
			gaps++
		}
	}
	if gaps != 1 || !got[0].Sub {
		t.Errorf("got %+v", got)
	}
}
