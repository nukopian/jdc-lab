# Roadmap

What the lab means to do, and why. The [CHANGELOG](CHANGELOG.md) says
what it has done, and the README's
[Where it stands](README.md#where-it-stands) where it is now.

Each item is something the lab should be able to do, or find out, and
names the part of the lab's question it serves:

- **structure:** finding an ad's parts, its headings, sections and
  boilerplate;
- **metadata:** facts with a definite value, such as salary and hours;
- **taxonomies:** links to skills and occupations;
- **embeddings:** which models, for which parts;
- **search:** whether any of it makes search better, for less;
- **deployment:** running it all from Go.

Items come in four groups, the most useful first in each:

- **Now:** being worked on, each with a plan detailed enough to pick up
  cold, in its [change record](docs/changes/README.md); never more than
  three, so that it stays a queue;
- **Next:** decided, but not started;
- **Later:** meant to be done, but not yet planned;
- **Ideas:** might be done, or never; kept so they aren't lost, in a
  line or two, newest last.

Each item has an id, its year and a serial, such as 2026-0007. The year
is when the item was added, and the serial counts from 0001, starting
again each year. An id is given when the item is added, whichever group
it goes in, and is kept as the item moves, so that 2026-0007 means the
same item in a commit message years later. It names the item's change
record, its line in the CHANGELOG ("(roadmap 2026-0007)") and any branch
for it. A `TODO.md` task with a record takes an id from the same
sequence, though it never appears here. Items numbered 1 to 53 before
2026-11-09 kept their numbers as serials, so "roadmap 7" in older
commits is 2026-0007. Last id: 2026-0112.

Each item has a size too, a guess at how much work it is, as a T-shirt
size and its story points: XS 1, S 2, M 3 and L 5. An item bigger than
L is split into items that aren't, each saying what it was split from
("Split from:"). An item that can't be done before another says so
("Depends on:"), and is never in a group ahead of it.

An item whose questions aren't all settled says so, and its record
lists them. Work on it starts only once each is settled, or moved to
another item or task.

When an item ships, it leaves here for the CHANGELOG, whose line for it
ends with its id and links to its record. An item that's dropped is
deleted, and the commit that drops it names its id. Unless a plan says
otherwise, its figures are from the first sample, `ads-20261024` (1,890
distinct ads), and its commands run from the lab's folder, with `RUN`
standing for a run's name (see [Before and after](docs/PIPELINE.md#before-and-after)).

## Now

Nothing.

## Next

Nothing.

## Later

### 2026-0061. The service grown into a proof of concept

**Serves:** deployment

**Moved:** to Later 2026-12-10, by the maintainer; to Next 2026-12-10, after the error rate, at the maintainer's word; to Later again 2026-12-10, at the maintainer's word. **Size:** L (5)

**Record:** [2026-0061](docs/changes/2026-0061-the-service-grown-into-a-proof-of-concept.md), open: ten decisions settled, two open.

**What:** grow 2026-0060's service towards what another system would
call: an ad in, every element of its representation out, its chunks,
what to embed, its facts as metadata, and later its taxonomy links and
vectors, behind an API that stays the same while what's behind it
changes, rules now and perhaps a model later (2026-0040).

**Why:** if the lab's representation of an ad ends behind a service,
starting from one keeps each step a working proof of concept, rather
than a port at the end.

**Done when** its questions are settled and planned in a record: the
API's contract and how it's versioned, which elements it returns, how
boilerplate is judged for an ad never seen, and how it would run beside
other services.

## Ideas

An idea is a heading with its id, the date it was added, its size, and
a line or two on what and why. Each wash-up prunes them: each is kept,
promoted to Later or Next with its id, or dropped.

### 2026-0111. The chunker retired

**Added:** 2026-12-11, while discussing 2026-0061's contract. **Size:** M (3)

The sieve (2026-0079) has replaced the chunker's placing of lines, which
was a useful experiment and has served its turn. Take out the chunker's
placing and the `-chunker` flags of `chunk`, `chunkd`, `view` and
`pipeline`, with the figures and comparisons in PIPELINE.md that set the
two side by side; and the sieve's `boilerplate` parameter, which it
never uses. The chunk types and `chunk.SectionsOf`, which the sieve
builds on, stay; whether the boilerplate stage and its `repeated.tsv`
stay, with nothing placing lines by them, is the first thing to settle.

### 2026-0112. The sieved text's efficacy, measured in a search engine

**Added:** 2026-12-12, moved out of 2026-0061 (its D10). **Size:** L (5)

**Depends on:** 2026-0061

Whether embedding the sieved text rather than the ad as written makes
search better, for less, measured in a search engine, with only the
embedded text changed; real queries, drawn from the frequent, the
middle and the long tail; pooled ads graded for each
query, a judge's grades checked against a person's first; the rule for
going ahead written before the results; and the difference paired by
query, with confidence intervals.
