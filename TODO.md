# To do

## Roadmap 2026-0079, step 4: the header block

**From:** jdc-lab's session, 2026-12-08 (jdc-lab a7fa37279a82a13e6cd8c3b9e506708ecb79b5d3, step 3 committed with this task)
**Waiting on:** nothing

**What:** the sieve's second step (D7 of the
[record](docs/changes/2026-0079-a-sieve-beside-the-chunker.md)): the
lines atop the ad, before its first sentence, the chunker's header
flag, distilled. Facts are out already (step 3); what's left that's the
title again, by a looser match than every word (a share of its words,
or its words in any order), is the title's; places with no postcode are
the details, by the gazetteer (`internal/gazetteer`); what's left goes
on to the next steps.

**What's known:** of 9,461 header lines, 3,142 hold a fact, 267 have
only the title's words, and 6,052 are left: the title in other words or
longer, places, shifts, headings and perks (the record's Measured
first). `chunk.Lines` gives the header flag; `internal/chunk/places.go`
and the gazetteer find places.

**Steps:** a step in `internal/sieve` after facts; the title match and
the places, each counted on every ad with `cmd/lines -sieve`; 40 lines
of each judged, as step 3's were.

**Done when** each rule's lines are counted on every ad, a sample of
each judged, and the record says what each took.
