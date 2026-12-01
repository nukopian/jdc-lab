# To do

## Finish roadmap 2026-0066, base pay told from on-target earnings

**From:** jdc-lab's session, 2026-12-01 (jdc-lab f4c66a42f4cf1570fbc13e3fbcc58fa2662821ad, work uncommitted)
**Waiting on:** nothing

**What:** the plan is in its
[record](docs/changes/2026-0066-base-pay-told-from-on-target-earnings.md),
its decisions settled. The code is written and its tests pass, uncommitted
in the working copy: `internal/facts/basis.go`, `internal/chunk/basis.go`,
a test of each, and small changes in `internal/facts/facts.go` and
`internal/chunk/chunk.go`. The scripts, the first check's sample and its
verdicts, and every ad chunked before, are in the git-ignored
`data/runs/claude/0066` (its scripts name a scratchpad: change the paths).

**What's known:** D8's first check, judged: on target 37 of 40 (36
needed), base 40 of 40 (36), but none read rightly 11 of 20 (15), and the
commonest lines 19 of 20 (all). 7 of the 9 missed were figures with no
sign ("OTE 38k"), read since by `facts.BareOnTarget`; 2 "average annual
earnings", read since; the line, a total over its parts ("£60,000
(£30,000 basic + …)"), read since. So that sample is now for tuning, and
a fresh one is drawn from ads not in it. Over 27,094 distinct ads, 1,754
have a base and 1,097 an on-target figure, 853 both; no chunk's text
changes; chunking takes about 4% more of the processor's time.

**Steps:**

1. A fault seen since: a total over its parts is read as on target where
   the parts are only holiday pay or a shift allowance, by the hour
   ("£17.93 per hour (£16.00 basic + £2.00 holiday pay)"). Ask for a year's
   pay (`yearly`), as the other totals do, with a test first.
2. Draw a fresh sample as `draw66.py` does, with new seeds, leaving out
   the first one's ads, and have it judged by `judging66.md`. It's judged
   once: if it misses, Iain decides.
3. Finish the record, PIPELINE.md's Facts, the README, the CHANGELOG and
   the roadmap; rebuild the PDFs; `scripts/test-all.sh`; commit and push;
   check CI.
4. Save the judged samples to the private data store, shown to Iain
   first.
5. Offer two findings as ideas: a range with its thousands on the top
   figure only ("£42-48,000", min 42) in 88 ads; and pay facts that are
   other sums, which roadmap 2026-0063 may take.

**Done when** the record's Done when is met, or Iain has chosen to ship
or drop it.
