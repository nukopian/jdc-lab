// Command retrieval-set builds a test of retrieval from a sample's ads
// (see internal/retrieval): 5,000 of its distinct ads, chosen by a fixed
// hash of their IDs, with the texts each representation of them embeds,
// and 50 job titles as queries, with the ads relevant to each. Python
// embeds and scores them: python/bin/retrieval_eval.py.
//
// It writes OUTDIR/ads.jsonl and OUTDIR/queries.jsonl, one JSON object a
// line, and prints a summary.
//
// It also builds the test of facts as filters: every distinct ad, as a
// listing with its place and the work patterns its facts found, as
// roadmap 2026-0079's sieve places its lines (with the classifier unless
// -classify=false, and the headings it learned unless -learned=false),
// in OUTDIR/facts/ads.jsonl,
// and queries of a title with a place or a work pattern in
// OUTDIR/facts/queries.jsonl. Python ranks them both ways:
// python/bin/retrieval_facts.py.
//
// From the lab's folder:
//
//	go run ./cmd/retrieval-set data/runs/latest/ads.jsonl data/runs/latest/retrieval
//
// or, once installed with `go install ./cmd/...`, just retrieval-set.
package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/nukopian/jdc-lab/internal/boilerplate"
	"github.com/nukopian/jdc-lab/internal/chunk"
	"github.com/nukopian/jdc-lab/internal/jsonl"
	"github.com/nukopian/jdc-lab/internal/placing"
	"github.com/nukopian/jdc-lab/internal/retrieval"
	"github.com/nukopian/jdc-lab/internal/sieve"
)

// The test's size: ads in the sample, queries, and the fewest relevant
// ads a query needs.
const (
	sampled = 5000
	queries = 50
	least   = 5
)

// The test of facts' size: place queries, the fewest relevant ads one
// needs, and the most queries a title or place is in; the work patterns
// asked for, the queries each, and the fewest ads whose facts found the
// pattern a query needs.
const (
	placeQueries = 30
	placeLeast   = 5
	placeMost    = 3
	patternEach  = 4
	patternLeast = 3
)

var patterns = []string{"part time", "temporary", "contract", "hybrid", "remote"}

func main() {
	log.SetFlags(0)
	classify := flag.Bool("classify", true, "have the classifier place what the sieve leaves (roadmap 2026-0040)")
	learned := flag.Bool("learned", true, "the sieve places lines under the headings it learned from the classifier first (roadmap 2026-0081)")
	flag.Parse()
	if flag.NArg() != 2 {
		log.Fatal("usage: retrieval-set [-classify=false] [-learned=false] ADS.jsonl OUTDIR")
	}
	source, dir := flag.Arg(0), flag.Arg(1)
	o, done, err := placing.Sieve("retrieval-set", *classify, *learned)
	if err != nil {
		log.Fatalf("retrieval-set: %v", err)
	}
	defer done()
	all, ix, _, err := boilerplate.Read(source)
	if err != nil {
		log.Fatal(err)
	}
	places, err := chunk.PlacesOf(source)
	if err != nil {
		log.Fatal(err)
	}
	chunk.UsePlaces(places)

	byID := map[string]boilerplate.Divided{}
	var ids []string
	for _, d := range all {
		byID[d.Ad.ID] = d
		ids = append(ids, d.Ad.ID)
	}
	sample := retrieval.Sample(ids, sampled)
	titles := map[string]string{}
	var texts []retrieval.Texts
	for _, id := range sample {
		d := byID[id]
		src := boilerplate.SourceOf(d.Ad)
		titles[id] = d.Ad.Title
		texts = append(texts, retrieval.TextsOf(id, d.Sections, func(s string) bool { return ix.Boilerplate(src, s) }))
	}
	qs := retrieval.Queries(titles, queries, least)

	if err := os.MkdirAll(dir, 0o755); err != nil {
		log.Fatal(err)
	}
	if err := jsonl.Write(filepath.Join(dir, "ads.jsonl"), texts); err != nil {
		log.Fatal(err)
	}
	if err := jsonl.Write(filepath.Join(dir, "queries.jsonl"), qs); err != nil {
		log.Fatal(err)
	}
	relevant := 0
	for _, q := range qs {
		relevant += len(q.Relevant)
	}
	fmt.Printf("%d ads of %d, and %d queries with %d relevant ads in all, written to %s\n",
		len(texts), len(all), len(qs), relevant, dir)

	// The sieve places the ads a block at a time, so that the classifier
	// is asked of many ads' lines at once, which it batches well.
	const blockSize = 2000
	var ls []retrieval.Listing
	for start := 0; start < len(all); start += blockSize {
		ds := all[start:min(start+blockSize, len(all))]
		ids := make([]string, len(ds))
		ss := make([]sieve.Sectioned, len(ds))
		for i, d := range ds {
			ids[i], ss[i] = d.Ad.ID, sieve.Sectioned{Title: d.Ad.Title, Sections: d.Sections}
		}
		sieved, err := o.ManyAds(ids, ss)
		if err != nil {
			log.Fatal(err)
		}
		for i, d := range ds {
			src := boilerplate.SourceOf(d.Ad)
			isBoilerplate := func(s string) bool { return ix.Boilerplate(src, s) }
			place := ""
			if d.Ad.LocationCanonical != nil {
				place = *d.Ad.LocationCanonical
			}
			ls = append(ls, retrieval.ListingOf(retrieval.TextsOf(d.Ad.ID, d.Sections, isBoilerplate), d.Ad.Title, place, sieved[i]))
		}
	}
	fqs := append(retrieval.PlaceQueries(ls, placeQueries, placeLeast, placeMost),
		retrieval.PatternQueries(ls, patterns, patternEach, patternLeast)...)
	factsDir := filepath.Join(dir, "facts")
	if err := os.MkdirAll(factsDir, 0o755); err != nil {
		log.Fatal(err)
	}
	if err := jsonl.Write(filepath.Join(factsDir, "ads.jsonl"), ls); err != nil {
		log.Fatal(err)
	}
	if err := jsonl.Write(filepath.Join(factsDir, "queries.jsonl"), fqs); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%d ads, and %d queries of a title and a fact, written to %s\n", len(ls), len(fqs), factsDir)
}
