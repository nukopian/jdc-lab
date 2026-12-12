// Package placing sets the sieve up as the programs' flags ask, so that
// chunk, chunkd, lines, retrieval-set, shape and view do it alike: the
// headings it has learned, from the private data store, and the
// classifier, from ONNX Runtime.
package placing

import (
	"fmt"
	"log"

	"github.com/nukopian/jdc-lab/internal/classifier"
	"github.com/nukopian/jdc-lab/internal/sieve"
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
