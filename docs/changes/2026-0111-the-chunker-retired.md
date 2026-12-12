# 2026-0111. The chunker retired

**Status:** open

**Decisions:** D1 settled: the boilerplate stage and its `repeated.tsv`
stay; only what carries their verdicts into placing lines goes. D2
open: the facts-as-filters test's work patterns, read from the sieve's
facts in place of the chunker's. D3 open: the classifier's training
chain, which starts from the chunker's lines.

**Origin:** roadmap 2026-0111

**Depends on:** nothing

**Started:** not yet; D2 and D3 are open.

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
- [ ] **D2.** `retrieval-set` builds the facts-as-filters test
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
- [ ] **D3.** What becomes of 2026-0040's training chain, which starts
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

## The plan

To be written when work starts.

## What happened

Nothing yet.
