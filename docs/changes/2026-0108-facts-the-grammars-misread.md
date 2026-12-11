# 2026-0108. Facts the grammars misread

**Status:** shipped in v0.13.0

**Decisions:** None.

**Origin:** roadmap 2026-0108, from 2026-0097's sample

**Started:** 2026-12-11

**Finished:** 2026-12-11

## The plan

**Serves:** metadata

**What:** pay's period read where it follows the figure; a range read
whole; hours per week kept; sums that aren't the job's pay kept out;
and "permanent" said only after a fixed term not the job's pattern.

**Why:** the maintainer judged 5% of 2026-0097's facts wrong, the Claude
judge 16%, 11 of its extra misses wrong by the values read.

**Done when** each case reads rightly in the fact grammars' tests, and a
fresh draw of facts, judged, has none of them.

## What happened
- **Measured** on 2026-12-11 over every ad, with 2026-0105 to 2026-0109 together, against the v0.12.0 run `claude/2026-0097`: 3,182 lines move, each by a rule naming its item; embedded 80.7% to 81.3%, chunks 205,055 to 205,360, facts 83,519 to 82,635, ads with no summary 1,595 to 1,555 (the 357 ads two samples share counted twice, as v0.12.0's figures are). The rules cost 3.3 s over every ad without the classifier, 46.3 s to 49.6 s, two runs each.
- **Read rightly now,** each with a test (`misreads0108_test.go`): pay's
  period after "basic salary" ("£33,155.89 basic salary per year"); a
  rate's label ("Day Rate: £320-345"); "between £170 and £280 a day" one
  range, as "between £50,000 and £60,000" is, not two figures; a sign
  typed twice ("£12.71 - ££19.07 per hour"), which had broken the range,
  so the details kept a copy of £12.71 with no period; "10 hours work a
  week" hours a week; and as sums, not the job's pay, "£3,000 more per
  year", "increasing to £28,000 after 12 months", "£2.21 holiday pay"
  and "managing projects from £50k". "Realistic earnings with overtime"
  are no longer on target. Not the job's pattern: "a temp education
  agency", the agency's kind, but not "a permanent Recruitment
  Consultant"; and "permanent" after a fixed term ("till July 2027 and
  then moving onto a permanent contract").
- **Changed from the plan:** "11-12 hours" a day, a range of hours, isn't
  read as one; and opt-in overtime at an hourly rate stays the job's
  pay, its call a judgement. An old test held "Between £40,000 and
  £41,000" two salaries; it's one range now.
- **Outcome:** against Done when, met but for a fresh draw of facts.
