# 2026-0090. Pay that isn't the job's pay kept out of its facts

**Status:** in progress

**Decisions:** D1 settled: a one-off sum is no pay fact. D2 settled: a bonus on top is no pay fact. D3 settled: the cues over every fact last. D4 settled: a blind sample, and no base pay moved but as meant.

**Origin:** roadmap 2026-0090, taking in 2026-0069 and 2026-0063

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
  after the pay fixes ship.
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
