# 2026-0089. Straplines atop an ad split into their pieces

**Status:** shipped, unreleased

**Decisions:** D1 settled: " | ", " + ", " - " (and a cleaned " -- "), not a pay range's dash; " / " where it comes twice or more, extended by the maintainer. D2 settled: title left out, place and terms the details, pay and perks the benefits, the rest the summary.

**Origin:** roadmap 2026-0089, from the maintainer's reading of ad 225682457 on 2026-12-09

**Started:** 2026-12-09, in the commit that ships it

**Finished:** 2026-12-09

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

**Serves:** structure.

**What:** in the sieve, a line among an ad's first three, in its
summary, that opens with the job's title and holds pay is split into
pieces at " | ", " + ", " - " and " -- ", not inside a fact (D1); a line
that followed the title in its block, which the headings stage split
off as a repeat, is split the same way, with no title piece. Each piece
is a line of its own, placed as D2 settles: the title is the title
again, left out; a piece with pay, or one joined by " + ", the benefits;
a place the details; the rest left to the steps after, which place the
job's terms in the details and the ad's opening in the summary.

**Why:** in the ads' first three lines, 343 open with the title and
carry pay, 309 of them embedded whole in the summary, the title, places
and terms among the pay and perks.

**Steps:** a failing test of three straplines, ad 225682457's among
them; the step (`internal/sieve/strapline.go`), before the others; then
over every ad, the lines moved and the share embedded, the test lines,
and a sample of the pieces judged blind on a written rubric.

**Done when** the test passes and the pieces are judged right on a
sample, the share embedded and the test lines measured before and
after.

## What happened

- **Outcome:** against Done when, met. Ad 225682457's strapline is five
  lines: "Sales Engineer" left out; "Birmingham £45,000 - £50,000",
  "Commission", "Training" and "Progression" the benefits.
- **Over every ad** (`chunk -json` and `lines -sieve`, with the
  classifier, against f42d9ef): 2,305 pieces in 618 ads, 302 titles
  left out, 933 pieces the benefits, 671 the details, 399 the summary.
  The share embedded holds at 81.5%, the facts at 97,837 against
  97,840, and the test lines at 80%.
- **Judged,** blind, by a Claude judge on a written rubric, 80 pieces
  drawn at random: first 68 right, 8 wrong and 4 broken. The broken were
  prose that opens with the title ("Quantity Surveyor - our client is a
  leading…"), now no strapline, and a strapline joined by " / ", which
  D1 doesn't split; the wrong mostly a start or a contract's length
  ("ASAP Start", "6 months") left to the summary, now the details, as
  D2's terms. A fresh 80 after: 72 right, 5 wrong, 3 broken, two of the
  broken a title made longer with a slash ("HGV Technician / HGV
  Mechanic"), now no strapline either.
- **Changes from the plan:** the facts step skips a piece already placed,
  whose pay it read twice at first (799 facts too many); and the title
  the headings stage split off as a repeat isn't a line, so a strapline
  after it has no title piece.
- **What's left:** straplines joined by " / " (a mark D1 left out);
  places the run's locations don't name ("Taffs Well", a postcode
  "RM13"); terms the facts don't read ("5 IN 7 ROTA", "Evening & weekend
  shifts"); a perk joined by " | " rather than " + " ("Weekly Pay").
- **D1 extended,** by the maintainer on 2026-12-09, after shipping:
  " / " is a mark too where a line has it twice or more ("Manufacturing
  Engineer / Darwen / £40,000 to £50,000 Per Annum / Permanent"); once,
  it's the title made longer, and unspaced ("Temp/Perm") an
  alternation, never a mark. 18 ads change; the share and the facts
  hold. And with 2026-0027, a line of pieces between bars with a label
  emoji among them is a strapline wherever it is.

