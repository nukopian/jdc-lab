package classifier

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"math"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// lab is the lab's folder, from this package's.
var lab = filepath.Join("..", "..")

// load loads the classifier, or skips the test, saying why, if ONNX
// Runtime or the exported model isn't there.
func load(t testing.TB) *Classifier {
	t.Helper()
	dir := filepath.Join(lab, Dir)
	if _, err := os.Stat(filepath.Join(dir, "model.onnx")); err != nil {
		t.Skipf("no %s/model.onnx: run python/bin/export_classifier.py (docs/SETUP.md)", dir)
	}
	if err := Start(); err != nil {
		t.Skipf("no ONNX Runtime: %v", err)
	}
	c, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { c.Close() })
	return c
}

func readJSONL[T any](t testing.TB, path string) []T {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Skipf("no %s: %v", path, err)
	}
	defer f.Close()
	var rows []T
	sc := bufio.NewScanner(f)
	sc.Buffer(nil, 1<<24)
	for sc.Scan() {
		var r T
		if err := json.Unmarshal(sc.Bytes(), &r); err != nil {
			t.Fatal(err)
		}
		rows = append(rows, r)
	}
	if err := sc.Err(); err != nil {
		t.Fatal(err)
	}
	return rows
}

// testPairs returns the judged test lines as pairs, and Python's logits
// and kinds for them, which export_classifier.py --pairs --logits and
// train_classifier.py --test wrote:
//
//	python python/bin/export_classifier.py models/classifier-minilm-l6-six \
//	    --pairs data/judgements/2026-0040-test-lines.jsonl \
//	    models/classifier-minilm-l6-six/test-check.jsonl --logits
func testPairs(t *testing.T) (ps []Pair, logits [][]float32, kinds []string) {
	t.Helper()
	type line struct {
		ID      string `json:"id"`
		Heading string `json:"heading"`
		Text    string `json:"text"`
	}
	type check struct {
		ID     string    `json:"id"`
		Logits []float32 `json:"logits"`
	}
	type label struct {
		ID   string `json:"id"`
		Kind string `json:"kind"`
	}
	lines := readJSONL[line](t, filepath.Join(lab, "data", "judgements", "2026-0040-test-lines.jsonl"))
	checks := readJSONL[check](t, filepath.Join(lab, Dir, "test-check.jsonl"))
	labels := readJSONL[label](t, filepath.Join(lab, Dir, "test-labels.jsonl"))
	if len(lines) != len(checks) || len(lines) != len(labels) {
		t.Fatalf("%d test lines, %d logits, %d labels", len(lines), len(checks), len(labels))
	}
	for i, l := range lines {
		if checks[i].ID != l.ID || labels[i].ID != l.ID {
			t.Fatalf("line %d is %s, but %s and %s in the others", i, l.ID, checks[i].ID, labels[i].ID)
		}
		ps = append(ps, Pair{l.Heading, l.Text})
		logits = append(logits, checks[i].Logits)
		kinds = append(kinds, labels[i].Kind)
	}
	return ps, logits, kinds
}

// TestMatchesPython holds the classifier to Python's on the test lines:
// the same kinds, and the logits within 1e-4 (D2).
func TestMatchesPython(t *testing.T) {
	c := load(t)
	ps, want, wantKinds := testPairs(t)
	got, err := c.Logits(ps)
	if err != nil {
		t.Fatal(err)
	}
	worst := 0.0
	for i := range got {
		if k := c.Labels[argmax(got[i])]; k != wantKinds[i] {
			t.Errorf("line %d (%q): %s, want %s", i, ps[i].Text, k, wantKinds[i])
		}
		for j := range got[i] {
			worst = max(worst, math.Abs(float64(got[i][j]-want[i][j])))
		}
	}
	if worst > 1e-4 {
		t.Errorf("logits up to %.1e from Python's, more than 1e-4", worst)
	}
	t.Logf("%d lines, the same kinds as Python's, the logits within %.1e", len(ps), worst)
}

// TestBatchDoesNotMatter checks that a line's kind is the same alone as
// in a batch padded for longer lines (D4).
func TestBatchDoesNotMatter(t *testing.T) {
	c := load(t)
	ps, _, _ := testPairs(t)
	ps = ps[:40]
	together, err := c.Logits(ps)
	if err != nil {
		t.Fatal(err)
	}
	c.BatchSize = 1
	defer func() { c.BatchSize = BatchSize }()
	alone, err := c.Logits(ps)
	if err != nil {
		t.Fatal(err)
	}
	for i := range ps {
		if argmax(alone[i]) != argmax(together[i]) {
			t.Errorf("line %d: %s alone, %s in a batch", i,
				c.Labels[argmax(alone[i])], c.Labels[argmax(together[i])])
		}
		for j := range alone[i] {
			if d := math.Abs(float64(alone[i][j] - together[i][j])); d > 1e-4 {
				t.Errorf("line %d: logit %d differs by %.1e alone", i, j, d)
			}
		}
	}
}

// TestRepeatsRunOnce checks that a pair given twice gets the same logits
// each time, as it's run once, and that the others are unchanged.
func TestRepeatsRunOnce(t *testing.T) {
	c := load(t)
	ps, want, _ := testPairs(t)
	ps, want = ps[:20], want[:20]
	twice := append(append([]Pair(nil), ps...), ps...)
	got, err := c.Logits(twice)
	if err != nil {
		t.Fatal(err)
	}
	for i := range ps {
		for j := range got[i] {
			if got[i][j] != got[i+len(ps)][j] {
				t.Errorf("pair %d: logits %v, then %v", i, got[i], got[i+len(ps)])
				break
			}
			if d := math.Abs(float64(got[i][j] - want[i][j])); d > 1e-4 {
				t.Errorf("pair %d: logit %d %.1e from Python's", i, j, d)
			}
		}
	}
}

// doneAfter is a context that is done once its Err has been asked n
// times, so a test can tell where the work checks it.
type doneAfter struct {
	context.Context
	n int
}

func (c *doneAfter) Err() error {
	if c.n--; c.n < 0 {
		return context.Canceled
	}
	return nil
}

// TestRankedContextStops checks that the classifier stops between its
// batches once the context is done (2026-0114's D1), rather than at its
// start alone, and runs to the end when it isn't.
func TestRankedContextStops(t *testing.T) {
	c := load(t)
	ps, _, _ := testPairs(t)
	ps = ps[:4*c.BatchSize]
	hs, ts := make([]string, len(ps)), make([]string, len(ps))
	for i, p := range ps {
		hs[i], ts[i] = p.Heading, p.Text
	}
	ctx := &doneAfter{Context: context.Background(), n: 2}
	if _, err := c.RankedContext(ctx, hs, ts); !errors.Is(err, context.Canceled) {
		t.Errorf("done after two batches: %v, want context.Canceled", err)
	}
	want, err := c.Ranked(hs, ts)
	if err != nil {
		t.Fatal(err)
	}
	got, err := c.RankedContext(context.Background(), hs, ts)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.EqualFunc(got, want, slices.Equal) {
		t.Error("RankedContext differs from Ranked")
	}
}
