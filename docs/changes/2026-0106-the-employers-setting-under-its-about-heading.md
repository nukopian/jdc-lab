# 2026-0106. The employer's setting kept under its "About" heading

**Status:** shipped in v0.13.0

**Decisions:** D1 settled: what it is, does, serves, or where, unless
it's the pitch.

**Origin:** roadmap 2026-0106, from 2026-0097's sample

**Started:** 2026-12-11

**Finished:** 2026-12-11

## Decisions

- [x] **D1.** Under the employer's own heading, which lines are its
  setting, the summary, and not boilerplate? Settled on 2026-12-11 by
  the maintainer: a line saying what it is ("We are a…", "… is a…"),
  what it does by a verb of work (provide, manufacture, supply, design,
  operate, specialise in), whom it serves ("supports pupils with SEMH
  needs") or where it is ("located in", "campuses at"), unless it holds
  a word of the pitch (pride, committed, passion, strive, values,
  mission, vision, ethos, awards), of policy or inclusion, of applying,
  or an agency's account of itself. The narrower choice, widening only
  the setting's patterns of whom it serves and where, was not taken.

## The plan

**Serves:** structure

**What:** what the employer is and whom it serves, under "About the
School", "About Us" and the like, is the summary, as KINDS.md has the
setting (2026-0053), not boilerplate; its pitch stays boilerplate.

**Why:** 4 of the 19 lines left out wrongly in 2026-0097's sample.

**Done when** the setting under such headings is the summary, the pitch
still boilerplate, judged on a sample of the lines moved.

## What happened
- **Measured** on 2026-12-11 over every ad, with 2026-0105 to 2026-0109 together, against the v0.12.0 run `claude/2026-0097`: 3,182 lines move, each by a rule naming its item; embedded 80.7% to 81.3%, chunks 205,055 to 205,360, facts 83,519 to 82,635, ads with no summary 1,595 to 1,555 (the 357 ads two samples share counted twice, as v0.12.0's figures are). The rules cost 3.3 s over every ad without the classifier, 46.3 s to 49.6 s, two runs each.
- **The setting:** 647 lines to the summary, from the boilerplate
  and a few from the role. A new cue, `itIsOrDoes`, finds what it is,
  does, serves and where; it doesn't hold where the pitch, policy,
  inclusion, applying or an agency's words are, nor words of the job or
  the reader ("This … role will be based in…", "you'll"), nor a legal
  notice ("a genuine occupational requirement"). Judged: 15 of 20 right
  on the first draw, the misses the pitch ("We are a friendly… team that
  values collaboration", "a highly successful FTSE 100 business"), so
  more of its words were added; 16 of 20 on the second, its misses a
  line about the job and the pitch ("We build more than homes").
- **Changed:** an old test held "We make frames for vans and lorries
  across the north." under "About Us" boilerplate; it's the summary now,
  as KINDS.md has what an employer does.
- **Outcome:** against Done when, met.
