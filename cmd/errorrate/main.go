// Command errorrate draws roadmap 2026-0097's blind random samples, to
// say how often the chunks are wrong (see internal/errorrate): lines the
// sieve embeds and lines it leaves out, n of each, mixed on one page, and
// n of the facts the details list, on another, for the maintainer to
// judge by hand.
//
// Usage:
//
//	errorrate [-n N] [-seed N] [-name NAME] LINES CHUNKS OUTDIR
//
// LINES is a run's lines as the sieve places them (cmd/lines -sieve), and
// CHUNKS the same run's ads as chunk -json writes them. For example:
//
//	go run ./cmd/errorrate data/runs/claude/2026-0097/sieve-lines.jsonl data/runs/claude/2026-0097/chunks.jsonl data/judgements
//
// It writes, NAME being 2026-0097 unless -name says otherwise:
//
//   - OUTDIR/NAME-lines.html, the page to judge the lines on, by kind,
//     which shows only each line's ad title, heading and text;
//   - OUTDIR/NAME-lines.jsonl, the same lines as the page shows them, for
//     the Claude judge;
//   - OUTDIR/NAME-lines-key.jsonl, each line with its pool, the kind the
//     sieve gave it and the rule that did, to score the judgements against;
//
// and OUTDIR/NAME-facts.html, NAME-facts.jsonl and NAME-facts-key.jsonl,
// the same for the facts, each judged right, not the job's, or misread.
//
// The same seed draws the same samples from the same run.
package main

import (
	"flag"
	"fmt"
	"log"
	"math/rand/v2"
	"path/filepath"

	"github.com/nukopian/jdc-lab/internal/chunk"
	"github.com/nukopian/jdc-lab/internal/errorrate"
	"github.com/nukopian/jdc-lab/internal/jsonl"
	"github.com/nukopian/jdc-lab/internal/judgepage"
)

func main() {
	log.SetFlags(0)
	log.SetPrefix("errorrate: ")
	n := flag.Int("n", 100, "how many to draw from each pool, and of the facts")
	seed := flag.Uint64("seed", 20260097, "the random draw's seed")
	name := flag.String("name", "2026-0097", "the name the files written start with")
	flag.Parse()
	if flag.NArg() != 3 {
		log.Fatal("usage: errorrate [-n N] [-seed N] [-name NAME] LINES CHUNKS OUTDIR")
	}
	lines, err := jsonl.Read[errorrate.Line](flag.Arg(0))
	if err != nil {
		log.Fatal(err)
	}
	ads, err := jsonl.Read[chunk.Ad](flag.Arg(1))
	if err != nil {
		log.Fatal(err)
	}
	out := func(suffix string) string { return filepath.Join(flag.Arg(2), *name+suffix) }
	r := rand.New(rand.NewPCG(*seed, *seed))

	pools := map[string]int{}
	for _, l := range lines {
		pools[errorrate.PoolOf(l.Kind)]++
	}
	drawn := errorrate.DrawLines(lines, *n, r)
	page := make([]judgepage.Line, len(drawn))
	for i, d := range drawn {
		page[i] = d.PageLine()
	}
	must(judgepage.Write(out("-lines.html"), "Judging lines of the chunks (roadmap 2026-0097)",
		*name+"-lines", *name+"-lines-judged.jsonl", page))
	must(jsonl.Write(out("-lines.jsonl"), page))
	must(jsonl.Write(out("-lines-key.jsonl"), drawn))
	fmt.Printf("%d lines: %d embedded, %d left out, %d in the details; drew %d to %s\n",
		len(lines), pools[errorrate.Embedded], pools[errorrate.LeftOut], pools[""], len(drawn), out("-lines.html"))

	all := errorrate.FactsOf(ads, lines)
	facts := errorrate.Draw(all, *n, r)
	page = make([]judgepage.Line, len(facts))
	noLine := 0
	for i, f := range facts {
		page[i] = f.PageLine()
		if f.Line == "" {
			noLine++
		}
	}
	must(judgepage.WriteChoices(out("-facts.html"), "Judging the facts of the details (roadmap 2026-0097)",
		*name+"-facts", *name+"-facts-judged.jsonl", errorrate.FactHelp, errorrate.FactChoices, page))
	must(jsonl.Write(out("-facts.jsonl"), page))
	must(jsonl.Write(out("-facts-key.jsonl"), facts))
	fmt.Printf("%d facts in %d ads; drew %d to %s, %d with no line found\n",
		len(all), len(ads), len(facts), out("-facts.html"), noLine)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
