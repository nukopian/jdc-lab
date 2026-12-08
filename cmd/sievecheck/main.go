// Command sievecheck draws lines where roadmap 2026-0079's sieve and the
// chunker place a line differently, for the maintainer to judge by hand,
// blind to both, and lays them out on a page (internal/judgepage).
//
// It reads a run's lines as the chunker places them and as the sieve
// does (cmd/lines, and cmd/lines -sieve), compares them in six kinds
// (internal/score), and takes the commonest differences, kind against
// kind. From each it draws per lines: half of them, where it can, lines
// the Claude judge has judged already (-claude), so that the two
// judgements can be compared, and the rest lines no one has.
//
// With -sentences, it compares the sieve by paragraph with the sieve by
// sentence (D14) instead: from the commonest changes, a paragraph's kind
// to one of its sentences', it draws per sentences, each shown with its
// paragraph, to judge whether the sentence's kind or the paragraph's is
// right, and writes OUTDIR/NAME-lines.jsonl and OUTDIR/NAME.html, NAME
// 2026-0079-sentences unless -name says otherwise.
//
// Usage:
//
//	sievecheck [-pairs N] [-per N] [-seed N] [-claude FILES] CHUNKER SIEVE OUTDIR
//	sievecheck -sentences [-name NAME] [-pairs N] [-per N] [-seed N] PARAGRAPHS SENTENCES OUTDIR
//
// For example:
//
//	go run ./cmd/sievecheck -claude data/runs/claude/2026-0079/headings-verdicts.jsonl,data/runs/claude/2026-0079/subject-verdicts.jsonl data/runs/latest/lines.jsonl data/runs/claude/sieve-lines.jsonl data/judgements
//
// It writes OUTDIR/2026-0079-check-lines.jsonl, the lines with both
// kinds and the Claude judge's, to score the judgements against, and
// OUTDIR/2026-0079-check.html, the page, which shows none of them.
package main

import (
	"cmp"
	"flag"
	"fmt"
	"log"
	"math/rand/v2"
	"path/filepath"
	"slices"
	"strings"

	"github.com/nukopian/jdc-lab/internal/jsonl"
	"github.com/nukopian/jdc-lab/internal/judgepage"
	"github.com/nukopian/jdc-lab/internal/score"
)

// A line is one of cmd/lines' records, as the chunker or the sieve
// placed it.
type line struct {
	ID      string `json:"id"`
	Ad      string `json:"ad"`
	Title   string `json:"title"`
	Text    string `json:"text"`
	Heading string `json:"heading,omitempty"`
	Kind    string `json:"kind"`
	By      string `json:"by,omitempty"`
}

// A drawn line is a line to judge, with what each placed it as.
type drawn struct {
	ID      string `json:"id"`
	Ad      string `json:"ad"`
	Title   string `json:"title"`
	Heading string `json:"heading,omitempty"`
	Text    string `json:"text"`
	Sieve   string `json:"sieve"`
	By      string `json:"by,omitempty"` // the sieve's rule
	Chunker string `json:"chunker"`      // in six kinds
	Claude  string `json:"claude,omitempty"`
}

// placed are the kinds both give; a line the sieve leaves for the
// classifier isn't a difference to judge yet.
var placed = map[string]bool{"summary": true, "role": true, "requirements": true, "benefits": true, "details": true, "boilerplate": true}

type label struct {
	ID   string `json:"id"`
	Kind string `json:"kind"`
}

func main() {
	log.SetFlags(0)
	pairs := flag.Int("pairs", 5, "the commonest differences to draw from")
	per := flag.Int("per", 20, "lines to draw from each")
	seed := flag.Uint64("seed", 4085, "the draw's seed")
	claude := flag.String("claude", "", "the Claude judge's verdicts, files separated by commas, a later file's verdict winning")
	bySentence := flag.Bool("sentences", false, "compare the sieve by paragraph with the sieve by sentence (D14)")
	name := flag.String("name", "2026-0079-sentences", "with -sentences, the name of the files written, and of the page's judgements")
	flag.Parse()
	if flag.NArg() != 3 {
		log.Fatal("usage: sievecheck [-pairs N] [-per N] [-seed N] [-claude FILES] CHUNKER SIEVE OUTDIR")
	}
	if *bySentence {
		if err := sentences(flag.Arg(0), flag.Arg(1), flag.Arg(2), *name, *pairs, *per, *seed); err != nil {
			log.Fatal(err)
		}
		return
	}
	chunker, err := jsonl.Read[line](flag.Arg(0))
	if err != nil {
		log.Fatal(err)
	}
	sieve, err := jsonl.Read[line](flag.Arg(1))
	if err != nil {
		log.Fatal(err)
	}
	judged := map[string]string{}
	if *claude != "" {
		for path := range strings.SplitSeq(*claude, ",") {
			ls, err := jsonl.Read[label](path)
			if err != nil {
				log.Fatal(err)
			}
			for _, l := range ls {
				judged[l.ID] = l.Kind
			}
		}
	}
	set, counts := draw(chunker, sieve, judged, *pairs, *per, rand.New(rand.NewPCG(*seed, *seed)))
	out := flag.Arg(2)
	if err := jsonl.Write(filepath.Join(out, "2026-0079-check-lines.jsonl"), set); err != nil {
		log.Fatal(err)
	}
	ls := make([]judgepage.Line, len(set))
	for i, d := range set {
		ls[i] = judgepage.Line{ID: d.ID, Title: d.Title, Heading: d.Heading, Text: d.Text}
	}
	if err := judgepage.Write(filepath.Join(out, "2026-0079-check.html"), "Judging where the sieve and the chunker differ",
		"jdc-2026-0079-check", "2026-0079-check.jsonl", ls); err != nil {
		log.Fatal(err)
	}
	for _, c := range counts {
		fmt.Printf("%-13s against %-13s %6d lines\n", c.sieve, c.chunker, c.n)
	}
	fmt.Printf("%d lines to judge, in %s\n", len(set), out)
}

// A difference is a pair of kinds, the sieve's and the chunker's, and
// how many lines are placed so.
type difference struct {
	sieve, chunker string
	n              int
}

// draw takes, from the pairs commonest differences in six kinds, per
// lines each: half of them, where there are enough, lines judged has a
// verdict for, the rest lines it hasn't. The set comes shuffled.
func draw(chunker, sieve []line, judged map[string]string, pairs, per int, r *rand.Rand) ([]drawn, []difference) {
	byID := make(map[string]line, len(chunker))
	for _, l := range chunker {
		byID[l.ID] = l
	}
	pools := map[[2]string][]drawn{}
	for _, s := range sieve {
		c, ok := byID[s.ID]
		if !ok || !placed[s.Kind] {
			continue
		}
		ck := score.Six(c.Kind)
		if ck == s.Kind {
			continue
		}
		k := [2]string{s.Kind, ck}
		pools[k] = append(pools[k], drawn{ID: s.ID, Ad: s.Ad, Title: s.Title, Heading: s.Heading, Text: s.Text,
			Sieve: s.Kind, By: s.By, Chunker: ck, Claude: judged[s.ID]})
	}
	var diffs []difference
	for k, ls := range pools {
		diffs = append(diffs, difference{k[0], k[1], len(ls)})
	}
	slices.SortFunc(diffs, func(a, b difference) int {
		return cmp.Or(cmp.Compare(b.n, a.n), cmp.Compare(a.sieve, b.sieve), cmp.Compare(a.chunker, b.chunker))
	})
	diffs = diffs[:min(pairs, len(diffs))]
	var set []drawn
	for _, d := range diffs {
		var seen, fresh []drawn
		for _, l := range pools[[2]string{d.sieve, d.chunker}] {
			if l.Claude != "" {
				seen = append(seen, l)
			} else {
				fresh = append(fresh, l)
			}
		}
		r.Shuffle(len(seen), func(i, j int) { seen[i], seen[j] = seen[j], seen[i] })
		r.Shuffle(len(fresh), func(i, j int) { fresh[i], fresh[j] = fresh[j], fresh[i] })
		take := min(per/2, len(seen))
		set = append(set, seen[:take]...)
		set = append(set, fresh[:min(per-take, len(fresh))]...)
	}
	r.Shuffle(len(set), func(i, j int) { set[i], set[j] = set[j], set[i] })
	return set, diffs
}

// A sentence is a sentence to judge: what the sieve gave it, and what it
// gave its paragraph whole.
type sentence struct {
	ID        string `json:"id"`
	Ad        string `json:"ad"`
	Title     string `json:"title"`
	Heading   string `json:"heading,omitempty"`
	Text      string `json:"text"`
	Paragraph string `json:"paragraph"` // the paragraph's text
	Sentence  string `json:"sentence"`  // the sentence's kind
	By        string `json:"by,omitempty"`
	Whole     string `json:"whole"` // the paragraph's kind
}

// paragraphOf returns the ID of the paragraph a sentence's ID names:
// "225657272:3.2" is of "225657272:3". An ad's own ID can hold a dot.
func paragraphOf(id string) string {
	at := strings.LastIndexByte(id, ':') + 1
	n, _, _ := strings.Cut(id[at:], ".")
	return id[:at] + n
}

// sentences draws the sentences to judge, and writes them and their page.
func sentences(paragraphs, sentencesPath, out, name string, pairs, per int, seed uint64) error {
	ps, err := jsonl.Read[line](paragraphs)
	if err != nil {
		return err
	}
	ss, err := jsonl.Read[line](sentencesPath)
	if err != nil {
		return err
	}
	set, diffs := drawSentences(ps, ss, pairs, per, rand.New(rand.NewPCG(seed, seed)))
	if err := jsonl.Write(filepath.Join(out, name+"-lines.jsonl"), set); err != nil {
		return err
	}
	ls := make([]judgepage.Line, len(set))
	for i, d := range set {
		ls[i] = judgepage.Line{ID: d.ID, Title: d.Title, Heading: d.Heading, Text: d.Text, Context: d.Paragraph}
	}
	if err := judgepage.Write(filepath.Join(out, name+".html"), "Judging sentences of mixed paragraphs",
		"jdc-"+name, name+".jsonl", ls); err != nil {
		return err
	}
	for _, d := range diffs {
		fmt.Printf("paragraph %-13s sentence %-13s %6d\n", d.chunker, d.sieve, d.n)
	}
	fmt.Printf("%d sentences to judge, in %s\n", len(set), out)
	return nil
}

// drawSentences takes, from the pairs commonest changes, a paragraph's
// kind to one of its sentences' (both of the six kinds placed, not left
// for the classifier), per sentences each, shuffled. A difference here
// is the sentence's kind (sieve) against the paragraph's (chunker).
func drawSentences(ps, ss []line, pairs, per int, r *rand.Rand) ([]sentence, []difference) {
	byID := make(map[string]line, len(ps))
	for _, p := range ps {
		byID[p.ID] = p
	}
	pools := map[[2]string][]sentence{}
	for _, s := range ss {
		if !strings.Contains(s.ID[strings.LastIndexByte(s.ID, ':')+1:], ".") {
			continue // a paragraph not split
		}
		p, ok := byID[paragraphOf(s.ID)]
		if !ok || !placed[s.Kind] || !placed[p.Kind] || s.Kind == p.Kind {
			continue
		}
		k := [2]string{s.Kind, p.Kind}
		pools[k] = append(pools[k], sentence{ID: s.ID, Ad: s.Ad, Title: s.Title, Heading: s.Heading, Text: s.Text,
			Paragraph: p.Text, Sentence: s.Kind, By: s.By, Whole: p.Kind})
	}
	var diffs []difference
	for k, ls := range pools {
		diffs = append(diffs, difference{k[0], k[1], len(ls)})
	}
	slices.SortFunc(diffs, func(a, b difference) int {
		return cmp.Or(cmp.Compare(b.n, a.n), cmp.Compare(a.sieve, b.sieve), cmp.Compare(a.chunker, b.chunker))
	})
	diffs = diffs[:min(pairs, len(diffs))]
	var set []sentence
	for _, d := range diffs {
		pool := pools[[2]string{d.sieve, d.chunker}]
		r.Shuffle(len(pool), func(i, j int) { pool[i], pool[j] = pool[j], pool[i] })
		set = append(set, pool[:min(per, len(pool))]...)
	}
	r.Shuffle(len(set), func(i, j int) { set[i], set[j] = set[j], set[i] })
	return set, diffs
}
