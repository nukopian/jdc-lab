// Command labelcheck draws a sample of a language model's labels, of
// lines python/bin/label_lines.py labelled, and lays it out to be judged
// by hand: roadmap 2026-0040's D2, which keeps a model's labels for
// training only if at least 34 of 40 of each kind it gives are right.
//
// It reads the lines, as cmd/lines writes them, and the model's labels,
// as label_lines.py writes them, and draws, for each kind the model
// gave, N of the lines it gave that kind, or all of them where there are
// fewer, mixed so that no kind comes in a run.
//
// Usage:
//
//	labelcheck [-per N] [-seed N] [-name NAME] LINES LABELS OUTDIR
//
// For example:
//
//	go run ./cmd/labelcheck data/runs/claude/2026-0040/d2-sample.jsonl data/runs/claude/2026-0040/d2-qwen.jsonl data/judgements
//
// It writes OUTDIR/NAME-lines.jsonl, the lines drawn with the model's
// kind as label, and OUTDIR/NAME.html, a page to judge them on, offline.
// Unlike cmd/testset's, the page shows the label: it asks whether the
// label is right, and if not, what the line's kind is.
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
)

// A line is one of cmd/lines' records, with the model's kind as Label.
type line struct {
	ID      string `json:"id"`
	Ad      string `json:"ad"`
	Title   string `json:"title"`
	Text    string `json:"text"`
	Heading string `json:"heading,omitempty"`
	Flag    string `json:"flag,omitempty"`
	Kind    string `json:"kind"` // the rules'
	Label   string `json:"label"`
	Answer  string `json:"answer,omitempty"` // the model's, as given
}

// A label is one of label_lines.py's records.
type label struct {
	ID     string `json:"id"`
	Kind   string `json:"kind"`
	Answer string `json:"answer"`
}

//go:embed page.html
var page string

func main() {
	log.SetFlags(0)
	per := flag.Int("per", 40, "lines drawn for each kind the model gave")
	seed := flag.Uint64("seed", 4003, "the draw's seed")
	name := flag.String("name", "2026-0040-d2", "the files' name, before -lines.jsonl and .html")
	flag.Parse()
	if flag.NArg() != 3 {
		log.Fatal("usage: labelcheck [-per N] [-seed N] [-name NAME] LINES LABELS OUTDIR")
	}
	lines, err := readJSONL[line](flag.Arg(0))
	if err != nil {
		log.Fatal(err)
	}
	labels, err := readJSONL[label](flag.Arg(1))
	if err != nil {
		log.Fatal(err)
	}
	labelled, err := join(lines, labels)
	if err != nil {
		log.Fatal(err)
	}
	set, counts := draw(labelled, *per, rand.New(rand.NewPCG(*seed, *seed)))
	for _, c := range counts {
		fmt.Printf("%-17s %4d labelled, %3d drawn\n", or(c.kind, `"" (none)`), c.labelled, c.drawn)
	}

	out := flag.Arg(2)
	if err := writeLines(filepath.Join(out, *name+"-lines.jsonl"), set); err != nil {
		log.Fatal(err)
	}
	if err := writePage(filepath.Join(out, *name+".html"), *name, set); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%d lines to judge, in %s\n", len(set), out)
}

func or(s, alt string) string {
	if s == "" {
		return alt
	}
	return s
}

// readJSONL reads a file of one JSON object a line.
func readJSONL[T any](path string) ([]T, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var out []T
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 1<<24)
	for sc.Scan() {
		var v T
		if err := json.Unmarshal(sc.Bytes(), &v); err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
		out = append(out, v)
	}
	return out, sc.Err()
}

// join gives each line its label, and fails if a line has none, so that
// a sample isn't drawn from a run the model didn't finish.
func join(lines []line, labels []label) ([]line, error) {
	byID := make(map[string]label, len(labels))
	for _, l := range labels {
		byID[l.ID] = l
	}
	out := make([]line, 0, len(lines))
	for _, l := range lines {
		lb, ok := byID[l.ID]
		if !ok {
			return nil, fmt.Errorf("line %s has no label", l.ID)
		}
		l.Label, l.Answer = lb.Kind, lb.Answer
		out = append(out, l)
	}
	return out, nil
}

// A count says how many lines the model gave a kind, and how many of
// them were drawn.
type count struct {
	kind            string
	labelled, drawn int
}

// draw takes per lines of each label, or all where there are fewer, and
// mixes them. Lines the model gave no kind ("") are drawn too, as a
// kind of their own, to be judged like the others.
func draw(lines []line, per int, r *rand.Rand) ([]line, []count) {
	byLabel := map[string][]line{}
	for _, l := range lines {
		byLabel[l.Label] = append(byLabel[l.Label], l)
	}
	kinds := make([]string, 0, len(byLabel))
	for k := range byLabel {
		kinds = append(kinds, k)
	}
	slices.Sort(kinds)
	var set []line
	var counts []count
	for _, k := range kinds {
		ls := slices.Clone(byLabel[k])
		r.Shuffle(len(ls), func(i, j int) { ls[i], ls[j] = ls[j], ls[i] })
		n := min(per, len(ls))
		set = append(set, ls[:n]...)
		counts = append(counts, count{k, len(ls), n})
	}
	r.Shuffle(len(set), func(i, j int) { set[i], set[j] = set[j], set[i] })
	return set, counts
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

// shown is what the page shows of a line: the model's label, but nothing
// of what the rules made of it.
type shown struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	Heading string `json:"heading"`
	Text    string `json:"text"`
	Label   string `json:"label"`
}

// writePage writes the page to judge the set on. Its data is JSON, which
// encoding/json writes with <, > and & escaped, so no text can end the
// script it's in; the name is written the same way.
func writePage(path, name string, set []line) error {
	ss := make([]shown, len(set))
	for i, l := range set {
		ss[i] = shown{l.ID, l.Title, l.Heading, l.Text, l.Label}
	}
	data, err := json.Marshal(ss)
	if err != nil {
		return err
	}
	n, err := json.Marshal(name)
	if err != nil {
		return err
	}
	html := strings.NewReplacer("@@DATA@@", string(data), "@@NAME@@", string(n)).Replace(page)
	return os.WriteFile(path, []byte(html), 0o644)
}
