# 2026-0089. Straplines atop an ad split into their pieces

**Status:** open

**Decisions:** D1 open: which marks split a strapline. D2 open: where each piece goes.

**Origin:** roadmap 2026-0089, from the maintainer's reading of ad 225682457 on 2026-12-09

## Decisions

- [ ] **D1.** Which marks split a strapline atop an ad into pieces?
  The bars and dashes already split a title off where the rest is short
  (`headings.afterTitle`); the strapline goes on past ten words, joins
  perks with "+" ("+ Commission + Training + Progression"), and may have
  only a space between the title, a place and the pay ("Sales Engineer
  Birmingham £45,000"). Recommended: in an ad's first three lines, a line
  opening with the job's title and holding pay splits at " | ", " - ",
  " + ", and before its first currency figure; "plus" and "with" are
  left alone, as they join a phrase ("Up to £31,000 plus generous
  monthly bonus").
- [ ] **D2.** Where does each piece go? Recommended: the title is the
  title again, left out (D7); a piece that's only a place is the
  details' location; one only of the job's terms ("Temp-to-Perm",
  "Monday-Friday") the details; a piece with pay, or a perk ("Commission",
  "Training", "Progression", "Weekly Pay"), the benefits, as pay is
  since 2026-0088; anything else stays the summary.

## The plan

Written when work starts.

## What happened
