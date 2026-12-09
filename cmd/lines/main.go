// Command lines writes every line of text of a run's ads, one JSON
// object a line, with the heading of its section, the kind the rules
// gave it (one of docs/KINDS.md's eight), and the flag the rules give it
// where they're unsure: the lines a classifier is to place, and what it
// learns from (roadmap 2026-0040).
//
// With -sieve, it writes the lines as roadmap 2026-0079's sieve places
// them (see internal/sieve), with the rule that placed each, and counts
// them by kind and rule; with -sentences too, a paragraph of sentences
// sentence by sentence (D14), each ID the paragraph's and the sentence's,
// "225657272:3.2". With -sieve, what the sieve leaves is placed by
// roadmap 2026-0040's classifier, run from Go (see internal/classifier),
// which needs ONNX Runtime and the exported model (docs/SETUP.md), unless
// -classify=false; the lines under the headings it learned from the
// classifier's labels it places first, unless -learned=false (roadmap
// 2026-0081).
//
// Usage:
//
//	lines [-run DIR] [-sieve [-sentences] [-classify=false]] OUT
//
// For example:
//
//	go run ./cmd/lines data/runs/latest/lines.jsonl
//
// Each ad is read once, the first of its ID. An ad is held back, for the
// test set alone, when the first byte of the SHA-1 of its ID is even.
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
	"github.com/nukopian/jdc-lab/internal/boilerplate"
	"github.com/nukopian/jdc-lab/internal/chunk"
	"github.com/nukopian/jdc-lab/internal/classifier"
	"github.com/nukopian/jdc-lab/internal/headings"
	"github.com/nukopian/jdc-lab/internal/sieve"
)

// A record is one line, with its ad and its place in the ad.
type record struct {
	ID    string `json:"id"` // the ad's ID and the line's number in it, from 1: "225657272:3"
	Ad    string `json:"ad"`
	Title string `json:"title"`
	Held  bool   `json:"held"`
	chunk.Line
}

// A sieved is one line as the sieve places it.
type sieved struct {
	ID    string `json:"id"`
	Ad    string `json:"ad"`
	Title string `json:"title"`
	Held  bool   `json:"held"`
	sieve.Line
}

// held reports whether an ad is held back for the test set: the first byte
// of the SHA-1 of its ID even.
func held(id string) bool { return sha1.Sum([]byte(id))[0]%2 == 0 }

func main() {
	log.SetFlags(0)
	run := flag.String("run", "data/runs/latest", "the run whose ads and boilerplate to use")
	bySieve := flag.Bool("sieve", false, "the lines as roadmap 2026-0079's sieve places them")
	bySentence := flag.Bool("sentences", false, "with -sieve, a paragraph of sentences placed sentence by sentence (D14)")
	classify := flag.Bool("classify", true, "with -sieve, what it leaves placed by the classifier (roadmap 2026-0040)")
	learned := flag.Bool("learned", true, "the sieve places lines under the headings it learned from the classifier first (roadmap 2026-0081)")
	flag.Parse()
	if flag.NArg() != 1 || *bySentence && !*bySieve {
		log.Fatal("usage: lines [-run DIR] [-sieve [-sentences] [-classify=false]] OUT")
	}
	learnedHeadings, err := sieve.LearnedIf(*learned, func(s string) { log.Print("lines: " + s) })
	if err != nil {
		log.Fatal(err)
	}
	o := sieve.Options{Sentences: *bySentence, Learned: learnedHeadings}
	if *bySieve && *classify {
		c, err := classifier.Open()
		if err != nil {
			log.Fatalf("lines: %v; or -classify=false, without it", err)
		}
		defer c.Close()
		o.Classify = c.Ranked
	}
	verdicts, err := boilerplate.Verdicts(filepath.Join(*run, "boilerplate", "repeated.tsv"))
	if err != nil {
		log.Fatal(err)
	}
	isBoilerplate := func(s string) bool { return verdicts[headings.Key(s)] }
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
	nAds, lines, flagged := 0, 0, 0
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
				r := sieved{ID: id, Ad: a.ID, Title: a.Title, Held: held(a.ID), Line: l}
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
		ss := chunk.SectionsOf(a)
		if *bySieve {
			block = append(block, a)
			sectioned = append(sectioned, sieve.Sectioned{Title: a.Title, Sections: ss})
			if len(block) == blockSize {
				flush()
			}
			continue
		}
		cs := chunk.AdOf(a.ID, a.Title, ss, isBoilerplate).Chunks
		for n, l := range chunk.Lines(ss, cs, a.Title) {
			r := record{ID: fmt.Sprintf("%s:%d", a.ID, n+1), Ad: a.ID, Title: a.Title, Held: held(a.ID), Line: l}
			if err := enc.Encode(r); err != nil {
				log.Fatal(err)
			}
			lines++
			if l.Flag != "" {
				flagged++
			}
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
	if *bySieve {
		fmt.Printf("%d lines of %d ads, by the sieve, to %s\n", lines, nAds, flag.Arg(0))
		keys := slices.Sorted(maps.Keys(byRule))
		for _, k := range keys {
			kind, by, _ := strings.Cut(k, "\t")
			fmt.Printf("%8d  %-14s %s\n", byRule[k], kind, by)
		}
		return
	}
	fmt.Printf("%d lines of %d ads, %d flagged, to %s\n", lines, nAds, flagged, flag.Arg(0))
}
