// Command testscore scores the kinds given to roadmap 2026-0040's test
// lines against the kinds judged by hand: the rules' kinds in a run, the
// word-count classifier's as drawn, and any model's labels.
//
// It reads a run's lines, as cmd/lines writes them, for the rules' kinds
// now and each flag's size in the held-back ads; the test lines, as
// cmd/testset writes them; the judgements, as its page downloads them;
// and, for each model, labels as python/bin/label_lines.py and
// python/bin/train_classifier.py write them, one {"id", "kind"} a line,
// named NAME=FILE. Each flag's lines are weighted back to all its lines
// (internal/score), by the share on which the rules and the word-count
// classifier disagreed when the set was drawn, on 2026-12-04.
//
// Usage:
//
//	testscore [-kinds 8|6] [-d11] LINES TESTLINES JUDGED [NAME=LABELS...]
//
// For example:
//
//	go run ./cmd/testscore -kinds 6 data/runs/latest/lines.jsonl data/judgements/2026-0040-test-lines.jsonl data/judgements/2026-0040-test.jsonl bge-small=models/classifier-bge-small/test-labels.jsonl
package main

import (
	"flag"
	"fmt"
	"log"
	"strings"

	"github.com/nukopian/jdc-lab/internal/chunk"
	"github.com/nukopian/jdc-lab/internal/jsonl"
	"github.com/nukopian/jdc-lab/internal/score"
)

// drawShare is, for each flag, the share of the held-back ads' lines on
// which the rules and the word-count classifier disagreed when the test
// set was drawn (2026-0040's record, step 2).
var drawShare = map[string]float64{
	chunk.FlagUnmapped: 0.50,
	chunk.FlagHeader:   0.44,
	chunk.FlagEmployer: 0.55,
	chunk.FlagWording:  0.21,
}

var flags = []string{chunk.FlagUnmapped, chunk.FlagHeader, chunk.FlagEmployer, chunk.FlagWording}

// A runLine is one of cmd/lines' records.
type runLine struct {
	ID   string `json:"id"`
	Ad   string `json:"ad"`
	Text string `json:"text"`
	Held bool   `json:"held"`
	Flag string `json:"flag,omitempty"`
	Kind string `json:"kind"`
}

// A testText is a test line's ad and text, to find it in a run whose
// lines are numbered otherwise.
type testText struct {
	ID   string `json:"id"`
	Ad   string `json:"ad"`
	Text string `json:"text"`
}

// sameText reports whether a run's line is a test line's text: the same,
// or but for a lead's colon trimmed since (": D7-HS-004").
func sameText(run, test string) bool {
	return run == test || run == strings.TrimSpace(strings.TrimPrefix(test, ":"))
}

// A label is a kind given or judged.
type label struct {
	ID   string `json:"id"`
	Kind string `json:"kind"`
}

func main() {
	log.SetFlags(0)
	kinds := flag.Int("kinds", 8, "compare kinds in 8, or in 6 with the pairs merged")
	d11 := flag.Bool("d11", false, "count role or responsibilities right for a task under a role heading (D11)")
	flag.Parse()
	if flag.NArg() < 3 || (*kinds != 8 && *kinds != 6) {
		log.Fatal("usage: testscore [-kinds 8|6] [-d11] LINES TESTLINES JUDGED [NAME=LABELS...]")
	}
	run, err := jsonl.Read[runLine](flag.Arg(0))
	if err != nil {
		log.Fatal(err)
	}
	test, err := jsonl.Read[score.Line](flag.Arg(1))
	if err != nil {
		log.Fatal(err)
	}
	judged, err := byID(flag.Arg(2))
	if err != nil {
		log.Fatal(err)
	}

	size := map[string]int{}
	rules := map[string]string{}
	runByID := map[string]runLine{}
	for _, l := range run {
		runByID[l.ID] = l
		if l.Held && l.Flag != "" {
			size[l.Flag]++
			rules[l.ID] = l.Kind
		}
	}
	// A test line is found by its ID, or, where an ad's lines are numbered
	// otherwise since it was drawn (a list split from a line, roadmap
	// 2026-0025), by its ad and its text.
	texts, err := jsonl.Read[testText](flag.Arg(1))
	if err != nil {
		log.Fatal(err)
	}
	for _, t := range texts {
		if l, ok := runByID[t.ID]; ok && sameText(l.Text, t.Text) {
			rules[t.ID] = l.Kind
			continue
		}
		found := false
		for _, l := range run {
			if l.Ad == t.Ad && sameText(l.Text, t.Text) {
				rules[t.ID], found = l.Kind, true
				break
			}
		}
		if !found {
			// Not scored with the kind of whatever line now has its ID.
			delete(rules, t.ID)
			log.Printf("testscore: test line %s not in the run", t.ID)
		}
	}
	wordcount := map[string]string{}
	for _, l := range test {
		wordcount[l.ID] = l.Wordcount
	}
	names := []string{"rules", "word-count"}
	given := []map[string]string{rules, wordcount}
	for _, a := range flag.Args()[3:] {
		name, path, ok := strings.Cut(a, "=")
		if !ok {
			log.Fatalf("%s: want NAME=LABELS", a)
		}
		g, err := byID(path)
		if err != nil {
			log.Fatal(err)
		}
		names = append(names, name)
		given = append(given, g)
	}

	o := score.Options{Six: *kinds == 6, D11: *d11}
	fmt.Printf("%-10s %6s", "flag", "judged")
	for _, n := range names {
		fmt.Printf(" %11s", n)
	}
	fmt.Println()
	results := make([]map[string]score.Flag, len(given))
	alls := make([]float64, len(given))
	for i, g := range given {
		results[i], alls[i] = score.Score(test, judged, g, drawShare, size, o)
	}
	for _, f := range flags {
		fmt.Printf("%-10s %6d", f, results[0][f].Judged)
		for i := range given {
			fmt.Printf(" %10.0f%%", 100*results[i][f].Score)
		}
		fmt.Println()
	}
	fmt.Printf("%-10s %6s", "all", "")
	for _, a := range alls {
		fmt.Printf(" %10.0f%%", 100*a)
	}
	fmt.Println()
}

func byID(path string) (map[string]string, error) {
	ls, err := jsonl.Read[label](path)
	if err != nil {
		return nil, err
	}
	m := make(map[string]string, len(ls))
	for _, l := range ls {
		m[l.ID] = l.Kind
	}
	return m, nil
}
