// Command view writes a cross-section of a sample's ads in their chunked
// form, for reading by eye (see internal/view): about 20 ads, the same in
// every run, each as the chunker (internal/chunk) makes it, so the view
// and the chunk command show the same thing. Ads whose HTML is the same as
// an earlier one's are left out.
//
// Roadmap 2026-0079's sieve places each ad's lines (see internal/sieve),
// and roadmap 2026-0040's classifier what it leaves, which needs ONNX
// Runtime and the exported model (docs/SETUP.md); -classify=false runs
// the sieve without it, -learned=false without the headings it learned
// from the classifier's labels (roadmap 2026-0081), and -chunker places
// the lines by the chunker, as before the sieve.
//
// It writes OUTDIR/ads.md, and prints a summary: how the ads were chosen,
// and how many of the sample's ads have text in no section, or out of the
// ad's order, which should be none.
//
// From the lab's folder:
//
//	go run ./cmd/view [-chunker | -classify=false | -learned=false] data/ingestion/ads-20261024.jsonl data/view
//
// or, once installed with `go install ./cmd/...`, just view.
package main

import (
	"bufio"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/nukopian/jdc-lab/internal/ads"
	"github.com/nukopian/jdc-lab/internal/boilerplate"
	"github.com/nukopian/jdc-lab/internal/chunk"
	"github.com/nukopian/jdc-lab/internal/classifier"
	"github.com/nukopian/jdc-lab/internal/headings"
	"github.com/nukopian/jdc-lab/internal/sections"
	"github.com/nukopian/jdc-lab/internal/sieve"
	"github.com/nukopian/jdc-lab/internal/view"
)

// shown is how many ads the view has.
const shown = 20

func main() {
	log.SetFlags(0)
	byChunker := flag.Bool("chunker", false, "place the lines by the chunker, not roadmap 2026-0079's sieve")
	classify := flag.Bool("classify", true, "have the classifier place what the sieve leaves (roadmap 2026-0040)")
	learned := flag.Bool("learned", true, "the sieve places lines under the headings it learned from the classifier first (roadmap 2026-0081)")
	flag.Parse()
	if flag.NArg() != 2 {
		log.Fatal("usage: view [-chunker | -classify=false | -learned=false] ADS.jsonl OUTDIR")
	}
	source, dir := flag.Arg(0), flag.Arg(1)
	place := chunk.AdOf
	if !*byChunker {
		learnedHeadings, err := sieve.LearnedIf(*learned, func(s string) { log.Print("view: " + s) })
		if err != nil {
			log.Fatal(err)
		}
		o := sieve.Options{Learned: learnedHeadings}
		if *classify {
			c, err := classifier.Open()
			if err != nil {
				log.Fatalf("view: %v; or -classify=false, without it", err)
			}
			defer c.Close()
			o.Classify = c.Ranked
		}
		place = func(id, title string, ss []sections.Section, bp func(string) bool) chunk.Ad {
			a, err := o.AdOf(id, title, ss, bp)
			if err != nil {
				log.Fatal(err)
			}
			return a
		}
	}
	all, ix, dups, err := boilerplate.Read(source)
	if err != nil {
		log.Fatal(err)
	}
	places, err := chunk.PlacesOf(source)
	if err != nil {
		log.Fatal(err)
	}
	chunk.UsePlaces(places)

	// isBoilerplate says whether a text of an ad is boilerplate.
	isBoilerplate := func(a ads.Ad) func(string) bool {
		src := boilerplate.SourceOf(a)
		return func(text string) bool { return ix.Boilerplate(src, text) }
	}
	cs := make([]view.Candidate, len(all))
	lost := make([]view.Lost, len(all))
	missing, moved := 0, 0
	for i, c := range all {
		cs[i] = candidate(c, isBoilerplate(c.Ad))
		switch lost[i] = view.Missing(c.Ad.HTML, c.Sections); {
		case lost[i].Moved:
			moved++
		case lost[i].Context != "":
			missing++
		}
		cs[i].Lost = lost[i].Context != ""
	}
	picked := view.Pick(cs, shown)

	path := filepath.Join(dir, "ads.md")
	if err := write(path, all, picked, place, isBoilerplate, lost); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%d ads (%d duplicates left out); %d shown in %s\n\n", len(all), dups, len(picked), path)
	for _, why := range []struct {
		what string
		is   func(view.Candidate) bool
	}{
		{"no heading", func(c view.Candidate) bool { return c.NoHeading }},
		{"an unmapped section", func(c view.Candidate) bool { return c.Unmapped }},
		{"over half boilerplate", func(c view.Candidate) bool { return c.MostlyBoilerplate }},
		{"text lost or moved", func(c view.Candidate) bool { return c.Lost }},
	} {
		n := 0
		for _, i := range picked {
			if why.is(cs[i]) {
				n++
			}
		}
		fmt.Printf("shown with %-22s %d\n", why.what+":", n)
	}
	fmt.Printf("\nads with text in no section: %d\n", missing)
	fmt.Printf("ads with text out of order:  %d\n", moved)
}

// candidate says what makes an ad worth showing.
func candidate(c boilerplate.Divided, isBoilerplate func(string) bool) view.Candidate {
	can := view.Candidate{ID: c.Ad.ID, NoHeading: true}
	chars, boiler := 0, 0
	for _, s := range c.Sections {
		if s.Heading != "" {
			can.NoHeading = false
		}
		if s.Kind == sections.Unmapped {
			can.Unmapped = true
		}
		for _, p := range s.Parts {
			if p.Role != headings.Text {
				continue
			}
			chars += len(p.Text)
			if isBoilerplate(p.Text) {
				boiler += len(p.Text)
			}
		}
	}
	can.MostlyBoilerplate = boiler*2 > chars
	return can
}

// write writes the picked ads to path, in the order picked.
func write(path string, all []boilerplate.Divided, picked []int, place func(id, title string, ss []sections.Section, boilerplate func(string) bool) chunk.Ad, isBoilerplate func(ads.Ad) func(string) bool, lost []view.Lost) (err error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer func() {
		if cerr := f.Close(); err == nil {
			err = cerr
		}
	}()
	w := bufio.NewWriter(f)
	fmt.Fprintf(w, "# %d ads in their sections\n\n", len(picked))
	for _, i := range picked {
		a, ss := all[i].Ad, all[i].Sections
		c := place(a.ID, a.Title, ss, isBoilerplate(a))
		if err := view.Render(w, a, c, lost[i]); err != nil {
			return err
		}
	}
	return w.Flush()
}
