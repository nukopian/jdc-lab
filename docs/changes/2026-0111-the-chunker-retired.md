# 2026-0111. The chunker retired

**Status:** in progress

**Decisions:** D1 settled: the boilerplate stage and its `repeated.tsv`
stay; only what carries their verdicts into placing lines goes. D2
settled: the facts-as-filters test reads the sieve's facts, the change
counted, not rerun. D3 settled: 2026-0040's training chain retired with
the chunker, its figures kept as dated history.

**Origin:** roadmap 2026-0111

**Depends on:** nothing

**Started:** 2026-12-12

## Decisions

- [x] **D1.** Do the boilerplate stage and its `repeated.tsv` stay,
  with nothing placing lines by them? Yes, on 2026-12-12. Besides the
  chunker, two readers need them: `view`, whose picking of ads to show
  sets aside those over half boilerplate, and `retrieval-set`, whose
  "own" text for the retrieval test (2026-0010) is an ad's text without
  its boilerplate. Taking the stage out would move the retrieval test's
  figures and the ads `view` shows, against this item's Done when. What
  goes is what carries the verdicts into placing lines: the sieve's
  unused `boilerplate` parameter, and the verdicts that `chunk`,
  `chunkd`'s service, `shape` and `lines` pass to the chunker. Whether
  the stage itself should ever go is left unasked, as nothing needs it.
- [x] **D2.** `retrieval-set` builds the facts-as-filters test
  (2026-0034) with each ad's work patterns taken from the chunker's
  facts (`retrieval.ListingOf` is given `chunk.AdOf`'s result). With
  the chunker gone, it takes them from the sieve's. The listings may
  change, so the test's figures of 2026-11-03 could no longer be
  rebuilt as they were; rerunning it is about 40 minutes of ranking on
  a GPU and a round of judging. The options:
  1. **The sieve's facts, the change counted, the test not rerun:**
     count the listings whose work patterns change, record the count
     here, and let PIPELINE.md's 2026-11-03 figures stand as dated
     history, saying they came from the chunker's facts.
  2. The sieve's facts, and the test rerun and judged again, as part of
     this item.
  3. The chunker's facts kept for this one program, which keeps the
     chunker alive and fails this item's Done when.

  Recommended: 1. The test measured filtering, not the chunker, and
  its findings (filtering on a place or a part-time pattern pays) don't
  hinge on a few listings; a rerun, if wanted, is work of its own.

  Settled as recommended, 1, on 2026-12-12.
- [x] **D3.** What becomes of 2026-0040's training chain, which starts
  from the chunker's lines? `lines`, without `-sieve`, writes every line
  as the chunker places it, with the flags its rules raise where
  they're unsure and the split of ads held back for testing. `trainset`
  builds the classifier's training set from it, and `testset`,
  `labelcheck` and `testscore` read it too; `sievecheck` (2026-0079)
  compares the sieve with it. The training set and the judgements it
  was built from are kept in the private data store, and the classifier
  trained on them is unaffected. The figures the chain gave, such as
  the test lines placed right (the sieve with the classifier 80%, the
  rules alone 59%), would stand as dated history, as they couldn't be
  rebuilt. The options:
  1. **Retired with the chunker:** `lines` keeps only the sieve's
     lines, and `trainset`, `testset`, `labelcheck`, `sievecheck` and
     the chunker's side of `testscore` go; PIPELINE.md and the README
     give their figures with the date and the chunker they came from,
     and 2026-0097's blind error rates stay the measure of the sieve.
     Training a classifier again from the sieve's lines would be an
     item of its own, if one is ever wanted.
  2. The chunker kept, frozen, for the training chain alone, which
     fails this item's Done when and leaves 2026-0113 rewiring code
     beside it.
  3. The chain moved onto the sieve's lines now, with flags of the
     sieve's own: new work, larger than this item.

  Recommended: 1. The classifier is trained and in use, and nothing
  planned retrains it. Taking the chain out does make this item bigger
  than its M (3), likely L (5), as it touches six programs more and
  the documents that describe them.

  Settled as recommended, 1, on 2026-12-12, and the item resized to
  L (5).

## The plan

**Serves:** structure

**What:** take out the chunker's placing of lines, which the sieve
(2026-0079) has replaced: the `-chunker` flags of `chunk`, `chunkd`,
`view` and `pipeline`, and chunkd's "By the chunker" switch; the sieve's
unused `boilerplate` parameter, and the verdicts passed to the chunker
by `chunk`, chunkd's service, `shape` and `lines`; `lines` without
`-sieve` and the training chain that reads it (`trainset`, `testset`,
`labelcheck`, `testscore`, `sievecheck`), as D3; `retrieval-set` onto
the sieve's facts, as D2; and the comparisons and figures in the
documents that set the two side by side. The boilerplate stage and
`repeated.tsv` stay (D1), as do the chunk types, `chunk.SectionsOf` and
the helpers the sieve builds on.

**Why:** the chunker has served its turn; 2026-0113 rewires chunkd and
the sieve's entry points, and with the chunker gone first, that code
changes once, not twice.

**Steps,** on `experiment/2026-0111-the-chunker-retired`, from
`develop` at the commit that starts it, so `develop` is untouched until
the end:

1. **Baseline.** `pipeline run claude/before` at the branch's start,
   and `retrieval-set` into `data/runs/claude/before-retrieval`, to
   count D2's listings.
2. **The code.** Everything in What, then what staticcheck's U1000
   finds unused in `internal/chunk` and elsewhere once the chunker's
   entry points are gone; tests that tested only the chunker go with
   it. `scripts/test-all.sh` passes.
3. **Measure.** `pipeline run claude/after` and `pipeline compare
   claude/before claude/after`: no figure moves. `retrieval-set` again,
   and the listings whose work patterns changed counted. The
   2026-12-01 sample's run rebuilt without its chunker build.
4. **Documents.** PIPELINE.md, the README, KINDS.md and SETUP.md speak
   of the sieve alone, with the chain's and 2026-0034's figures dated;
   the CHANGELOG; this record finished; the roadmap item gone.
5. **Merge.** `develop` fast-forwarded to the branch, pushed, CI green.

If a step goes wrong, the branch is dropped and `develop` stands as it
was.

**Done when** nothing places lines by the chunker, every program and
document speaks of the sieve alone, and the run's figures are
unchanged.

## What happened

Nothing yet.
