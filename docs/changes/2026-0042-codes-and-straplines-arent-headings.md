# 2026-0042. Codes and straplines aren't headings

**Status:** shipped in v0.11.0

**Decisions:** D1 settled: a bold line of three or more terms between bars is a strapline, split. D2 settled: a bold job board's code is text, the recruiter's.

**Origin:** roadmap 2026-0042, found by 2026-0026

**Started:** 2026-12-09, in the commit that ships it

**Finished:** 2026-12-09

## Decisions

- [x] **D1.** How is a bold line of three or more terms between bars
  ("Permanent | Full-time | 37.5 hours per week", about 400 ads) read?
  Settled by the maintainer on 2026-12-09: as text, not a heading,
  marked a strapline as 2026-0027's lines of emoji are, so the sieve
  splits it and the facts, places and pay place its pieces.
- [x] **D2.** And a bold line only of a job board's code ("INDPSAL",
  "#LI-KC1", about 450 ads)? Settled by the maintainer the same day: as
  text, not a heading, which the sieve files as the recruiter's,
  boilerplate.

## The plan

**Serves:** structure.

**What:** in the blocks stage, a bold line that's only a job board's
code (`clean.JobCode`: a hashtag, an "IND…" code, or a few capitals and
figures, not "IR35" nor an English word such as "INDUSTRY") isn't set
apart, so the headings stage reads it as text, and the sieve's subject
step places it as the recruiter's; a bold line of three or more terms
between bars takes the strapline cue, which 2026-0027 carries to the
sieve, unless it's an ad's closing keywords (2026-0029).

A bold statement of the right to work ("UK work authorisation
required", an ad of the samples, the maintainer's find) isn't set apart either,
and the right-to-work cue learns "work authorisation", so it's a
requirement, the requirements' last paragraph, not a heading of no
known kind.

**Steps:** failing tests (the code shapes, and a bold strapline and
codes in an ad, the lines after a code keeping their section); the
change; over every ad, the chunks and the test lines.

**Done when** the tests pass and the change is measured over every ad.

## What happened

- **Outcome:** against Done when, met.
- **Over every ad** (`chunk -json` and `lines -sieve`, with the
  classifier, against 2732ac7): job boards' codes the recruiter's in
  1,831 ads, the commonest "#1" (122, closing one recruiter's compliance
  notice), and "IND-SEN"; straplines split in 2,002 ads, against 754,
  as bold lines of terms between bars join them; the share embedded
  81.4% to 81.5%; the facts 97,849 to 98,244, read from the straplines'
  pieces; the test lines hold at 80%, four of them placed otherwise:
  two straplines now split into pieces, and two codes judged "can't
  tell" now boilerplate.
- **Changes from the plan:** the code shapes were narrowed and widened
  on the way, at the maintainer's word: "capitals and figures" went, as
  it took "HS2", a railway, which an ad names over its role (a test line
  found it); and a line opening with a `#` code counts, whatever follows
  ("#LI-Hybrid #LI-DNI"). A strapline's first piece made only of the
  title's words is the title in short, left out ("Administrator" of
  "Administrator (Legal)", another test line). Shipped with it: the
  right to work in bold, and 2026-0080's "Essential" refinements, in its
  record.

