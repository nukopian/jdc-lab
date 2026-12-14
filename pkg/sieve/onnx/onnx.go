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

// Load starts ONNX Runtime, if it hasn't been, and loads the classifier
// from dir, once its files match their manifest.
func Load(dir string) (*Classifier, error) {
	sums, err := sieve.Checked(dir, files...)
	if err != nil {
		return nil, err
	}
	if err := classifier.Start(); err != nil {
		return nil, sieve.ArtefactMissing.Wrap(err, "ONNX Runtime", err)
	}
	c, err := classifier.Load(dir)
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
// first. It doesn't start if ctx is done by its turn; once started, it
// runs to the end.
func (c *Classifier) Rank(ctx context.Context, headings, texts []string) ([][]string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return c.c.Ranked(headings, texts)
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
)

// OptionsFromEnv builds a sieve's options from the environment, as a
// service would: the classifier from $SIEVE_CLASSIFIER and the learned
// headings from $SIEVE_LEARNED, each left out if its variable is
// unset. Close the classifier with done, once the sieve is no longer
// used.
func OptionsFromEnv() (o sieve.Options, done func() error, err error) {
	done = func() error { return nil }
	if path := os.Getenv(EnvLearned); path != "" {
		if o.Learned, err = os.ReadFile(path); err != nil {
			return o, done, sieve.ArtefactMissing.Wrap(err, path, err)
		}
	}
	if dir := os.Getenv(EnvClassifier); dir != "" {
		c, err := Load(dir)
		if err != nil {
			return o, done, err
		}
		o.Classifier, done = c, c.Close
	}
	return o, done, nil
}
