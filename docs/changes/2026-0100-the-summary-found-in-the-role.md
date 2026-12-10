# 2026-0100. The summary found in the role

**Status:** shipped, unreleased

**Decisions:** D1 settled: the framing lines, by a cue, at most two. D2 settled: three prose lines or more, two left, or a list of three tasks (revised 2026-12-10). D3 settled: judged as 2026-0098's D6.

**Origin:** roadmap 2026-0100, the maintainer's on 2026-12-10, on an ad with a role and no summary

**Started:** 2026-12-10, in e6dfdb7

**Finished:** 2026-12-10

## Decisions

- [x] **D1.** Which of the role's opening lines make the summary? From
  the role's start, the unbroken run of lines a cue marks as framing the
  job ("This is a casual, part-time role…", "As a [title] at
  [employer], you'll…", "We are looking for a…", "[Employer] is
  recruiting…", "The business delivers…"), stopping at the first that
  isn't, at most two, by rules alone, no classifier. Settled by the
  maintainer on 2026-12-10, for the high confidence they asked.
- [x] **D2.** How much role prose is plenty? Three lines of prose or
  more before the move, and two still after it. Settled the same day.
- [x] **D3.** Done when? As 2026-0098's D6: one blind sample covering
  both items, about 9 in 10 right, and a spot-check. Settled the same day.

## The plan

**Serves:** structure

**What:** the mirror of 2026-0098: where an ad has no summary and
plenty of role prose, the role's opening lines that frame the job
become its summary, checked once the chunks are built, in 2026-0098's
pass.

**Done when** the lines moved are judged right on a blind sample,
about 9 in 10, and no role is left without its account of the work.

## What happened

- **Measured** over every ad, without the classifier: 880 lines in 688
  ads make a summary where there was none.
- **Judged blind:** 56 of the 100 lines drawn across this item and
  2026-0098: 51 right, 5 unsure, none wrong. The maintainer read 6 ads'
  before and afters: 5 right, and 1 where the next line, about the
  business ("The business delivers cost management services…"), framed
  the job too; such a line is now framing.
- **A role left only its responsibilities** keeps "Responsibilities"
  over them, as a role that is only a list does; asked only of a role
  this item changed, as asking it of every role would add the
  subheading to about 4,700 roles no move touched, a change of its own.
- **With the classifier,** as the lab runs: embedded 81.3%, as before,
  in 202,846 chunks, 680 more, all summaries; ads with no summary 3,522
  to 2,852.
- **Outcome:** against Done when: 51 of 56 judged right, none wrong;
  every role keeps two lines of prose or more.
- **D2 revised by the maintainer, 2026-12-10,** on a role of two framing
  paragraphs and a list of tasks that kept them: a role with a list of
  three tasks or more has its account of the work, so its framing lines
  may go though fewer than two lines of prose are left. Over every ad,
  with the change it shipped in: 744 lines from the role to the summary.
- **Framing missed, 2026-12-10,** on the maintainer's spot check of a
  Venue Cleaner ad: a line framing the job in a later sentence ("At
  [Employer], we pride ourselves… To help us…, we're looking for…") and
  "As a [title], you'll…" with no employer named now count. Ads with no
  summary 2,304 to 2,141.
- **An empty summary takes the role's first line of prose,** by its
  place, when no line frames the job by its words, at the maintainer's
  word: not a task ("You'll help pupils…"), what's required, a closer,
  the employer's pitch, or a line ending in a colon. 558 more ads get a
  summary; the maintainer spot-checked 10.

