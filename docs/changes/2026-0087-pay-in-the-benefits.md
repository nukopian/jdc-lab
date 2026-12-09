# 2026-0087. Pay in the benefits

**Status:** shipped in v0.10.0

**Decisions:** D1 settled: all pay shown under the benefits; pay described embedded with them; bare figures facts only.

**Origin:** roadmap 2026-0087, from the maintainer's question on 2026-12-09 whether the sieve takes the facts out too early

**Started:** 2026-12-09, in the commit that ships it

**Finished:** 2026-12-09

## Decisions

- [x] **D1.** Where do pay lines go? A line only of the job's terms
  goes to the details alone: metadata, not embedded, and missing from
  the normalised description's benefits. Settled with the maintainer on
  2026-12-09: all pay shows under the benefits in the normalised
  description, as what's offered; pay described beyond a figure
  (commission, a car, allowances, a bonus, perks) is embedded with the
  benefits too, as a search by meaning can use it; bare figures stay
  facts only, as models read numbers poorly and the retrieval test
  found filtering on a fact beat embedding it (2026-0034); the facts go
  to the metadata either way.

## The plan

**Serves:** structure

**What:** in the sieve's step that places a line by what it says, a
line of the details, only the job's terms, that holds pay and a phrase
of pay described as a perk (a cue, `describedPay`, in
`internal/grammars/cues.txt`) is the benefits, embedded, its facts still
the details'. In the normalised description, the details' lines of pay
open the benefits, for the chunker and the sieve alike.

**Why:** the sieve took 26,087 lines of terms to the details, 2,019 of
them pay with words beyond the figure ("+ commission, company car or car
allowance, 2x Death in Service", "£750 annual tool allowance"), which a
search then couldn't find by meaning, and a reader of the normalised
description missed the pay among the benefits.

**Steps:** the cue, with tests of its phrases; the rule, with a test
that a bare figure and holiday pay rolled into a rate stay the details',
and that the moved line's pay is still a fact in the details; the
normalised description's benefits opened by the pay lines; a sample of
the lines moved and of those left, judged blind by a Claude judge on a
written rubric, as the maintainer's judging is slow.

**Done when** the lines moved are nearly all pay described, judged on a
sample, and the test lines and the embedded share are measured before
and after.

## What happened

- **Outcome:** against Done when, met. Over every ad of the samples,
  3,154 lines of the details' are now the benefits, nothing else moved:
  every other chunk is the same, byte for byte, and the details list
  the same 70,616 facts. The embedded share goes from 81.3% to 81.5%.
  The normalised description has benefits in 20,555 ads, against
  17,553, as a line of pay now opens them, or makes them where the ad
  has none.
- **Judged:** 100 lines, 60 drawn from those moved and 40 from the pay
  lines left in the details, shuffled and blind to which, by a Claude
  judge on a written rubric (kept only for the session): all 60 moved
  rightly; of the 40 left, 37 rightly, one garbled, and two missed, a joining fee and "OT" for overtime. The
  phrases `ot`, `joining fee` and `golden hello` were added, which moved
  39 more lines, all overtime and golden hellos when read.
- **The test lines:** two of the 214 move. On 2026-12-04, before D1,
  the maintainer judged "On-target earnings up to £40,900" a benefit,
  now right, and a salary range "+ commission" the details, now wrong;
  both are header lines, weighted alike, so the score holds at 80%.
- **KINDS.md already had it:** pay alone is the details, "pay with perks
  beside it ("+ Car Allowance + Fuel Card") is the benefits". The sieve
  now follows it; the chunker's placement is unchanged.
- **What's left:** whether bare figures should be embedded too waits on
  judged queries to test it with (roadmap 2026-0032, dropped by the
  maintainer on 2026-12-09); 2026-0088 settled it without them.
- **D1 revised,** 2026-12-09: the maintainer settled that bare figures
  are embedded with the benefits too (roadmap 2026-0088;
  [record](2026-0088-all-pay-in-the-benefits.md)).
