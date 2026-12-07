// Command trainset gathers the lines a classifier of a line's kind learns
// from, roadmap 2026-0040's D2: the rules' placements of the lines they
// don't flag, a local language model's labels for lines they do, of the
// kinds whose labels passed D2's check, and the lines judged by hand.
//
// It reads every line, as cmd/lines writes them, the model's labels, as
// python/bin/label_lines.py writes them, and judgements, as
// cmd/labelcheck's page downloads them. A line of an ad held back for the
// test set is never taken. Of the lines the rules don't flag, it takes up
// to N of each kind, drawn at random, as there are hundreds of thousands;
// of the flagged lines, every one judged by hand, with the kind judged,
// and every one the model gave a kind it may give, with that kind.
//
// Usage:
//
//	trainset [-per N] [-seed N] [-keep KINDS] [-judged FILE] LINES OUT LABELS...
//
// For example:
//
//	go run ./cmd/trainset -judged data/judgements/2026-0040-d2.jsonl data/runs/latest/lines.jsonl data/runs/claude/2026-0040/train.jsonl data/runs/claude/2026-0040/d2-qwen.jsonl data/runs/claude/2026-0040/train-qwen*.jsonl
//
// Each example says where its kind came from (rules, model or judged)
// and which split it's in: an ad's lines all go to train, or all to val,
// a tenth of the ads, so that the classifier is checked on ads it
// hasn't seen.
package main

import (
	"cmp"
	"crypto/sha1"
	"flag"
	"fmt"
	"log"
	"math/rand/v2"
	"slices"
	"strings"

	"github.com/nukopian/jdc-lab/internal/jsonl"
)

// A line is one of cmd/lines' records.
type line struct {
	ID      string `json:"id"`
	Ad      string `json:"ad"`
	Held    bool   `json:"held"`
	Text    string `json:"text"`
	Heading string `json:"heading,omitempty"`
	Flag    string `json:"flag,omitempty"`
	Kind    string `json:"kind"`
}

// A label is one of label_lines.py's records, or one of the judgements,
// whose kind is the line's kind as judged, or "cant_tell".
type label struct {
	ID   string `json:"id"`
	Kind string `json:"kind"`
}

// An example is a line to learn from, with its kind.
type example struct {
	ID      string `json:"id"`
	Ad      string `json:"ad"`
	Text    string `json:"text"`
	Heading string `json:"heading,omitempty"`
	Kind    string `json:"kind"`
	Source  string `json:"source"` // rules, model or judged
	Split   string `json:"split"`  // train or val
}

func main() {
	log.SetFlags(0)
	per := flag.Int("per", 5000, "the most lines the rules place, of each kind, to take")
	seed := flag.Uint64("seed", 4005, "the draw's seed")
	keep := flag.String("keep", "summary,role,responsibilities,requirements", "the kinds whose labels from the model are taken")
	judged := flag.String("judged", "", "judgements of flagged lines, whose kinds are taken over the model's")
	flag.Parse()
	if flag.NArg() < 3 {
		log.Fatal("usage: trainset [-per N] [-seed N] [-keep KINDS] [-judged FILE] LINES OUT LABELS...")
	}
	lines, err := jsonl.Read[line](flag.Arg(0))
	if err != nil {
		log.Fatal(err)
	}
	model := map[string]string{}
	for _, path := range flag.Args()[2:] {
		ls, err := jsonl.Read[label](path)
		if err != nil {
			log.Fatal(err)
		}
		for _, l := range ls {
			model[l.ID] = l.Kind
		}
	}
	byHand := map[string]string{}
	if *judged != "" {
		js, err := jsonl.Read[label](*judged)
		if err != nil {
			log.Fatal(err)
		}
		for _, j := range js {
			byHand[j.ID] = j.Kind
		}
	}
	kept := map[string]bool{}
	for k := range strings.SplitSeq(*keep, ",") {
		kept[k] = true
	}

	set := gather(lines, model, byHand, kept, *per, rand.New(rand.NewPCG(*seed, *seed)))
	if err := jsonl.Write(flag.Arg(1), set); err != nil {
		log.Fatal(err)
	}
	report(set)
}

// gather takes the examples from the lines: the judged kind of a flagged
// line judged by hand; the model's kind of a flagged line, if it's one of
// kept; and up to per of the lines the rules place, of each kind. Lines
// of held-back ads, and lines judged "cant_tell", are left out.
func gather(lines []line, model, byHand map[string]string, kept map[string]bool, per int, r *rand.Rand) []example {
	var set []example
	placed := map[string][]line{}
	for _, l := range lines {
		switch {
		case l.Held:
		case l.Flag == "":
			placed[l.Kind] = append(placed[l.Kind], l)
		case byHand[l.ID] != "":
			if k := byHand[l.ID]; k != "cant_tell" {
				set = append(set, exampleOf(l, k, "judged"))
			}
		case kept[model[l.ID]]:
			set = append(set, exampleOf(l, model[l.ID], "model"))
		}
	}
	kinds := make([]string, 0, len(placed))
	for k := range placed {
		kinds = append(kinds, k)
	}
	slices.Sort(kinds) // a map's order is random: sort, so the same seed draws the same lines
	for _, k := range kinds {
		ls := placed[k]
		r.Shuffle(len(ls), func(i, j int) { ls[i], ls[j] = ls[j], ls[i] })
		for _, l := range ls[:min(per, len(ls))] {
			set = append(set, exampleOf(l, k, "rules"))
		}
	}
	slices.SortFunc(set, func(a, b example) int { return cmp.Compare(a.ID, b.ID) })
	return set
}

func exampleOf(l line, kind, source string) example {
	return example{ID: l.ID, Ad: l.Ad, Text: l.Text, Heading: l.Heading, Kind: kind, Source: source, Split: split(l.Ad)}
}

// split puts a tenth of the ads in val, by the second byte of the SHA-1
// of the ad's ID; the first decides whether it's held back (cmd/lines),
// so the two don't follow each other.
func split(ad string) string {
	if sha1.Sum([]byte(ad))[1]%10 == 0 {
		return "val"
	}
	return "train"
}

// report prints how many examples of each kind came from each source,
// and how many are in val.
func report(set []example) {
	type row struct{ rules, model, judged, val int }
	rows := map[string]*row{}
	var total row
	for _, e := range set {
		r := rows[e.Kind]
		if r == nil {
			r = &row{}
			rows[e.Kind] = r
		}
		for _, c := range []*row{r, &total} {
			switch e.Source {
			case "rules":
				c.rules++
			case "model":
				c.model++
			case "judged":
				c.judged++
			}
			if e.Split == "val" {
				c.val++
			}
		}
	}
	kinds := make([]string, 0, len(rows))
	for k := range rows {
		kinds = append(kinds, k)
	}
	slices.Sort(kinds)
	fmt.Printf("%-17s %6s %6s %6s %6s\n", "kind", "rules", "model", "judged", "val")
	for _, k := range kinds {
		r := rows[k]
		fmt.Printf("%-17s %6d %6d %6d %6d\n", k, r.rules, r.model, r.judged, r.val)
	}
	fmt.Printf("%-17s %6d %6d %6d %6d\n", "all", total.rules, total.model, total.judged, total.val)
}
