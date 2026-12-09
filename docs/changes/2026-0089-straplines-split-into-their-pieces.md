# 2026-0089. Straplines atop an ad split into their pieces

**Status:** open

**Decisions:** D1 settled: " | ", " + ", " - " (and a cleaned " -- "), not a pay range's dash. D2 settled: title left out, place and terms the details, pay and perks the benefits, the rest the summary.

**Origin:** roadmap 2026-0089, from the maintainer's reading of ad 225682457 on 2026-12-09

## Decisions

- [x] **D1.** Which marks split a strapline atop an ad into pieces?
  " | ", " + " and " - ", settled by the maintainer on 2026-12-09; not
  before the first currency figure, nor at "plus" or "with". Two points
  of reading it: a " - " between two figures of pay is the range's
  ("£45,000 - £50,000"), not a split; and cleaning makes an en or em
  dash between words " -- ", not " - ", so " -- " splits too. A line with
  only a space before its pay ("Sales Engineer Birmingham £45,000 -
  £50,000 + Commission") splits at its " + "s, the title then split off
  its first piece as `headings.afterTitle` does.
- [x] **D2.** Where does each piece go? As recommended, settled by the
  maintainer on 2026-12-09: the title is the
  title again, left out (D7); a piece that's only a place is the
  details' location; one only of the job's terms ("Temp-to-Perm",
  "Monday-Friday") the details; a piece with pay, or a perk ("Commission",
  "Training", "Progression", "Weekly Pay"), the benefits, as pay is
  since 2026-0088; anything else stays the summary.

## The plan

Written when work starts.

## What happened
