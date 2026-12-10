# 2026-0096. A sentence the ad says twice embedded once

**Status:** shipped, unreleased

**Decisions:** none open: a small fix, at the maintainer's word to fix rather than add ideas.

**Origin:** roadmap 2026-0096, an idea found reading the 2026-12-01 sample's run; to Now at the maintainer's word

**Started:** 2026-12-10

**Finished:** 2026-12-10

## The plan

**Serves:** embeddings

**What:** a sentence of four words or more said again in the ad's embedded chunks goes to the boilerplate the second time, as KINDS.md's "a line the ad says twice"; subheadings and lines ending in a colon kept, a subheading left empty dropped.

**Done when** the repeats moved are marked right in the maintainer's before and afters, and nothing else moves.

## What happened

- Measured before starting: 1,989 exact repeats in 1,022 ads (3.5%), 0.21% of the embedded text; most in the benefits (894), then the requirements (573), the role (367) and the summary (155). Near repeats left out: they'd need a model.
- **Built:** a sentence of four words or more already said in the
  embedded chunks, read in the order they're written, goes to the
  boilerplate the second time; subheadings and lines ending in a colon
  are kept, and a subheading left empty goes. A list item among list
  items says it again over a lone line before it ("Salary: Up to
  £40,660…" and "- Salary up to £40,660…"): the item is kept and the
  line goes, at the maintainer's word.
- **Over every ad,** with the other fixes of the same change (roles and
  requirements that open with a list, the maintainer's before and
  afters, 2026-0099's first part): embedded 81.1% to 80.8%, in 203,702
  chunks; facts 83,515 to 83,519; ads with no summary 2,855 to 2,304.
  The maintainer marked 18 before and afters, 12 right, and checked the
  other 6 ads fixed, with 4 more issues they raised fixed the same
  night. A second pass of the moves over every ad changed nothing.
- **Outcome:** shipped, against Done when.
