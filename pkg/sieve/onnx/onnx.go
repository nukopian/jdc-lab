// Package onnx gives the sieve its classifier, the lab's fine-tuned
// MiniLM-L6, run by ONNX Runtime, which this package needs, through
// cgo: the sieve itself stays plain Go.
//
// ONNX Runtime's shared library is found at $ONNXRUNTIME_LIB, or where
// Homebrew puts it. The classifier's folder holds model.onnx, vocab.txt
// and labels.txt, and a manifest of their checksums, SHA256SUMS, which
// Load checks them against.
package onnx

import (
	"context"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"sync"

	"github.com/nukopian/jdc-lab/internal/classifier"
	"github.com/nukopian/jdc-lab/pkg/sieve"
)

// The files a classifier's folder must hold, each in its manifest.
var files = []string{"model.onnx", "vocab.txt", "labels.txt"}

// A Classifier is the sieve's classifier, run by ONNX Runtime. It
// satisfies sieve.Classifier, and is safe for use by several
// goroutines at once, one call running at a time.
type Classifier struct {
	mu sync.Mutex
	c  *classifier.Classifier
	id string
}

// An Option changes how Load loads a classifier.
type Option func(*settings)

type settings struct{ threads int }

// Threads has the classifier run on n threads, rather than as many as
// the machine has cores, which ONNX Runtime takes by default even in a
// container given a share of them. It changes how fast the classifier
// runs, never what it answers, so it isn't in the version stamp.
func Threads(n int) Option { return func(s *settings) { s.threads = n } }

// Load starts ONNX Runtime, if it hasn't been, and loads the classifier
// from dir, once its files match their manifest.
func Load(dir string, opts ...Option) (*Classifier, error) {
	var set settings
	for _, o := range opts {
		o(&set)
	}
	sums, err := sieve.Checked(dir, files...)
	if err != nil {
		return nil, err
	}
	if err := classifier.Start(); err != nil {
		return nil, sieve.ArtefactMissing.Wrap(err, "ONNX Runtime", err)
	}
	c, err := classifier.LoadThreads(dir, set.threads)
	if err != nil {
		return nil, sieve.ArtefactMissing.Wrap(err, dir, err)
	}
	// The id covers every file, as any of them changes the answers:
	// labels in another order, or another vocabulary, as much as the
	// model.
	h := sha256.New()
	for _, f := range files {
		fmt.Fprintf(h, "%s  %s\n", sums[f], f)
	}
	return &Classifier{c: c, id: fmt.Sprintf("%s sha256:%.12x", filepath.Base(dir), h.Sum(nil))}, nil
}

// Rank gives, for each text read with its heading, the kinds likeliest
// first. Once ctx is done it stops, between its batches of eight, with
// ctx's error.
func (c *Classifier) Rank(ctx context.Context, headings, texts []string) ([][]string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.c.RankedContext(ctx, headings, texts)
}

// ID names the classifier: its folder's name, and the start of a
// checksum of its files' checksums.
func (c *Classifier) ID() string { return c.id }

// Close frees the classifier's session, once its calls are done.
func (c *Classifier) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.c.Close()
}

// The environment variables OptionsFromEnv reads.
const (
	// EnvClassifier is the classifier's folder; unset, the sieve runs
	// on rules alone.
	EnvClassifier = "SIEVE_CLASSIFIER"
	// EnvLearned is the learned headings' file; unset, there are none.
	EnvLearned = "SIEVE_LEARNED"
	// EnvPlaces is the places' file, a name a line; unset, there are
	// none.
	EnvPlaces = "SIEVE_PLACES"
	// EnvThreads is how many threads the classifier runs on; unset, or
	// 0, as many as the machine has cores.
	EnvThreads = "SIEVE_THREADS"
)

// OptionsFromEnv builds a sieve's options from the environment, as a
// service would: the classifier from $SIEVE_CLASSIFIER, on
// $SIEVE_THREADS threads, the learned headings from $SIEVE_LEARNED, and
// the places from $SIEVE_PLACES, each left out if its variable is unset. Close the classifier with
// done, once the sieve is no longer used.
func OptionsFromEnv() (o sieve.Options, done func() error, err error) {
	done = func() error { return nil }
	threads := 0
	if v := os.Getenv(EnvThreads); v != "" {
		if threads, err = strconv.Atoi(v); err != nil || threads < 0 {
			return o, done, sieve.InvalidSetting.With(EnvThreads, v, "want a whole number of threads, or 0 for one a core")
		}
	}
	for _, f := range []struct {
		env string
		to  *[]byte
	}{{EnvLearned, &o.Learned}, {EnvPlaces, &o.Places}} {
		if path := os.Getenv(f.env); path != "" {
			if *f.to, err = os.ReadFile(path); err != nil {
				return o, done, sieve.ArtefactMissing.Wrap(err, path, err)
			}
		}
	}
	if dir := os.Getenv(EnvClassifier); dir != "" {
		c, err := Load(dir, Threads(threads))
		if err != nil {
			return o, done, err
		}
		o.Classifier, done = c, c.Close
	}
	return o, done, nil
}
