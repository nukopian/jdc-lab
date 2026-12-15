# 2026-0116. The cache, and the figures for deploying

**Status:** shipped, unreleased

**Decisions:** D1 settled: the classifier's verdicts and whole ads'
results cached, the vectors' key defined. D2 settled: an interface of
bytes by key, a store's failure logged, never failing a request. D3
settled: `sieved` caches by default, in 256 MiB. D4 settled: the
figures taken by a lab command.

**Origin:** roadmap 2026-0116, split from 2026-0061, whose
[record](2026-0061-the-service-grown-into-a-proof-of-concept.md) keeps
the decisions behind it (D6)

**Depends on:** 2026-0113

**Started:** 2026-12-15

## Decisions

2026-0061's D6 named the cache's keys: vectors by a hash of the text
embedded, with the embedder's model and dimensions; chunks and facts by
the input, with the sieve's version. Before settling what to build, the
repeats were counted, over every ad of the run (29,240), with the
classifier, on 2026-12-15:

| What repeats | In all | Distinct | Repeats |
|---|---|---|---|
| ads as sent: title, HTML and locations | 29,240 | 28,928 | 1.1% |
| the texts the ads sieve to | 29,240 | 26,667 | 8.8% |
| the lines the classifier is asked about, with their headings | 79,487 | 57,585 | 27.6% |

The classifier is most of an ad's cost (every ad in about 4.5 minutes
with it, 42 s without), and more than a quarter of what it's asked has
been asked before, mostly boilerplate recurring across ads. Each was
settled as recommended, at the maintainer's word, on 2026-12-15.

- [x] **D1.** What does the cache hold? The options: the classifier's
  verdicts and whole ads' results; whole ads alone, as D6 had it; or
  the verdicts alone. **Settled: both.** The verdicts, keyed by the
  classifier's ID, the heading and the text, would save about 28% of
  the classifier's calls in this sample alone; whole ads, keyed by the
  sieve's version and the ad, about 1% here, but more for ads sent
  again over time, as a rules release re-sends every ad. The vectors'
  key is defined, as D6 has it, but nothing is stored under it until
  there's an embedder.
- [x] **D2.** What shape is the interface? The options: values as bytes,
  by key, or typed methods for each kind. **Settled: bytes by key,**
  `Get` and `Set` with a context, so that Redis or any other store fits
  behind it without knowing the sieve's types. A store's failure is
  logged with its code, and the work is done as if it had missed: a
  cache never fails a request. The one in memory drops the least
  recently used, bounded in bytes.
- [x] **D3.** Does `sieved` cache by default? The options: on, in
  256 MiB, or off unless set. **Settled: on,** `-cache-size` and
  `SIEVE_CACHE_SIZE`, 0 for none: every distinct verdict of the sample
  would fit in a few megabytes, so it's cheap, and the demo gains.
- [x] **D4.** How are the figures taken, so later ones compare like for
  like? The options: a lab command, or Go benchmarks. **Settled: a lab
  command,** timing single ads and batches through the library or a
  running `sieved`, over a run's ads, reporting the median, p95, p99,
  ads a second, CPU time an ad and peak memory, with the commit, the
  machine, the load and the date. Benchmarks with benchstat are
  standard, but they don't time `sieved` over HTTP or read the load.

## The plan

1. **The cache.** In `pkg/sieve`: a `Cache` interface, `Get(ctx, key)`
   and `Set(ctx, key, value)`, bytes by key; `Options.Cache`; an
   implementation in memory, least recently used, bounded in bytes. The
   sieve wraps its classifier so that each line's verdict is asked of
   the cache first, and caches each ad's result, all its artefacts,
   giving back those asked for. The keys are hashes, each with a prefix
   naming its kind and its format's version, so a change to either
   never reads an old value as new. A vectors' key function for the
   embedder to come. A store's failure is a new `SIV` code, a warning.
   Tests: a differential one, every ad of a sample the same with the
   cache as without; a hit that doesn't ask the classifier; a store
   that fails, and the request answered.
2. **`sieved`.** `-cache-size`, 256 MiB, 0 for none; hits and misses
   as OpenTelemetry metrics, by kind.
3. **The command.** `cmd/sieve-figures`, over a run's ads: through the
   library, single ads and batches of the server's largest, with and
   without the classifier and the cache, or against a running `sieved`
   by its address; the figures above, and the conditions. It replaces
   this record's count of repeats, as a mode of its own.
4. **The figures,** on a quiet machine: CPU and memory per ad, resting
   and at the largest batch, with and without the classifier; how often
   the verdicts repeat, and the cache's hits over the run; how many
   distinct texts. Then, without the classifier, how much of an ad's
   time reading facts takes, and what grammar's 2026-0026 (the lab's
   own checks of a phrase's first word dropped, now that grammar
   rejects by needs) and 2026-0027 (a rejected search allocating
   nothing, in a working copy) would save; handed to grammar's
   `TODO.md` if they pay.
5. **Documents.** PIPELINE.md gets the figures, with their conditions;
   SETUP.md the cache's setting and the command; the README and the
   CHANGELOG say so.

**Done when** the library caches through the interface, and the
figures are in PIPELINE.md.

## What happened

**The cache.** As planned, with one change: the lookups are counted in
the library, as `sieve.cache.lookups` by kind and hit, not in `sieved`,
so any program built on the library has them. Over the same 500 ads as
2026-0114's check, `sieved` with the cache matched chunkd's chunks and
totals, every ad, sent once and again: the first pass shares verdicts
across ads, and the second is answered from the cache whole. Twin ads
in the same request both miss, as each is looked up before either is
placed; across requests, the second is a hit. Not worth handling until
a figure says otherwise.

**The command.** `cmd/sieve-figures`, with its work in
`internal/figures`. Its first version called memory "resting" that was
the peak so far, swollen by reading every ad of the run, 159 MB against
27 MB once it read only the ads it needed; it now says "peak before the
timed pass". The count of repeats in the Decisions was taken by a
throwaway program, now `-repeats`.

**The memory.** Over a full run of 29,240 ads in batches of 50, the
library's peak was about 424 MiB higher with a 256 MiB cache than
without: Go lets its heap grow to about twice what it holds, and a
cache is held. So `sieved` limits Go's heap softly to the cache's size
and 128 MiB more, unless `GOMEMLIMIT` sets a limit. Measured on
`sieved` itself, by `/usr/bin/time -l`, at 7b9123c on the M2, each run
once, starting at load 1.5 to 1.6:

| `sieved`, 256 MiB cache | peak memory | ads a second | batch median, p99 |
|---|---|---|---|
| no limit | 695 MiB | 132.2 | 375 ms, 595 ms |
| `GOMEMLIMIT=384MiB` | 588 MiB | 132.5 | 374 ms, 591 ms |
| its own limit, 384 MiB | 586 MiB | 128.9 | 382 ms, 629 ms |

The last two are the same setting, so their 3 percent apart is the
noise between runs. About 200 MiB of each is ONNX Runtime's, outside
Go's heap and the limit. `sieve-figures` now labels memory in MiB, as
its figures always were, and gives the wall time an ad beside the rate.

**The figures.** In PIPELINE.md's section on `sieved`, with their
conditions; the outputs, with a README saying what each run was, are in
the private data store, under `figures/2026-12-15`. Over the whole run,
the cache made the library 13% quicker, as 23% of the verdicts' lookups
hit; whole ads hit 0.8%, which pays across runs, not within one. A
single ad with the classifier takes about 6 ms, of which HTTP and JSON
are about 6%; batches of 50 are a third quicker. Finding facts is 0.2
to 0.3 ms of an ad, and is done whether asked for or not, as lines are
placed by them; asking for chunks alone saved nothing measurable.

**Changes from the plan.** Step 4's grammar items were not measured
here. The lab's own checks of a phrase's first word were already gone,
dropped on 2026-12-12 with grammar v0.5.6 (PIPELINE.md, reading facts).
grammar 2026-0027, a rejected search allocating nothing, stays on
grammar's roadmap, for its next session: it measured 2.4% of reading
facts, and reading facts is under 1% of an ad's CPU with the
classifier, so the sieve would gain little from it; there's nothing to
hand to grammar's `TODO.md`. The memory limit was not planned: the
figures showed a 256 MiB cache costing about 424 MiB at the peak.

**Outcome against Done when.** Met: the library caches through the
interface, `sieved` by default, and the figures are in PIPELINE.md.

**The wash-up.** With a cache, a classifier that ranked one line too
many had its verdicts matched to the wrong lines: the ad was answered
as placed, and both the verdicts and the ad were kept. One too few
failed the ad, but kept verdicts for lines they weren't about. Without
a cache, both fail the ad. `TestCacheMiscounted` reproduced both; an
answer for the wrong number of lines now fails the ad either way, and
nothing of it is kept. The way `sieved`'s memory was measured is in
SETUP.md, so it can be taken again.
