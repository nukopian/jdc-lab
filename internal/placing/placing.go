// Package placing sets the sieve up as the programs' flags ask, so that
// chunk, chunkd, lines, retrieval-set, shape and view do it alike: the
// headings it has learned, from the private data store, and the
// classifier, from ONNX Runtime.
package placing

import (
	"errors"
	"fmt"
	"io/fs"
	"log"
	"os"

	"github.com/nukopian/jdc-lab/internal/classifier"
	"github.com/nukopian/jdc-lab/internal/sieve"
	psieve "github.com/nukopian/jdc-lab/pkg/sieve"
	"github.com/nukopian/jdc-lab/pkg/sieve/onnx"
)

// Sieve returns the sieve's options for program prog: with the learned
// headings if learned is set, saying so where there are none to read
// (sieve.LearnedIf), and the classifier if classify is set. Close the
// classifier with done, when the options are no longer used.
func Sieve(prog string, classify, learned bool) (o sieve.Options, done func(), err error) {
	done = func() {}
	o.Learned, err = sieve.LearnedIf(learned, func(s string) { log.Print(prog + ": " + s) })
	if err != nil {
		return o, done, err
	}
	if classify {
		c, err := classifier.Open()
		if err != nil {
			return o, done, fmt.Errorf("%v; or -classify=false, without it", err)
		}
		o.Classify = c.Ranked
		done = func() { c.Close() }
	}
	return o, done, nil
}

// Library returns the library's sieve for program prog, as Sieve's
// options have it: knowing places, a line each; with the learned
// headings if learned is set, saying so where there are none to read;
// and the classifier if classify is set, its files checked against their
// manifest. Close the classifier with done, when the sieve is no longer
// used.
func Library(prog string, classify, learned bool, places []byte) (s *psieve.Sieve, done func(), err error) {
	done = func() {}
	o := psieve.Options{Places: places}
	if learned {
		o.Learned, err = os.ReadFile(sieve.LearnedFile)
		if errors.Is(err, fs.ErrNotExist) {
			log.Print(prog + ": no learned headings at " + sieve.LearnedFile + ", in the private data store: placing without them (roadmap 2026-0081)")
		} else if err != nil {
			return nil, done, err
		}
	}
	if classify {
		c, err := onnx.Load(classifier.Dir)
		if err != nil {
			return nil, done, fmt.Errorf("%v; or -classify=false, without it", err)
		}
		o.Classifier, done = c, func() { c.Close() }
	}
	s, err = psieve.New(o)
	return s, done, err
}
