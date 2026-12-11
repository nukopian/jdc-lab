# 2026-0105. Who'd suit the job, kept under an applying heading

**Status:** shipped in v0.13.0

**Decisions:** D1 settled: D13 under applying headings too, reversing
2026-12-08's note. D2 settled: a line worded as what's required takes
the requirements there. D3 settled: there, who'd suit must name
something specific.

**Origin:** roadmap 2026-0105, from 2026-0097's sample

**Started:** 2026-12-11

**Finished:** 2026-12-11

## Decisions

- [x] **D1.** Should D13, who'd suit then a call to apply, hold under an
  applying heading? On 2026-12-08, from the maintainer's notes in
  2026-0079's step 11, the sieve stopped applying it there ("no D13
  under an applying heading"). Settled on 2026-12-11 by the maintainer:
  yes, everywhere, as KINDS.md's hard case has no exception for the
  heading, and the maintainer judged four such lines desirable, blind,
  in 2026-0097's sample. A line that's only a call to apply ("If you're
  interested, click apply") stays boilerplate.
- [x] **D2.** A heading the stages take for applying can head the job's
  lines ("Still interested, does this sound like you?" over "Working
  knowledge of MS Office…"). Should a line worded as a job's kind take
  it, as under the company's heading? Settled on 2026-12-11 by the
  maintainer: yes, by its wording.
- [x] **D3.** On every ad, D13 under applying headings was right on 11
  of 20 lines judged: generic enthusiasm ("If you're passionate about
  making a difference…, we'd love to hear from you") read as who'd suit.
  Should it need something specific there? Settled on 2026-12-11 by the
  maintainer: yes, experience, a qualification, a licence, a degree,
  years of work or the title's words; elsewhere D13 is unchanged.

## The plan

**Serves:** structure

**What:** a line under an applying heading that says who'd suit the job
is desirable, the requirements in six kinds (D13), and one that says
what's required a requirement, not boilerplate by its heading (D8); a
call to apply that says nothing of who'd suit stays boilerplate.

**Why:** 6 of the 19 lines in 2026-0097's sample left out wrongly, the
commonest cause of the job's text lost, 19% of what's left out.

**Done when** such lines are placed by what they say, the lines moved
are judged on a sample, and the cause is gone from a fresh draw.

## What happened
- **Measured** on 2026-12-11 over every ad, with 2026-0105 to 2026-0109 together, against the v0.12.0 run `claude/2026-0097`: 3,182 lines move, each by a rule naming its item; embedded 80.7% to 81.3%, chunks 205,055 to 205,360, facts 83,519 to 82,635, ads with no summary 1,595 to 1,555 (the 357 ads two samples share counted twice, as v0.12.0's figures are). The rules cost 3.3 s over every ad without the classifier, 46.3 s to 49.6 s, two runs each.
- **D13 under applying headings:** 1,315 lines from the boilerplate to the
  requirements. On the first judged draw, 11 of 20 right: generic calls
  ("If you're passionate about making a difference…, we'd love to hear
  from you") read as who'd suit. **D3,** settled on 2026-12-11 by the
  maintainer: under an applying heading, who'd suit must name something
  specific, experience, a qualification, a licence, a degree, years of
  work or the title's words; elsewhere D13 is unchanged. The second
  draw: 16 of 20, its misses generic still ("If you are a motivated and
  experienced technical professional…, please apply"). 1,881 lines moved
  before D3.
- **D2, lines worded as required:** 297 lines, 20 of 20 right on the
  first draw and 18 on the second. Changed from the plan: only what's
  required, or desirable, takes its kind there, not a duty nor an offer,
  as under an applying heading a duty's wording is as often an
  instruction to applicants ("Provide two professional references") and
  an offer a referral scheme's ("You will receive £250 for every
  candidate…"). "working knowledge" and "sound knowledge" join the
  requirements' openings.
- **Outcome:** against Done when, met but for a fresh draw of
  2026-0097's samples, which waits for the next round.
