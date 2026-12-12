// Command lines writes every line of text of a run's ads, one JSON
// object a line, as roadmap 2026-0079's sieve places them (see
// internal/sieve): with the heading of its section, the kind the sieve
// gave it and the rule that placed it; and it counts them by kind and
// rule. With -sentences, a paragraph of sentences is placed sentence by
// sentence (D14), each ID the paragraph's and the sentence's,
// "225657272:3.2". What the sieve leaves is placed by roadmap 2026-0040's
// classifier, run from Go (see internal/classifier), which needs ONNX
// Runtime and the exported model (docs/SETUP.md), unless -classify=false;
// the lines under the headings it learned from the classifier's labels it
// places first, unless -learned=false (roadmap 2026-0081).
//
// Usage:
//
//	lines [-run DIR] [-sentences] [-classify=false] [-learned=false] OUT
//
// For example:
//
//	go run ./cmd/lines data/runs/latest/sieve-lines.jsonl
//
// Each ad is read once, the first of its ID. An ad is held back, for
// testing alone, when the first byte of the SHA-1 of its ID is even.
package main

import (
	"bufio"
	"crypto/sha1"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/nukopian/jdc-lab/internal/ads"
	"github.com/nukopian/jdc-lab/internal/chunk"
	"github.com/nukopian/jdc-lab/internal/placing"
	"github.com/nukopian/jdc-lab/internal/sieve"
)

// A sieved is one line as the sieve places it, with its ad and its
// place in the ad.
type sieved struct {
	ID    string `json:"id"` // the ad's ID and the line's number in it, from 1: "225657272:3"
	Ad    string `json:"ad"`
	Title string `json:"title"`
	Held  bool   `json:"held"`
	Item  bool   `json:"item,omitempty"` // a list's item, not prose
	sieve.Line
}

// held reports whether an ad is held back for the test set: the first byte
// of the SHA-1 of its ID even.
func held(id string) bool { return sha1.Sum([]byte(id))[0]%2 == 0 }

func main() {
	log.SetFlags(0)
	run := flag.String("run", "data/runs/latest", "the run whose ads to use")
	bySentence := flag.Bool("sentences", false, "a paragraph of sentences placed sentence by sentence (D14)")
	classify := flag.Bool("classify", true, "what the sieve leaves placed by the classifier (roadmap 2026-0040)")
	learned := flag.Bool("learned", true, "the sieve places lines under the headings it learned from the classifier first (roadmap 2026-0081)")
	flag.Parse()
	if flag.NArg() != 1 {
		log.Fatal("usage: lines [-run DIR] [-sentences] [-classify=false] [-learned=false] OUT")
	}
	o, done, err := placing.Sieve("lines", *classify, *learned)
	if err != nil {
		log.Fatalf("lines: %v", err)
	}
	defer done()
	o.Sentences = *bySentence
	path := filepath.Join(*run, "ads.jsonl")
	places, err := chunk.PlacesOf(path)
	if err != nil {
		log.Fatal(err)
	}
	chunk.UsePlaces(places)

	f, err := os.Create(flag.Arg(0))
	if err != nil {
		log.Fatal(err)
	}
	w := bufio.NewWriter(f)
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	seen := map[string]bool{}
	nAds, lines := 0, 0
	byRule := map[string]int{}
	// The sieve places ads a block at a time, so that the classifier is
	// asked of many ads' lines at once, which it batches well.
	const blockSize = 2000
	var block []ads.Ad
	var sectioned []sieve.Sectioned
	flush := func() {
		lss, err := o.ManyLines(sectioned)
		if err != nil {
			log.Fatal(err)
		}
		for i, a := range block {
			for _, l := range lss[i] {
				id := fmt.Sprintf("%s:%d", a.ID, l.Part()+1)
				if l.Sentence > 0 {
					id += fmt.Sprintf(".%d", l.Sentence)
				}
				r := sieved{ID: id, Ad: a.ID, Title: a.Title, Held: held(a.ID), Item: l.Item(), Line: l}
				if err := enc.Encode(r); err != nil {
					log.Fatal(err)
				}
				lines++
				byRule[string(l.Kind)+"\t"+l.By]++
			}
		}
		block, sectioned = block[:0], sectioned[:0]
	}
	for a, err := range ads.File(path) {
		if err != nil {
			log.Fatal(err)
		}
		if seen[a.ID] {
			continue
		}
		seen[a.ID] = true
		nAds++
		block = append(block, a)
		sectioned = append(sectioned, sieve.Sectioned{Title: a.Title, Sections: chunk.SectionsOf(a)})
		if len(block) == blockSize {
			flush()
		}
	}
	if len(block) > 0 {
		flush()
	}
	if err := w.Flush(); err != nil {
		log.Fatal(err)
	}
	if err := f.Close(); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%d lines of %d ads, by the sieve, to %s\n", lines, nAds, flag.Arg(0))
	for _, k := range slices.Sorted(maps.Keys(byRule)) {
		kind, by, _ := strings.Cut(k, "\t")
		fmt.Printf("%8d  %-14s %s\n", byRule[k], kind, by)
	}
}
