package wordpiece

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// vocab is the classifier's vocabulary, which export_classifier.py writes
// beside the model, in the lab's models/ (git-ignored).
var vocab = filepath.Join("..", "..", "models", "classifier-minilm-l6-six", "vocab.txt")

// load loads the classifier's vocabulary, or skips the test, saying how to
// make it, if it isn't there.
func load(t testing.TB) *Tokenizer {
	t.Helper()
	if _, err := os.Stat(vocab); err != nil {
		t.Skipf("no %s: run python/bin/export_classifier.py (docs/SETUP.md)", vocab)
	}
	tok, err := Load(vocab)
	if err != nil {
		t.Fatal(err)
	}
	return tok
}

// A pair and Python's encoding of it.
type pairRow struct {
	ID      string `json:"id"`
	Heading string `json:"heading"`
	Text    string `json:"text"`
}

type encoded struct {
	ID    string  `json:"id"`
	IDs   []int64 `json:"input_ids"`
	Types []int64 `json:"token_type_ids"`
	Mask  []int64 `json:"attention_mask"`
}

func readJSONL[T any](t testing.TB, path string) []T {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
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

// TestPairMatchesPython holds Pair to Python's encodings of made-up pairs
// that reach each of the tokenizer's rules (testdata/pairs.jsonl), which
// export_classifier.py --pairs wrote to testdata/encoded.jsonl.
func TestPairMatchesPython(t *testing.T) {
	tok := load(t)
	pairs := readJSONL[pairRow](t, filepath.Join("testdata", "pairs.jsonl"))
	want := readJSONL[encoded](t, filepath.Join("testdata", "encoded.jsonl"))
	if len(pairs) != len(want) {
		t.Fatalf("%d pairs but %d encodings", len(pairs), len(want))
	}
	for i, p := range pairs {
		got := tok.Pair(p.Heading, p.Text)
		w := want[i]
		if !slices.Equal(got.IDs, w.IDs) || !slices.Equal(got.Types, w.Types) || !slices.Equal(got.Mask, w.Mask) {
			t.Errorf("pair %s (%q, %q):\n got %v %v\nwant %v %v", p.ID, p.Heading, p.Text,
				got.IDs, got.Types, w.IDs, w.Types)
		}
	}
}

// TestPairsOfTheRun holds Pair to Python's encodings of every pair the
// classifier reads in a run, when they've been written (D2):
//
//	python python/bin/export_classifier.py models/classifier-minilm-l6-six \
//	    --pairs data/runs/claude/sieve-left.jsonl models/classifier-minilm-l6-six/pairs-check.jsonl
//
// The pairs are job ads' lines, so the files stay in data/ and models/.
func TestPairsOfTheRun(t *testing.T) {
	tok := load(t)
	dir := filepath.Join("..", "..", "models", "classifier-minilm-l6-six")
	in := os.Getenv("WORDPIECE_PAIRS")
	if in == "" {
		t.Skip("WORDPIECE_PAIRS names no file of pairs (see the comment)")
	}
	pairs := readJSONL[pairRow](t, in)
	want := readJSONL[encoded](t, filepath.Join(dir, "pairs-check.jsonl"))
	if len(pairs) != len(want) {
		t.Fatalf("%d pairs but %d encodings", len(pairs), len(want))
	}
	bad := 0
	for i, p := range pairs {
		got := tok.Pair(p.Heading, p.Text)
		w := want[i]
		if !slices.Equal(got.IDs, w.IDs) || !slices.Equal(got.Types, w.Types) || !slices.Equal(got.Mask, w.Mask) {
			if bad++; bad <= 10 {
				t.Errorf("pair %s (%q, %q):\n got %v\nwant %v", p.ID, p.Heading, p.Text, tok.Tokens(p.Heading+" | "+p.Text), w.IDs)
			}
		}
	}
	if bad > 0 {
		t.Errorf("%d of %d pairs differ", bad, len(pairs))
	}
	t.Logf("%d pairs, the same as Python's", len(pairs)-bad)
}

func TestCut(t *testing.T) {
	for _, c := range []struct{ na, nb, limit, a, b int }{
		{3, 4, 10, 3, 4},        // both fit
		{2, 20, 10, 2, 8},       // the shorter fits in half: the longer has the rest
		{20, 2, 10, 8, 2},       // the same, the other way round
		{20, 20, 10, 5, 5},      // both over half: half each
		{20, 20, 11, 5, 6},      // the second has the odd one when they're as long
		{30, 20, 11, 6, 5},      // the longer has the odd one
		{0, 200, 125, 0, 125},   // no heading
		{200, 0, 125, 125, 0},   // no line
		{63, 64, 125, 62, 63},   // just over
		{130, 140, 125, 62, 63}, // both over the limit
	} {
		a, b := cut(c.na, c.nb, c.limit)
		if a != c.a || b != c.b {
			t.Errorf("cut(%d, %d, %d) = %d, %d, want %d, %d", c.na, c.nb, c.limit, a, b, c.a, c.b)
		}
	}
}

func TestSplit(t *testing.T) {
	got := Split("c++/c#, node.js  is £30k")
	want := []string{"c", "+", "+", "/", "c", "#", ",", "node", ".", "js", "is", "£30k"}
	if !slices.Equal(got, want) {
		t.Errorf("Split = %q, want %q", got, want)
	}
}

func TestNormalize(t *testing.T) {
	for in, want := range map[string]string{
		"Café Ångström":       "cafe angstrom",
		"İstanbul":            "istanbul", // NFD first, so the dot above goes
		"a\tb c":              "a b c",
		"zero\u200bwidth\x0b": "zerowidth",
		"中文":                  " 中  文 ",
	} {
		if got := Normalize(in); got != want {
			t.Errorf("Normalize(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestBatch(t *testing.T) {
	tok := load(t)
	es := []Encoding{tok.Pair("Benefits", "25 days' holiday"), tok.Pair("", "Hi")}
	ids, types, mask, n := tok.Batch(es)
	if n != len(es[0].IDs) {
		t.Fatalf("length %d, want %d", n, len(es[0].IDs))
	}
	row := ids[n : 2*n]
	if !slices.Equal(row[:len(es[1].IDs)], es[1].IDs) || row[n-1] != tok.pad {
		t.Errorf("second row %v, want %v padded", row, es[1].IDs)
	}
	if mask[2*n-1] != 0 || types[2*n-1] != 0 {
		t.Errorf("padding's mask and type not 0")
	}
}

func BenchmarkPair(b *testing.B) {
	tok := load(b)
	line := "We are looking for an experienced Care Assistant to join our friendly team in Leeds, working days and nights on a rota."
	for b.Loop() {
		tok.Pair("About the role", line)
	}
}
