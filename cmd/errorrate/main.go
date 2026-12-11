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
//
// With -second, it asks the classifier's second opinion (step 5) of every
// line a known heading placed in an embedded chunk, prose or a list's
// item, which the
// classifier never sees when the sieve places lines, and prints how
// likely it finds them boilerplate, in tenths:
//
//	errorrate -second [-cut P] [-n N] [-seed N] [-name NAME] LINES OUTDIR
//
// It writes OUTDIR/NAME-second.jsonl, each such line with its
// probability of boilerplate and its likeliest kind. With -cut, it draws
// n of those whose probability is P or more, and writes
// OUTDIR/NAME-second.html, a page to judge them by kind, blind,
// NAME-second-lines.jsonl, what it shows, and NAME-second-key.jsonl;
// the page shows each line among the three before and after it in its
// ad.
//
// With -review, it takes a page's lines as it showed them, the
// maintainer's judgements and the Claude judge's, and writes
// OUTDIR/NAME-review.html, the lines on which the two differ over
// whether to embed them, each with both verdicts, to judge again, as
// neither judge is taken as right:
//
//	errorrate -review [-name NAME] PAGE MINE THEIRS OUTDIR
package main

import (
	"flag"
	"fmt"
	"log"
	"math/rand/v2"
	"path/filepath"
	"slices"

	"github.com/nukopian/jdc-lab/internal/chunk"
	"github.com/nukopian/jdc-lab/internal/classifier"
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
	second := flag.Bool("second", false, "ask the classifier's second opinion of lines a known heading placed (step 5)")
	cut := flag.Float64("cut", 0, "with -second, draw n of the lines it finds this likely boilerplate or more")
	review := flag.Bool("review", false, "write a page of the lines two judges differ on, to judge again")
	flag.Parse()
	if *review {
		if flag.NArg() != 4 {
			log.Fatal("usage: errorrate -review [-name NAME] PAGE MINE THEIRS OUTDIR")
		}
		reviewPage(flag.Arg(0), flag.Arg(1), flag.Arg(2), flag.Arg(3), *name)
		return
	}
	if *second {
		if flag.NArg() != 2 {
			log.Fatal("usage: errorrate -second [-cut P] [-n N] [-seed N] [-name NAME] LINES OUTDIR")
		}
		secondOpinion(flag.Arg(0), flag.Arg(1), *name, *cut, *n, *seed)
		return
	}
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

// secondOpinion asks the classifier of every line a known heading
// placed in an embedded chunk, writes its opinions, prints their spread,
// and with a cut above zero draws n above it to judge.
func secondOpinion(linesPath, outDir, name string, cut float64, n int, seed uint64) {
	lines, err := jsonl.Read[errorrate.Line](linesPath)
	if err != nil {
		log.Fatal(err)
	}
	var headed []errorrate.Line
	var at []int // each headed line's place in lines
	for i, l := range lines {
		if errorrate.Headed(l) {
			headed = append(headed, l)
			at = append(at, i)
		}
	}
	c, err := classifier.Open()
	if err != nil {
		log.Fatal(err)
	}
	defer classifier.Stop()
	defer c.Close()
	boiler := slices.Index(c.Labels, "boilerplate")
	if boiler < 0 {
		log.Fatalf("the classifier has no boilerplate among its kinds, %v", c.Labels)
	}
	ps := make([]classifier.Pair, len(headed))
	for i, l := range headed {
		ps[i] = classifier.Pair{Heading: l.Heading, Text: l.Text}
	}
	logits, err := c.Logits(ps)
	if err != nil {
		log.Fatal(err)
	}
	opinions := make([]errorrate.Opinion, len(headed))
	for i, l := range headed {
		p := errorrate.Probs(logits[i])
		opinions[i] = errorrate.Opinion{Line: l, Boilerplate: p[boiler], Likeliest: c.Labels[argmax(p)],
			Around: errorrate.Around(lines, at[i], 3)}
	}
	out := func(suffix string) string { return filepath.Join(outDir, name+suffix) }
	must(jsonl.Write(out("-second.jsonl"), opinions))
	fmt.Printf("%d lines a known heading placed in an embedded chunk, prose and list items, of %d lines; to %s\n", len(headed), len(lines), out("-second.jsonl"))
	fmt.Println("p(boilerplate)  lines  at least this")
	spread, above := errorrate.Spread(opinions), 0
	for i := 9; i >= 0; i-- {
		above += spread[i]
		fmt.Printf("%.1f to %.1f %10d %10d\n", float64(i)/10, float64(i+1)/10, spread[i], above)
	}
	if cut <= 0 {
		return
	}
	pool := errorrate.Above(opinions, cut)
	drawn := errorrate.Draw(pool, n, rand.New(rand.NewPCG(seed, seed)))
	page := make([]judgepage.Line, len(drawn))
	for i, o := range drawn {
		page[i] = judgepage.Line{ID: o.ID, Title: o.Title, Heading: o.Heading, Text: o.Text,
			Context: o.Around, Label: "Around it in the ad, the line marked >>"}
	}
	must(judgepage.Write(out("-second.html"), "Judging lines under a job's heading (roadmap 2026-0097, step 5)",
		name+"-second", name+"-second-judged.jsonl", page))
	must(jsonl.Write(out("-second-lines.jsonl"), page))
	must(jsonl.Write(out("-second-key.jsonl"), drawn))
	fmt.Printf("%d lines at %.2f or more; drew %d to %s\n", len(pool), cut, len(drawn), out("-second.html"))
}

// argmax returns the place of the largest of ps.
func argmax(ps []float64) int {
	best := 0
	for i, p := range ps {
		if p > ps[best] {
			best = i
		}
	}
	return best
}

// reviewPage writes the page of lines two judges differ on.
func reviewPage(pagePath, minePath, theirsPath, outDir, name string) {
	page, err := jsonl.Read[judgepage.Line](pagePath)
	if err != nil {
		log.Fatal(err)
	}
	byID := func(path string) map[string]errorrate.Verdict {
		vs, err := jsonl.Read[errorrate.Verdict](path)
		if err != nil {
			log.Fatal(err)
		}
		m := make(map[string]errorrate.Verdict, len(vs))
		for _, v := range vs {
			m[v.ID] = v
		}
		return m
	}
	again := errorrate.Disagreements(page, byID(minePath), byID(theirsPath))
	out := filepath.Join(outDir, name+"-review.html")
	must(judgepage.Write(out, "Judging again where two judges differ (roadmap 2026-0097)",
		name+"-review", name+"-review-judged.jsonl", again))
	fmt.Printf("%d of %d lines judged differently, embedded or not; to %s\n", len(again), len(page), out)
}
