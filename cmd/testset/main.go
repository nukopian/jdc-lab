// Command testset draws the test set of roadmap 2026-0040 from a run's
// lines (see cmd/lines), and lays it out to be judged by hand.
//
// It trains the word-count classifier (internal/wordcount) on the lines
// the rules don't flag, from the ads not held back, with the rules' kinds
// as labels; says how often it agrees with the rules on the held-back
// ads' unflagged lines, a check that it learnt something; and places
// every flagged line of the held-back ads. From those it draws, for each
// of the four flags, lines where it and the rules disagree, and lines at
// random, so that the set isn't only the hard cases.
//
// Usage:
//
//	testset [-per N] [-disagree N] [-seed N] LINES OUTDIR
//
// For example:
//
//	go run ./cmd/testset data/runs/latest/lines.jsonl data/judgements
//
// It writes OUTDIR/2026-0040-test-lines.jsonl, the lines with their flag,
// the rules' kind and the classifier's, and OUTDIR/2026-0040-test.html, a
// page to judge them on, offline, which shows each line with only its
// ad's title and its heading.
package main

import (
	"bufio"
	_ "embed"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/nukopian/jdc-lab/internal/chunk"
	"github.com/nukopian/jdc-lab/internal/wordcount"
)

// A line is one of cmd/lines' records.
type line struct {
	ID      string `json:"id"`
	Ad      string `json:"ad"`
	Title   string `json:"title"`
	Held    bool   `json:"held"`
	Text    string `json:"text"`
	Heading string `json:"heading,omitempty"`
	Section string `json:"section"`
	Flag    string `json:"flag,omitempty"`
	Kind    string `json:"kind"`
	// Wordcount is the word-count classifier's kind, filled in here.
	Wordcount string `json:"wordcount,omitempty"`
}

//go:embed page.html
var page string

var flags = []string{chunk.FlagUnmapped, chunk.FlagHeader, chunk.FlagEmployer, chunk.FlagWording}

func main() {
	log.SetFlags(0)
	per := flag.Int("per", 75, "lines drawn for each flag")
	disagree := flag.Int("disagree", 50, "of those, lines where the classifier and the rules disagree")
	seed := flag.Uint64("seed", 4001, "the draw's seed")
	flag.Parse()
	if flag.NArg() != 2 {
		log.Fatal("usage: testset [-per N] [-disagree N] [-seed N] LINES OUTDIR")
	}
	var m wordcount.Model
	var check, flagged []line
	f, err := os.Open(flag.Arg(0))
	if err != nil {
		log.Fatal(err)
	}
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 1<<24)
	trained := 0
	for sc.Scan() {
		var l line
		if err := json.Unmarshal(sc.Bytes(), &l); err != nil {
			log.Fatal(err)
		}
		switch {
		case !l.Held && l.Flag == "":
			m.Add(l.Text, l.Heading, l.Kind)
			trained++
		case l.Held && l.Flag == "":
			check = append(check, l)
		case l.Held:
			flagged = append(flagged, l)
		}
	}
	if err := sc.Err(); err != nil {
		log.Fatal(err)
	}
	f.Close()

	agree := 0
	for _, l := range check {
		if m.Predict(l.Text, l.Heading) == l.Kind {
			agree++
		}
	}
	fmt.Printf("trained on %d unflagged lines; agrees with the rules on %d of %d held-back unflagged lines (%.1f%%)\n",
		trained, agree, len(check), 100*float64(agree)/float64(max(len(check), 1)))

	r := rand.New(rand.NewPCG(*seed, *seed))
	var set []line
	for _, fl := range flags {
		var differ, same []line
		for _, l := range flagged {
			if l.Flag != fl {
				continue
			}
			l.Wordcount = m.Predict(l.Text, l.Heading)
			if l.Wordcount != l.Kind {
				differ = append(differ, l)
			} else {
				same = append(same, l)
			}
		}
		r.Shuffle(len(differ), func(i, j int) { differ[i], differ[j] = differ[j], differ[i] })
		n := min(*disagree, len(differ))
		picked := differ[:n]
		rest := append(slices.Clone(differ[n:]), same...)
		r.Shuffle(len(rest), func(i, j int) { rest[i], rest[j] = rest[j], rest[i] })
		picked = append(picked, rest[:min(*per-n, len(rest))]...)
		fmt.Printf("%-9s %6d held-back lines, %6d where they disagree (%.0f%%); %d drawn\n",
			fl, len(differ)+len(same), len(differ), 100*float64(len(differ))/float64(max(len(differ)+len(same), 1)), len(picked))
		set = append(set, picked...)
	}
	r.Shuffle(len(set), func(i, j int) { set[i], set[j] = set[j], set[i] })

	out := flag.Arg(1)
	if err := writeLines(filepath.Join(out, "2026-0040-test-lines.jsonl"), set); err != nil {
		log.Fatal(err)
	}
	if err := writePage(filepath.Join(out, "2026-0040-test.html"), set); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%d lines to judge, in %s\n", len(set), out)
}

// writeLines writes the set, one line a line.
func writeLines(path string, set []line) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	enc := json.NewEncoder(f)
	enc.SetEscapeHTML(false)
	for _, l := range set {
		if err := enc.Encode(l); err != nil {
			f.Close()
			return err
		}
	}
	return f.Close()
}

// shown is what the page shows of a line: nothing of what the rules or
// the classifier made of it.
type shown struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	Heading string `json:"heading"`
	Text    string `json:"text"`
}

// writePage writes the page to judge the set on. Its data is JSON, which
// encoding/json writes with <, > and & escaped, so no text can end the
// script it's in.
func writePage(path string, set []line) error {
	ss := make([]shown, len(set))
	for i, l := range set {
		ss[i] = shown{l.ID, l.Title, l.Heading, l.Text}
	}
	data, err := json.Marshal(ss)
	if err != nil {
		return err
	}
	return os.WriteFile(path, []byte(strings.Replace(page, "@@DATA@@", string(data), 1)), 0o644)
}
