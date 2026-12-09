package sieve

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"slices"
	"strings"

	"github.com/nukopian/jdc-lab/internal/chunk"
	"github.com/nukopian/jdc-lab/internal/headings"
	"github.com/nukopian/jdc-lab/internal/sections"
)

// Learned headings (roadmap 2026-0081): headings whose lines the
// classifier placed in one kind nearly always, in a run, reviewed by the
// maintainer and kept, so that the sieve places their lines itself and
// the classifier is asked of fewer. They're used only when
// Options.Learned holds them, so that the lab can come back from them
// (D3). They're learned from ads, and some name an advertiser, or a
// person, so they're kept in the private data store, not here.

// ByLearned is the rule of a line placed by a learned heading.
const ByLearned = "a learned heading (2026-0081)"

// LearnedFile is where the learned headings are kept: in the private
// data store, which data/ links to.
const LearnedFile = "data/learned/headings.txt"

// ReadLearned reads learned headings: a heading's key, a tab and its
// kind a line; blank lines and lines opening with # are skipped. A line
// it can't read is an error, a mistake in the file.
func ReadLearned(r io.Reader) (map[string]sections.Kind, error) {
	m := map[string]sections.Kind{}
	sc := bufio.NewScanner(r)
	for sc.Scan() {
		l := sc.Text()
		if strings.TrimSpace(l) == "" || strings.HasPrefix(l, "#") {
			continue
		}
		key, kind, ok := strings.Cut(l, "\t")
		if !ok || key != headings.Key(key) || !slices.Contains(SixKinds, kind) {
			return nil, fmt.Errorf("learned headings: %q isn't a heading's key, a tab and one of the six kinds", l)
		}
		m[key] = sections.Kind(kind)
	}
	return m, sc.Err()
}

// LoadLearned reads the learned headings at path. Where there's no file,
// as in a clone without the private data store, it returns none and
// missing true, for the caller to say so and go on without them.
func LoadLearned(path string) (m map[string]sections.Kind, missing bool, err error) {
	f, err := os.Open(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, true, nil
	}
	if err != nil {
		return nil, false, err
	}
	defer f.Close()
	m, err = ReadLearned(f)
	if err != nil {
		return nil, false, fmt.Errorf("%s: %w", path, err)
	}
	return m, false, nil
}

// LearnedIf returns the learned headings at LearnedFile if use is set,
// as the programs' -learned flag asks, or none. Where there's no file, it
// says so through warn and returns none, so that a clone without the
// private data store places its ads without them.
func LearnedIf(use bool, warn func(string)) (map[string]sections.Kind, error) {
	if !use {
		return nil, nil
	}
	m, missing, err := LoadLearned(LearnedFile)
	if missing {
		warn("no learned headings at " + LearnedFile + ", in the private data store: placing without them (roadmap 2026-0081)")
	}
	return m, err
}

// SixKinds are the kinds the sieve places a line in, as the classifier
// does.
var SixKinds = []string{"summary", "role", "requirements", "benefits", "details", "boilerplate"}

// placeByLearned places a line no step placed, or a job's line no step
// gave a kind, under a learned heading: it takes the heading's kind, but
// a job's line, whose facts are the job's (D4 of 2026-0079), is never
// boilerplate.
func placeByLearned(l *Line, learned map[string]sections.Kind) {
	if !(l.Kind == Uncategorised && l.By == "" || l.Kind == Job) || l.Heading == "" {
		return
	}
	k, ok := learned[headings.Key(l.Heading)]
	if !ok || l.Kind == Job && k == chunk.Boilerplate {
		return
	}
	set(l, k, ByLearned)
}

// A Labelled is a line as cmd/lines -sieve writes it, with the kind
// given and the rule that gave it: what headings are learned from.
type Labelled struct {
	Ad      string `json:"ad"`
	Heading string `json:"heading"`
	Text    string `json:"text"`
	Kind    string `json:"kind"`
	By      string `json:"by"`
}

// A Bar is what a heading must clear to be proposed (D2): over at least
// Lines lines the classifier placed, in at least Ads ads, one kind at
// least Share of them.
type Bar struct {
	Lines, Ads int
	Share      float64
}

// A Proposal is a heading to learn: its key, a way it's written, the
// kind the classifier gave most of its lines, how many lines and ads,
// the share of that kind, and up to three of its lines.
type Proposal struct {
	Key      string   `json:"key"`
	Heading  string   `json:"heading"`
	Kind     string   `json:"kind"`
	Lines    int      `json:"lines"`
	Ads      int      `json:"ads"`
	Share    float64  `json:"share"`
	Examples []string `json:"examples"`
}

// Propose returns the headings that clear bar among the lines the
// classifier placed, most lines first.
func Propose(ls []Labelled, bar Bar) []Proposal {
	type tally struct {
		heading  string
		kinds    map[string]int
		ads      map[string]bool
		examples map[string][]string // by kind
		n        int
	}
	by := map[string]*tally{}
	for _, l := range ls {
		if l.Heading == "" || !strings.Contains(l.By, ByClassifier) {
			continue
		}
		key := headings.Key(l.Heading)
		t := by[key]
		if t == nil {
			t = &tally{heading: l.Heading, kinds: map[string]int{}, ads: map[string]bool{}, examples: map[string][]string{}}
			by[key] = t
		}
		t.n++
		t.kinds[l.Kind]++
		t.ads[l.Ad] = true
		if len(t.examples[l.Kind]) < 3 && !slices.Contains(t.examples[l.Kind], l.Text) {
			t.examples[l.Kind] = append(t.examples[l.Kind], l.Text)
		}
	}
	var out []Proposal
	for key, t := range by {
		kind, most := "", 0
		for k, n := range t.kinds {
			if n > most || n == most && k < kind {
				kind, most = k, n
			}
		}
		share := float64(most) / float64(t.n)
		if t.n < bar.Lines || len(t.ads) < bar.Ads || share < bar.Share {
			continue
		}
		out = append(out, Proposal{Key: key, Heading: t.heading, Kind: kind, Lines: t.n, Ads: len(t.ads), Share: share, Examples: t.examples[kind]})
	}
	slices.SortFunc(out, func(a, b Proposal) int {
		if a.Lines != b.Lines {
			return b.Lines - a.Lines
		}
		return strings.Compare(a.Key, b.Key)
	})
	return out
}
