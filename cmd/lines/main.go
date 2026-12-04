// Command lines writes every line of text of a run's ads, one JSON
// object a line, with the heading of its section, the kind the rules
// gave it (one of docs/KINDS.md's eight), and the flag the rules give it
// where they're unsure: the lines a classifier is to place, and what it
// learns from (roadmap 2026-0040).
//
// Usage:
//
//	lines [-run DIR] OUT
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
	"os"
	"path/filepath"

	"github.com/nukopian/jdc-lab/internal/ads"
	"github.com/nukopian/jdc-lab/internal/blocks"
	"github.com/nukopian/jdc-lab/internal/boilerplate"
	"github.com/nukopian/jdc-lab/internal/chunk"
	"github.com/nukopian/jdc-lab/internal/headings"
	"github.com/nukopian/jdc-lab/internal/sections"
	"github.com/nukopian/jdc-lab/internal/walls"
)

// A record is one line, with its ad and its place in the ad.
type record struct {
	ID    string `json:"id"` // the ad's ID and the line's number in it, from 1: "225657272:3"
	Ad    string `json:"ad"`
	Title string `json:"title"`
	Held  bool   `json:"held"`
	chunk.Line
}

// held reports whether an ad is held back for the test set: the first byte
// of the SHA-1 of its ID even.
func held(id string) bool { return sha1.Sum([]byte(id))[0]%2 == 0 }

func main() {
	log.SetFlags(0)
	run := flag.String("run", "data/runs/latest", "the run whose ads and boilerplate to use")
	flag.Parse()
	if flag.NArg() != 1 {
		log.Fatal("usage: lines [-run DIR] OUT")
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
	for a, err := range ads.File(path) {
		if err != nil {
			log.Fatal(err)
		}
		if seen[a.ID] {
			continue
		}
		seen[a.ID] = true
		nAds++
		ss := sections.Divide(headings.Read(walls.Split(blocks.Split(a.HTML)), a.Title, a.Locations()...))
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
	if err := w.Flush(); err != nil {
		log.Fatal(err)
	}
	if err := f.Close(); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%d lines of %d ads, %d flagged, to %s\n", lines, nAds, flagged, flag.Arg(0))
}
