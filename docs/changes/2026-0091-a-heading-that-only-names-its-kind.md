# 2026-0091. A heading that only names its kind replaced by the kind

**Status:** open

**Decisions:** D1 reopened (any heading that only names its kind is left out, colon or not, to settle); D2 open, what counts as only naming it; D3 open, the kind's name in the normalised text.

**Origin:** roadmap 2026-0091, from the maintainer's question on 2026-12-09 about "Your Role as a Sales Engineer Will Include:"

## Decisions

- [ ] **D1.** Which headings that name their chunk's kind in more than
  one phrase are left out of it? Settled by the maintainer on
  2026-12-09: a heading made only of its kind's words, with fillers
  ("&", "and", "our", "the"), such as "Pay & Benefits", "Our benefits"
  and "The package", is left out, adding nothing but the signal that
  the section has begun, which the sieve still takes from it. A heading
  ending with a colon reads as prose introducing a list, "Your Role as
  a Sales Engineer Will Include:", and stays.

  Reopened by the maintainer on 2026-12-10: any heading that means the
  same as its chunk's kind is left out in favour of the kind, which the
  normalised text gives in title case (D3). "Duties will include:"
  says nothing "Responsibilities" doesn't, colon or not. Proposed: such
  a heading is left out whether or not it ends with a colon; a heading
  that says more than its kind stays (D2).
- [ ] **D2.** What counts as a heading that only names its kind?
  Proposed: a rule first, for the common shapes (the kind's words,
  fillers such as "&", "and", "our", "the", "your", and an introducing
  verb: "will include", "include", "may include", "ideally have",
  "in return"), then the learned heading model (2026-0081) for the long
  tail, as 2026-0098 takes a cue first and the classifier after. A
  heading that carries content stays: "Safeguarding and DBS
  Compliance", "Where you'll work" (a place), "The role is ideal if you
  want:" (who'd suit), a brand's strapline used as a heading (a pitch).
  Over every ad on 2026-12-10, headings that aren't a known phrase head
  embedded lines in 17,992 ads' roles, 21,525 ads' requirements and
  12,629 ads' benefits.
- [ ] **D3.** Does the normalised text give each chunk its kind?
  Proposed: each chunk's text opens with its kind in title case
  ("Summary", "Role", "Requirements", "Benefits"), and its subheadings
  ("Responsibilities", "Essential", "Desirable") stay within. A word a
  chunk in the embedding, harmless with one embedded text an ad; written
  where a chunk's text is put together, so the service (2026-0061) has
  it too. To settle: whether the kind's name goes into the embedded
  text, or only into the normalised text a reader sees.

## The plan

Written when work starts.

## What happened
