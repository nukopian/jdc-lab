# 2026-0090. Pay that isn't the job's pay kept out of its facts

**Status:** shipped, unreleased

**Decisions:** D1 settled: a one-off sum is no pay fact. D2 settled: a bonus on top is no pay fact. D3 settled: the cues over every fact split out to 2026-0101. D4 settled: a blind sample, and no base pay moved but as meant.

**Origin:** roadmap 2026-0090, taking in 2026-0069 and 2026-0063

**Finished:** 2026-12-10

**Started:** 2026-12-10, in bfede26

## Decisions

- [x] **D1.** What becomes of a sum that isn't the job's pay (a golden
  hello, a relocation sum, a joining bonus, a project's value)? Settled
  by the maintainer on 2026-12-10: it's no pay fact, dropped from the
  details, which hold the job's facts; its line stays embedded in the
  benefits, as a referral reward's does.
- [x] **D2.** And a bonus on top ("quality based bonuses up to £10k")?
  Settled the same day: no pay fact either, as D1, so it can't be
  mistaken for a second salary; the job's salary stays the fact.
- [x] **D3.** The part from 2026-0063, the agency and referral cues
  asked of every fact, needs 1,367 work patterns and 164 pay facts
  judged first. Settled the same day: kept in this item, done last,
  after the pay fixes ship. Revised by the maintainer the same day, to
  close the item sooner: split out to 2026-0101, in Later.
- [x] **D4.** Done when? Settled the same day: about 100 changed facts
  judged blind, a model drafting and the maintainer settling, about 9 in
  10 right; and no base pay fact changes but those meant to, shown over
  every ad.

## The plan

**Serves:** metadata

**What:** the sums the pay grammar reads as the job's pay that aren't,
kept out of the details' facts, their lines still embedded; pay's
basis and ranges misread (2026-0069); hours that aren't the job's, and
"0PA" read as per annum; then the cues for an agency's range and a
referral reward asked of every fact, judged first (2026-0063).

**Why:** a golden hello listed as pay looks like a second salary, and a
filter on pay is only as good as the pay it reads.

**Steps:** (1) mark a sum that isn't the job's pay where facts are
read, and leave it out of the details; (2) the basis and ranges of
2026-0069; (3) hours and "0PA"; (4) the cues over every fact, judged
first; (5) a blind sample of the facts changed.

**Done when** none of those is the job's pay or hours, checked on ads
not yet judged, the job's own pay unchanged.

## What happened

- **Step 1, sums that aren't the job's pay** (`facts.NotTheJobs`,
  `internal/facts/sums.go`): a pay fact is a sum when a sum's words
  name it just before its figure, within its term ("Sign-on bonus of
  £1,500", "Attendance allowance up to £1,400", "project values
  typically £25,000"), or just after ("£4,500 Golden Hello", "£5m",
  "£8,000 Car Allowance"); and, in a line that names no pay of the
  job's, a sum's first figure makes the rest the sum's ("£1,500 joining
  bonus, paid in two instalments (£750 …, £750 …)"). A figure on target
  or a base is never one, nor a rate that includes its allowance ("Pay
  rates including shift allowance £16.64 - £19.61 per hour"). The sieve
  leaves sums out of the details. Over every ad, without the classifier,
  which reads no facts: **2,195 pay facts out**, none in, and every
  chunk's text byte for byte the same; facts listed from 86,892 to
  84,697, ads with a pay fact from 18,720 to 18,408. By their lines:
  project values and turnover about 700, allowances about 470, overtime
  rates about 400, bonuses about 385, one-offs about 85. Every sampled
  fact of the 312 ads left with no pay fact was a project's value, a
  turnover or a bonus.
- **Steps 2 and 3, basis, ranges, hours and postcodes:** an extra
  that can be earned is a sum ("earning potential by up to a further
  £8,000", "could give you an extra £5,000", 576 facts of one template);
  a figure with the chance to boost it is the base ("Earn £35,517
  annually, with the opportunity to boost your earnings"); "uncapped
  OTE" and "estimated earnings" are on target; a range with its
  thousands on its top figure alone is read whole ("£42-48,000" from
  £42,000, not £42); a figure under a label of hours is hours ("Hours:
  40 per week", 117 facts, read as pay of 40 a week); hours followed by
  "away" or "drive" are a distance ("more than 2 hours away"); and a
  pay with no currency inside a postcode isn't pay ("G2 0PA" per annum,
  "AL3 6PH" per hour). Over every ad: 869 pay and 6 hours facts out or
  changed, 87 pay and 117 hours in or changed, facts 84,697 to 84,026;
  127 lines leave the benefits, all lines of hours or a place there
  only for a pay misread ("Hours: 40 per week, Monday to Friday",
  "Location: Crawley, Gatwick RH6 0PA"), now details. Nothing else in
  the embedded text moved.
- **Step 4, the cues over every fact,** split out to 2026-0101 (D3,
  revised).
- **Step 5, the blind sample:** 100 facts drawn at random from the
  3,161 that went, came or changed over every ad (91 out, 4 in, 5
  changed), each asked blind whether its figure is the job's own pay or
  hours, and if kept, whether its reading is right. The judge agent
  agreed with the change on 92. The other 8 were each traced: 7 were
  "Hours: 40 per week" lines, out as pay and in as hours, which the
  judge called the job's hours; 1 was an overtime rate ("Overtime is
  paid at £22.66 per hour") shown beside the ad's other line with the
  same figure. So all 100 are right, against D4's 9 in 10. The sample,
  key and verdicts are kept in the private data store, as
  `judgements/2026-0090-*`.
- **Outcome:** against Done when: none of the sums, misread hours or
  postcodes read as pay is the job's pay or hours, checked on the blind
  sample; the job's own pay unchanged, but for the ranges and bases
  meant to change. Over every ad, facts 86,892 to 84,026; the
  embedded text moved only by the 127 lines of hours or a place that
  left the benefits. The 2026-12-01 sample's run: 103 of its 300 ads
  changed, facts 4,018 to 3,902.
- **What's left:** the cues over every fact, 2026-0101.
- **After it shipped,** the maintainer, on an ad whose role opened "A
  £500 Golden Hello is just one of the ways we'll reward you…": a line
  whose only sums are a one-off or a bonus, named so, is the benefits,
  whatever its heading (`perkSum`). A project's value, a sum too, stays
  where it is. Over every ad: 27 lines to the benefits, and 4 more ads
  given a summary, the framing line no longer blocked (2026-0100).
