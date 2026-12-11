# 2026-0109. Lines of other kinds under a benefits heading

**Status:** shipped in v0.13.0

**Decisions:** D1 settled: calls to apply and the pitch out, other kinds
by wording; what the work offers stays.

**Origin:** roadmap 2026-0109, from 2026-0097's sample

**Started:** 2026-12-11

**Finished:** 2026-12-11

## Decisions

- [x] **D1.** Under a benefits heading, what leaves the benefits? Settled
  on 2026-12-11 by the maintainer: a call to apply ("Ready to Join
  Us?", "Apply now") and the employer's pitch about itself ("Join one
  of the UK's most established…") go to the boilerplate, and a duty or
  a requirement by its wording to its own kind; lines describing the
  work offered ("Planned appointments instead of emergency
  responses"), which the maintainer judged boilerplate and the Claude
  judge benefits in 2026-0097's sample, stay benefits.

## The plan

**Serves:** structure

**What:** under a benefits heading, the employer's pitch or a call to
apply is boilerplate, and a duty or a requirement goes to its own kind,
by rule, as the classifier's second opinion was right on only 26 of 100
lines it called boilerplate (2026-0097).

**Why:** 6 of the 10 lines embedded wrongly in 2026-0097's sample, and
5 of the 15 rightly embedded in the wrong kind.

**Done when** such lines leave the benefits, judged on a sample.

## What happened
- **Measured** on 2026-12-11 over every ad, with 2026-0105 to 2026-0109 together, against the v0.12.0 run `claude/2026-0097`: 3,182 lines move, each by a rule naming its item; embedded 80.7% to 81.3%, chunks 205,055 to 205,360, facts 83,519 to 82,635, ads with no summary 1,595 to 1,555 (the 357 ads two samples share counted twice, as v0.12.0's figures are). The rules cost 3.3 s over every ad without the classifier, 46.3 s to 49.6 s, two runs each.
- **Other kinds by wording:** 525 lines to the requirements or the
  role. Judged: 16 of 20 right on the first draw; the misses offers
  opening with a duty's word ("Support from an education-led
  consultant…", "Manage your shifts…") and terms ("Minimum 6-month
  assignment"). So a duty's opening that opens offers as often
  ("support", "provide", "develop") moves nothing, nor one with "your",
  nor "minimum". 18 of 20 on the second draw.
- **A call to apply or the pitch:** 107 lines to the boilerplate.
  Judged: 14 of 20, then 12 of 20 right, the misses nearly all a
  labelled perk ("A true team culture - …", "Lively culture: We
  believe…"), one employer's line in many ads, and offers of training.
  A line offering something ("training", "flexible", "work-life") or
  naming a perk before a dash or colon now stays a benefit. Not judged
  again after that last fix.
- **Outcome:** against Done when, met.
- **The wash-up before v0.13.0:** an offer worded as a duty at a
  benefits list's end went to the role, as the step placing a
  section's last lines again by their wording didn't read the guards;
  it does now. And the guards themselves, by the opening word alone,
  kept duties ("Lead continuous improvement initiatives…") in the
  benefits: an offer is now told by the word after the first, "Support
  from…", "Support towards…", "Support and mentoring from…", "Support
  with…", "Develop new skills", or by speaking of "your" or offering
  training. Final: 525 lines then, and after the wash-up 205 more to the
  role and 167 back to the benefits. Not judged again: the next draw
  should look at this rule first.

