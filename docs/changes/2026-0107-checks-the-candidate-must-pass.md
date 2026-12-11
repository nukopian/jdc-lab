# 2026-0107. Notices of what the candidate must have or pass, requirements

**Status:** shipped in v0.13.0

**Decisions:** D1 settled: checks to pass, not every "candidates must".

**Origin:** roadmap 2026-0107, from 2026-0097's sample

**Started:** 2026-12-11

**Finished:** 2026-12-11

## Decisions

- [x] **D1.** Which notices to the candidate are requirements? Settled on
  2026-12-11 by the maintainer: checks to pass, of a criminal record or
  convictions (disclosure, the Rehabilitation of Offenders Act
  exemption, "you do not hold a criminal record"), drug and alcohol
  testing, and background, credit, medical or occupational health
  checks, placed at the requirements' end as safeguarding is (D15).
  Equal opportunities and data notices stay boilerplate. Any notice
  saying candidates must show something was the wider choice, not
  taken.

## The plan

**Serves:** structure

**What:** a notice that the candidate must pass a check is a
requirement, as D15 has safeguarding and D17 the right to work, not the
recruiter's notice.

**Why:** 5 of the 19 lines left out wrongly in 2026-0097's sample.

**Done when** such notices are requirements at the requirements' end,
judged on a sample of the lines moved.

## What happened
- **Measured** on 2026-12-11 over every ad, with 2026-0105 to 2026-0109 together, against the v0.12.0 run `claude/2026-0097`: 3,182 lines move, each by a rule naming its item; embedded 80.7% to 81.3%, chunks 205,055 to 205,360, facts 83,519 to 82,635, ads with no summary 1,595 to 1,555 (the 357 ads two samples share counted twice, as v0.12.0's figures are). The rules cost 3.3 s over every ad without the classifier, 46.3 s to 49.6 s, two runs each.
- **Checks:** 255 lines to the requirements, at their end as
  safeguarding's are. A new cue, `checks`, beside `safeguarding`. Judged:
  12 of 20 right on the first draw. The misses: duties that do checks
  ("Carry out background checks…", "Credit control and customer credit
  checks"), now left to the role unless the candidate is the check's
  subject ("All applicants must pass…", "subject to", "exempt from");
  a policy on convictions ("a Ban the Box employer and will consider…"),
  now left out; and "safeguarding policy", which caught recruiters'
  process notes and schools' duties, taken out of the cue. 18 of 20 on
  the second draw.
- **Outcome:** against Done when, met.
