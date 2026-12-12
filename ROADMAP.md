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
commits is 2026-0007. Last id: 2026-0117.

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

The service, split from 2026-0061, whose
[record](docs/changes/2026-0061-the-service-grown-into-a-proof-of-concept.md) keeps the decisions behind each piece.

### 2026-0111. The chunker retired

**Serves:** structure

**Added:** 2026-12-11, while discussing 2026-0061's contract; to Next
2026-12-12, to go before 2026-0113. **Size:** M (3)

**Record:** [2026-0111](docs/changes/2026-0111-the-chunker-retired.md), open: D1 settled, the boilerplate stage stays; D2 and D3 open, the facts-as-filters test's work patterns and the classifier's training chain.

**What:** take out the chunker's placing of lines, which the sieve
(2026-0079) has replaced, and the `-chunker` flags of `chunk`, `chunkd`,
`view` and `pipeline`, with the figures and comparisons in PIPELINE.md
that set the two side by side; and the sieve's `boilerplate` parameter,
which it never uses. The chunk types and `chunk.SectionsOf`, which the
sieve builds on, stay; whether the boilerplate stage and its
`repeated.tsv` stay, with nothing placing lines by them, is the first
thing to settle.

**Why:** the chunker was a useful experiment and has served its turn;
2026-0113 rewires chunkd and the sieve's entry points, and with the
chunker gone first, that code changes once, not twice.

**Done when** nothing places lines by the chunker, every program and
document speaks of the sieve alone, and the run's figures are unchanged.

### 2026-0113. The sieve as a library

**Serves:** deployment

**Split from:** 2026-0061, on 2026-12-12. **Size:** L (5)

**Depends on:** 2026-0111

**Record:** [2026-0113](docs/changes/2026-0113-the-sieve-as-a-library.md), open: its decisions settled, the `SIV` diagnostics and refinements to them.

**What:** one public package over the lab's `internal/` packages, as
2026-0061's D1, D3 to D5 and D8 have it: plain options, the classifier
and the embedder passed in; batches of ads, the caller naming the
artefacts it wants, a status for each ad; the version stamp, from
artefacts checked against a manifest of their checksums; OpenTelemetry's
API only. Its tests sit in an external test package, and one checks the
output depends only on the input and the version; chunkd's pages use it.

**Why:** the service, and any caller that wants the sieve in its own
process, build on it; it's the API that later moves to a repository of
its own (2026-0117).

**Done when** chunkd runs on the library with its pages unchanged, and
the library's documentation and examples say how to call it.

### 2026-0114. sieved, the service

**Serves:** deployment

**Split from:** 2026-0061, on 2026-12-12. **Size:** L (5)

**Depends on:** 2026-0113

**What:** a public HTTP handler package and a thin command, `sieved`,
as 2026-0061's D3, D8 and D9 have them: `/v1/parse`, `/health` and
`/v1/ready`; load shed, deadlines passed through, limits and fixed
error codes; flags with environment variables; a graceful shutdown;
OpenTelemetry's SDK over OTLP, off when unconfigured; a page to try it
behind `-try`. chunkd's `POST /api/chunk` goes.

**Why:** anything that isn't Go, and the demo, call the sieve over HTTP.

**Done when** `sieved` answers `/v1/parse` for a batch with the same
chunks as chunkd gives, sheds load and stops cleanly under test, and
PIPELINE.md and SETUP.md say how to run it.

### 2026-0115. The image and the demo

**Serves:** deployment

**Split from:** 2026-0061, on 2026-12-12. **Size:** M (3)

**Depends on:** 2026-0114

**What:** one image for amd64 and arm64, as 2026-0061's D2 and D7 have
it: ONNX Runtime built in, a non-root user, the models and learned
headings mounted read-only; a compose file for the demo; CI building
both architectures.

**Why:** machines differ, and a compose file runs alike on each.

**Done when** a fresh clone, with the models and headings supplied,
starts the demo with one command on arm64 and amd64, as SETUP.md says.

### 2026-0116. The cache, and the figures for deploying

**Serves:** deployment

**Split from:** 2026-0061, on 2026-12-12. **Size:** M (3)

**Depends on:** 2026-0113

**What:** the cache interface with one implementation in memory, keyed
as 2026-0061's D6 has it; and the figures a deployment needs: CPU and
memory per ad, resting and at the largest batch, with and without the
classifier; how often the classifier's verdicts repeat across ads; how
many distinct texts the ads sieve to.

**Why:** a durable store, the containers' limits and their batch caps
are chosen by whoever deploys it, and these figures are what they'd
choose by.

**Done when** the library caches through the interface, and the
figures are in PIPELINE.md.

## Later

Nothing.

## Ideas

An idea is a heading with its id, the date it was added, its size, and
a line or two on what and why. Each wash-up prunes them: each is kept,
promoted to Later or Next with its id, or dropped.

### 2026-0112. The sieved text's efficacy, measured in a search engine

**Added:** 2026-12-12, moved out of 2026-0061 (its D10). **Size:** L (5)

**Depends on:** 2026-0114

Whether embedding the sieved text rather than the ad as written makes
search better, for less, measured in a search engine, with only the
embedded text changed; real queries, drawn from the frequent, the
middle and the long tail; pooled ads graded for each
query, a judge's grades checked against a person's first; the rule for
going ahead written before the results; and the difference paired by
query, with confidence intervals.

### 2026-0117. The sieve in a repository of its own

**Added:** 2026-12-12, from 2026-0061's D1. **Size:** M (3)

**Depends on:** 2026-0113

Once the library's API has stood unchanged for a release or two, with
no caller waiting on a change, move the sieve, its packages and the
handler package to a repository of its own, as grammar and scalar are,
and have the lab use it as any caller would.
