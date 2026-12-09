// Command headingrules proposes headings for the sieve to learn from the
// classifier's labels, for the maintainer to review, and writes those he
// keeps as the sieve's list (roadmap 2026-0081).
//
// It reads every line of a run as `lines -sieve -learned=false` writes
// it, with the classifier and without the headings already learned,
// whose lines the classifier would never see, and proposes each heading over the lines the classifier
// placed that clears the bar (D2): in -ads ads or more, over -lines lines
// or more, one kind at least -share of them. It lays them out to review
// on a page (internal/judgepage), most lines first: each heading as the
// text to judge, its proposed kind, counts and three of its lines faintly
// beneath. The maintainer picks the heading's kind, or "can't tell" to
// drop it. It writes OUTDIR/2026-0081-headings-lines.jsonl, the
// proposals, and OUTDIR/2026-0081-headings.html, the page.
//
// With -keep, it reads the review's answers, as the page downloads them,
// and the proposals, and writes the headings kept, each with the kind
// given in review in six kinds, to OUT, sieve.LearnedFile in the
// private data store, as they come from ads: with those OUT already has,
// a review's verdict on one of them taking its place.
//
// Usage:
//
//	headingrules [-ads N] [-lines N] [-share F] SIEVELINES OUTDIR
//	headingrules -keep ANSWERS PROPOSALS OUT
//
// For example:
//
//	go run ./cmd/lines -sieve -learned=false data/runs/claude/sieve-classified.jsonl
//	go run ./cmd/headingrules data/runs/claude/sieve-classified.jsonl data/judgements
//	go run ./cmd/headingrules -keep data/judgements/2026-0081-headings.jsonl data/judgements/2026-0081-headings-lines.jsonl data/learned/headings.txt
package main

import (
	"bufio"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/nukopian/jdc-lab/internal/jsonl"
	"github.com/nukopian/jdc-lab/internal/judgepage"
	"github.com/nukopian/jdc-lab/internal/score"
	"github.com/nukopian/jdc-lab/internal/sieve"
)

const name = "2026-0081-headings"

func main() {
	log.SetFlags(0)
	ads := flag.Int("ads", 3, "the fewest ads a heading must be in")
	lines := flag.Int("lines", 5, "the fewest lines the classifier placed under it")
	share := flag.Float64("share", 0.9, "the least share of its lines of one kind")
	keep := flag.Bool("keep", false, "write the headings kept in review as the sieve's list")
	flag.Parse()
	var err error
	switch {
	case *keep && flag.NArg() == 3:
		err = writeKept(flag.Arg(0), flag.Arg(1), flag.Arg(2))
	case !*keep && flag.NArg() == 2:
		err = propose(flag.Arg(0), flag.Arg(1), sieve.Bar{Lines: *lines, Ads: *ads, Share: *share})
	default:
		log.Fatal("usage: headingrules [-ads N] [-lines N] [-share F] SIEVELINES OUTDIR\n       headingrules -keep ANSWERS PROPOSALS OUT")
	}
	if err != nil {
		log.Fatal(err)
	}
}

// propose writes the proposals and their page into out.
func propose(path, out string, bar sieve.Bar) error {
	ls, err := jsonl.Read[sieve.Labelled](path)
	if err != nil {
		return err
	}
	for _, l := range ls {
		if strings.Contains(l.By, sieve.ByLearned) {
			return fmt.Errorf("%s: lines placed by learned headings, which the classifier never saw: write it with lines -sieve -learned=false", path)
		}
	}
	ps := sieve.Propose(ls, bar)
	if err := jsonl.Write(filepath.Join(out, name+"-lines.jsonl"), ps); err != nil {
		return err
	}
	page := make([]judgepage.Line, len(ps))
	n := 0
	for i, p := range ps {
		n += p.Lines
		page[i] = judgepage.Line{
			ID:    p.Key,
			Title: fmt.Sprintf("proposed %s: %d lines in %d ads, %.0f%% of them", p.Kind, p.Lines, p.Ads, 100*p.Share),
			Text:  p.Heading,
			Context: "Its lines, as the classifier placed them:\n" +
				strings.Join(p.Examples, "\n"),
		}
	}
	title := "Reviewing headings to learn: pick the kind of a heading's lines, or can't tell to drop it"
	if err := judgepage.Write(filepath.Join(out, name+".html"), title, "jdc-"+name, name+".jsonl", page); err != nil {
		return err
	}
	fmt.Printf("%d headings over %d lines proposed, in %s\n", len(ps), n, out)
	return nil
}

// An answer is the review's verdict on a heading, as the page downloads
// it: its key as the ID, and the kind picked.
type answer struct {
	ID   string `json:"id"`
	Kind string `json:"kind"`
}

// writeKept writes the headings kept in review, in the proposals' order,
// as the sieve's list.
func writeKept(answers, proposals, out string) error {
	as, err := jsonl.Read[answer](answers)
	if err != nil {
		return err
	}
	ps, err := jsonl.Read[sieve.Proposal](proposals)
	if err != nil {
		return err
	}
	kind := map[string]string{}
	for _, a := range as {
		kind[a.ID] = a.Kind
	}
	// The headings kept before stay, but where this review judged them.
	before, _, err := sieve.LoadLearned(out)
	if err != nil {
		return err
	}
	var keys []string
	for k := range before {
		if _, judged := kind[k]; !judged {
			keys = append(keys, k)
		}
	}
	slices.Sort(keys)
	f, err := os.Create(out)
	if err != nil {
		return err
	}
	w := bufio.NewWriter(f)
	fmt.Fprint(w, `# Headings the sieve has learned from the classifier's labels (roadmap
# 2026-0081): a heading's key (headings.Key), a tab, and the kind its
# lines take, one of the six. Proposed by cmd/headingrules from a run,
# reviewed by the maintainer, and used only when sieve.Options.Learned
# holds them. Written by cmd/headingrules -keep: change the review, not
# this.
`)
	for _, k := range keys {
		fmt.Fprintf(w, "%s\t%s\n", k, before[k])
	}
	kept, changed := 0, 0
	for _, p := range ps {
		k, ok := kind[p.Key]
		if !ok || k == "cant_tell" {
			continue
		}
		k = score.Six(k)
		if k != p.Kind {
			changed++
		}
		fmt.Fprintf(w, "%s\t%s\n", p.Key, k)
		kept++
	}
	if err := w.Flush(); err != nil {
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	fmt.Printf("%d of %d headings kept, %d given another kind than proposed, and %d kept before, to %s\n", kept, len(ps), changed, len(keys), out)
	return nil
}
