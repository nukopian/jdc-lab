// Package classifier places a line in one of the sieve's six kinds with the
// lab's fine-tuned MiniLM-L6, run from Go with ONNX Runtime (roadmap
// 2026-0036, for 2026-0040's step 7). It took bge-small's place in
// roadmap 2026-0086: 1.76 times faster, and judged about as often right
// where the two differ on whether a line is embedded.
//
// The model is the folder python/bin/train_classifier.py trained and
// python/bin/export_classifier.py exported: model.onnx, vocab.txt and
// labels.txt. A line is read with its heading, as a pair, tokenized by
// internal/wordpiece exactly as Python tokenizes it, and run in batches
// padded to the longest, as Python runs them, so that the logits are
// Python's, to within float rounding; shortest first, for speed.
package classifier

import (
	"bufio"
	"cmp"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	ort "github.com/yalue/onnxruntime_go"

	"github.com/nukopian/jdc-lab/internal/onnxdemo"
	"github.com/nukopian/jdc-lab/internal/wordpiece"
)

// Dir is where the six-kind classifier is, from the lab's folder.
var Dir = filepath.Join("models", "classifier-minilm-l6-six")

// BatchSize is how many pairs are run at once unless a Classifier says
// otherwise: with the pairs sorted by length, 8 was the quickest of 8 to
// 128 on an M2, 33 s for 5,000 of the lines the sieve leaves, against 49 s
// for 128 (roadmap 2026-0036's record).
const BatchSize = 8

// A Pair is what the classifier reads: a line and its section's heading,
// empty if it has none.
type Pair struct {
	Heading, Text string
}

// A Classifier holds the model, its tokenizer and its kinds.
type Classifier struct {
	// Labels are the kinds, in the order of the logits.
	Labels []string
	// BatchSize is how many pairs are run at once.
	BatchSize int

	tok     *wordpiece.Tokenizer
	session *ort.DynamicAdvancedSession
	mu      sync.Mutex // one batch at a time, as a service may ask from many requests at once
}

// Start loads ONNX Runtime from $ONNXRUNTIME_LIB or Homebrew's place, if
// it isn't loaded already. Stop releases it.
func Start() error {
	if ort.IsInitialized() {
		return nil
	}
	return onnxdemo.Start(onnxdemo.Library())
}

// Stop releases ONNX Runtime, once every Classifier is closed.
func Stop() error { return onnxdemo.Stop() }

// Load loads the classifier from dir, once Start has loaded ONNX Runtime.
// Close it when done.
func Load(dir string) (*Classifier, error) { return LoadThreads(dir, 0) }

// LoadThreads is Load, its session running on threads threads, or as
// many as ONNX Runtime chooses, the machine's cores, if threads is 0.
func LoadThreads(dir string, threads int) (*Classifier, error) {
	tok, err := wordpiece.Load(filepath.Join(dir, "vocab.txt"))
	if err != nil {
		return nil, err
	}
	labels, err := readLines(filepath.Join(dir, "labels.txt"))
	if err != nil {
		return nil, err
	}
	if len(labels) == 0 || slices.Contains(labels, "") {
		return nil, fmt.Errorf("%s: labels.txt: want a kind a line, and no blank ones", dir)
	}
	var opts *ort.SessionOptions
	if threads > 0 {
		if opts, err = ort.NewSessionOptions(); err != nil {
			return nil, err
		}
		defer opts.Destroy()
		if err := opts.SetIntraOpNumThreads(threads); err != nil {
			return nil, err
		}
	}
	session, err := ort.NewDynamicAdvancedSession(filepath.Join(dir, "model.onnx"),
		[]string{"input_ids", "attention_mask", "token_type_ids"},
		[]string{"logits"}, opts)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", dir, err)
	}
	return &Classifier{Labels: labels, BatchSize: BatchSize, tok: tok, session: session}, nil
}

// Open starts ONNX Runtime and loads the classifier from Dir, for a
// program run from the lab's folder. Call Close, then Stop, when done.
func Open() (*Classifier, error) {
	if err := Start(); err != nil {
		return nil, fmt.Errorf("ONNX Runtime: %w (docs/SETUP.md)", err)
	}
	c, err := Load(Dir)
	if err != nil {
		return nil, fmt.Errorf("the classifier: %w (python/bin/export_classifier.py, docs/SETUP.md)", err)
	}
	return c, nil
}

// Close releases the model.
func (c *Classifier) Close() error { return c.session.Destroy() }

// Kinds returns each pair's kind: the label of its largest logit.
func (c *Classifier) Kinds(ps []Pair) ([]string, error) {
	ls, err := c.Logits(ps)
	if err != nil {
		return nil, err
	}
	kinds := make([]string, len(ls))
	for i, l := range ls {
		kinds[i] = c.Labels[argmax(l)]
	}
	return kinds, nil
}

// Ranked returns, for each line and its heading, the kinds from the
// likeliest to the least: the form sieve.Options.Classify takes.
func (c *Classifier) Ranked(headings, texts []string) ([][]string, error) {
	return c.RankedContext(context.Background(), headings, texts)
}

// RankedContext is Ranked, stopping between its batches once ctx is
// done, with ctx's error (2026-0114's D1): a batch takes a few
// milliseconds, so the work stops soon after the caller stops waiting.
func (c *Classifier) RankedContext(ctx context.Context, headings, texts []string) ([][]string, error) {
	ps := make([]Pair, len(texts))
	for i := range ps {
		ps[i] = Pair{headings[i], texts[i]}
	}
	ls, err := c.logits(ctx, ps)
	if err != nil {
		return nil, err
	}
	out := make([][]string, len(ls))
	for i, l := range ls {
		order := make([]int, len(l))
		for j := range order {
			order[j] = j
		}
		slices.SortStableFunc(order, func(a, b int) int { return cmp.Compare(l[b], l[a]) })
		out[i] = make([]string, len(order))
		for j, k := range order {
			out[i][j] = c.Labels[k]
		}
	}
	return out, nil
}

// Logits returns each pair's logits, one for each of Labels. A pair
// given more than once is run once, as ads repeat lines (27% of the
// lines the sieve leaves in a run are repeats). The pairs are run
// shortest first, so that each batch is padded little: a pair's logits
// don't depend on the others in its batch (D4), and this halves the time.
func (c *Classifier) Logits(ps []Pair) ([][]float32, error) {
	return c.logits(context.Background(), ps)
}

// logits is Logits, stopping between batches once ctx is done.
func (c *Classifier) logits(ctx context.Context, ps []Pair) ([][]float32, error) {
	first := make(map[Pair]int, len(ps)) // each distinct pair's place in es
	of := make([]int, len(ps))           // each pair's place in es
	var es []wordpiece.Encoding
	for i, p := range ps {
		j, ok := first[p]
		if !ok {
			j = len(es)
			first[p] = j
			es = append(es, c.tok.Pair(p.Heading, p.Text))
		}
		of[i] = j
	}
	order := make([]int, len(es))
	for i := range order {
		order[i] = i
	}
	slices.SortStableFunc(order, func(a, b int) int { return len(es[a].IDs) - len(es[b].IDs) })

	distinct := make([][]float32, len(es))
	size := max(c.BatchSize, 1) // a size below one would never move on
	batch := make([]wordpiece.Encoding, 0, size)
	for start := 0; start < len(order); start += size {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		these := order[start:min(start+size, len(order))]
		batch = batch[:0]
		for _, i := range these {
			batch = append(batch, es[i])
		}
		ls, err := c.batch(batch)
		if err != nil {
			return nil, err
		}
		for k, i := range these {
			distinct[i] = ls[k]
		}
	}
	out := make([][]float32, len(ps))
	for i, j := range of {
		out[i] = distinct[j]
	}
	return out, nil
}

// batch runs one batch of encoded pairs.
func (c *Classifier) batch(es []wordpiece.Encoding) ([][]float32, error) {
	ids, types, mask, length := c.tok.Batch(es)
	shape := ort.NewShape(int64(len(es)), int64(length))

	var inputs []ort.Value
	defer func() {
		for _, v := range inputs {
			v.Destroy()
		}
	}()
	for _, data := range [][]int64{ids, mask, types} {
		t, err := ort.NewTensor(shape, data)
		if err != nil {
			return nil, err
		}
		inputs = append(inputs, t)
	}
	k := int64(len(c.Labels))
	logits, err := ort.NewEmptyTensor[float32](ort.NewShape(int64(len(es)), k))
	if err != nil {
		return nil, err
	}
	defer logits.Destroy()
	c.mu.Lock()
	err = c.session.Run(inputs, []ort.Value{logits})
	c.mu.Unlock()
	if err != nil {
		return nil, err
	}

	data := logits.GetData()
	out := make([][]float32, len(es))
	for i := range out {
		out[i] = append([]float32(nil), data[int64(i)*k:int64(i+1)*k]...)
	}
	return out, nil
}

func argmax(xs []float32) int {
	best := 0
	for i, x := range xs {
		if x > xs[best] {
			best = i
		}
	}
	return best
}

func readLines(path string) ([]string, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var lines []string
	sc := bufio.NewScanner(strings.NewReader(string(b)))
	for sc.Scan() {
		lines = append(lines, sc.Text())
	}
	return lines, sc.Err()
}
