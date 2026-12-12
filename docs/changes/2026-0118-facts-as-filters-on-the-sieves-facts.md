# 2026-0118. Facts as filters, on the sieve's facts

**Status:** in progress

**Decisions:** None open: the test as 2026-0034 ran it, its rubric and
its verdicts reused.

**Origin:** roadmap 2026-0118, from 2026-0111's measurement

**Depends on:** 2026-0111

**Started:** 2026-12-12

## The plan

**Serves:** metadata

**What:** run 2026-0034's test of facts as filters
([record](2026-0034-metadata-as-filters-in-the-retrieval-test.md))
again, now that `retrieval-set` takes each ad's work patterns from the
sieve's facts (roadmap 2026-0111), and see what filtering on them is
worth.

**Why:** filtering on facts rather than embedding them is the lab's
central claim, and its only measure, of 2026-11-03, is of the chunker's
facts. Since 2026-0111, the work patterns of 5,880 of 27,094 listings
(21.7%) differ: `contract` 4,047 to 1,713, `permanent` 7,178 to 5,970,
`remote` 180 to 761. Whether remote, read four times as often, is read
rightly, and whether contract, read less than half as often, lost what
was right, is what the test shows.

**What's known:** the test's ads' texts and its place queries are
unchanged, so the place figures should come out as before, a check
that the test reruns faithfully. The pattern queries are 24, not 20, as
remote now has enough ads for four, not one. A verdict is on an ad's
text for a query's pattern, and the texts are unchanged, so the 307 of
2026-11-03 stand where a query meets an ad again.

**Steps:**

1. `retrieval-set` on the `latest` run, by the sieve with the
   classifier, into `data/runs/latest/retrieval`.
2. `retrieval_facts.py rank`, then `pool`.
3. Each pooled ad a verdict for its query met before takes it; the rest
   are judged by the Claude judge, blind, by 2026-0034's rules
   (`judgements/2026-0034-judging.md`), unchanged.
4. `retrieval_facts.py score`, set beside 2026-11-03's, by pattern,
   with how the ads whose facts found the pattern were judged.
5. The new judgements to the private data store, shown to the
   maintainer first; PIPELINE.md, the README and the CHANGELOG say what
   it showed.

**Done when** the test's figures on the sieve's facts are in
PIPELINE.md beside the chunker's, each pattern's facts judged.

## What happened

Nothing yet.
