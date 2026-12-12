# 2026-0118. Facts as filters, on the sieve's facts

**Status:** shipped in v0.14.0

**Decisions:** None open: the test as 2026-0034 ran it, its rubric and
its verdicts reused.

**Origin:** roadmap 2026-0118, from 2026-0111's measurement

**Depends on:** 2026-0111

**Started:** 2026-12-12, in cbc424c

**Finished:** 2026-12-12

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

- **Outcome:** as Done when. Over 27,094 distinct ads of the latest
  run, with `BAAI/bge-base-en-v1.5`, filtering on the sieve's facts
  beats embedding the fact on every pattern, by more than on the
  chunker's facts overall; but remote, as the sieve reads it, is wrong
  more often than right. Precision at 10, own text:

  | Queries | Embedded | Filtered | Filtered, 2026-11-03 |
  |---|---:|---:|---:|
  | 30 place | 0.330 | 0.647 | 0.657 |
  | 20 work pattern | 0.365 | 0.629 | 0.589 |

  The best the queries allow is 0.707 for places and now 0.812 for
  patterns. A filter on a pattern still can't let through 11% of the
  relevant ads, whose facts missed it.
- **By pattern,** precision at 10, own text, and how the ads whose
  facts found the pattern were judged:

  | Pattern | Embedded | Filtered | 2026-11-03 | Facts that found it: judged for, of all |
  |---|---:|---:|---:|---|
  | part time | 0.40 | 0.78 | 0.90 | 41 of 44 |
  | temporary | 0.65 | 0.78 | 0.80 | 46 of 47 |
  | contract | 0.18 | 0.47 | 0.38 | 24 of 29 (25 of 46 before) |
  | hybrid | 0.33 | 0.57 | 0.53 | 25 of 28 |
  | remote | 0.00 | 0.08 | 0.05 | 3 of 17 |

  Contract gained most, as the sieve no longer reads a contract not
  said of the job (roadmap 2026-0101). Remote is read four times as
  often as by the chunker, and rightly only 3 times in 17.
- **Why remote is wrong:** the sieve never took over the chunker's
  reading of where a job is worked (roadmap 2026-0047), which weighs
  the whole ad: a sentence that makes the job hybrid takes away remote
  said elsewhere, and one that says it isn't remote takes it away. The
  sieve reads remote and hybrid line by line, by the pattern grammar,
  as the chunker did before 2026-0047, so "remote location of the
  home", "not suitable for remote" and "3 days office / 2 days WFH" are
  remote to it. It has been so since the sieve became the default, on
  2026-12-08; this test, reading the chunker's facts until 2026-0111,
  couldn't show it. Roadmap 2026-0119 brings the rule back.
- **The place figures** differ from 2026-11-03's by 0.01 to 0.02, as
  the run is larger (27,094 ads, not 25,954), so the queries'
  candidates differ; not a faithful rerun of those, but consistent.
- **Changes from the plan:** the pattern queries are 20, four of each
  pattern, as on 2026-11-03, not 24 as the plan said: the plan counted
  wrongly. On the chunker's facts in today's run, remote had ads enough
  for one query only, so there were 17 pattern queries and 47 in all;
  on the sieve's, it has four, so 20, and 50 in all, as 2026-0111's
  record says.
- **Judging:** 294 pooled; 167 verdicts of 2026-11-03 reused, 127
  judged by the Claude judge by the same rules: 64 for, 14 against, 49
  silent. Where its verdict and the sieve's facts disagreed, 21 pairs,
  the maintainer reviewed them before scoring: the judge was right on
  17, the sieve misreading remote (6), negated part time, "hybrid
  planning applications", a permanent contract, an agency's footer, or
  missing "Location: Hybrid Working"; and on the other four, temp to
  perm as a contract and "Daily Supply, Long-Term & Permanent" as
  temporary, the judge's calls were kept, by the rules, at his word.
  The new verdicts are kept in the private data store,
  `judgements/2026-0118-work-patterns.jsonl`.
