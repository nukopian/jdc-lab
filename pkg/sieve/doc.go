// Package sieve places each line of a job ad in the part of the ad it
// belongs to, so that only the job's own text need be embedded: the
// title, summary, role, requirements and benefits are embedded; the
// details, the facts the ad states, are kept as metadata; and the
// boilerplate is left out.
//
// It works cheapest-first: rules place what they are sure of, and a
// classifier, if one is passed in, places only what is left. Without a
// classifier the sieve runs on rules alone, in plain Go.
//
// Callers send a batch of ads and name the artefacts they want back:
// the text to embed, the chunks it was made from, or the facts. Each ad
// in a batch has its own status, so an ad that panics doesn't fail the
// rest.
// Every answer carries a version stamp naming everything that shaped
// it, so the same ad and the same stamp always give the same answer.
//
// Failures are diagnostics with a code, SIVnnnS: SIV, a number in
// blocks that follow HTTP's meanings where they agree, and a severity
// letter, as SIV504E. docs/DIAGNOSTICS.md lists them all.
//
// The package is the library half of a module that is also a service,
// sieved; it is built in the jdc-lab repository first, and moves to a
// repository of its own once its API stands.
package sieve
