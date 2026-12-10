# 2026-0091. A heading that only names its kind replaced by the kind

**Status:** shipped, unreleased

**Decisions:** D1 settled: any heading that only names its kind is left out, colon or not; D2 settled: a rule of fillers and known phrases, then the learned headings for a heading of fillers alone; D3 settled: each chunk opens with its kind in title case, in the embedded text too.

**Origin:** roadmap 2026-0091, from the maintainer's question on 2026-12-09 about "Your Role as a Sales Engineer Will Include:"; idea 2026-0095 taken in on 2026-12-10

**Started:** 2026-12-10, in 5806916

**Finished:** 2026-12-10

## Decisions

- [x] **D1.** Which headings that name their chunk's kind in more than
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
  that says more than its kind stays (D2). Settled so by the
  maintainer on 2026-12-10: the rule is theirs.
- [x] **D2.** What counts as a heading that only names its kind?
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
- [x] **D3.** Does the normalised text give each chunk its kind?
  Proposed: each chunk's text opens with its kind in title case
  ("Summary", "Role", "Requirements", "Benefits"), and its subheadings
  ("Responsibilities", "Essential", "Desirable") stay within. A word a
  chunk in the embedding, harmless with one embedded text an ad; written
  where a chunk's text is put together, so the service (2026-0061) has
  it too. Settled by the maintainer on 2026-12-10: the kind's name goes
  into the embedded text too, not only into the normalised text a
  reader sees, so the two are one text and can't drift apart; it costs
  a word a chunk.

  Settled by the maintainer on 2026-12-10: the rule first, then the
  heading model.

## The plan

**Serves:** structure

**What:** a heading that only says what its chunk is, however it's
worded, left out of the chunk's text, each embedded chunk opening with
its kind in title case instead (D1, D3); what counts as only naming
it, a rule of fillers and known phrases, then the learned headings
(D2).

**Steps:** (1) the rule, with a failing test; (2) the kind's title on
each embedded chunk; (3) the learned headings for the long tail;
(4) measured over every ad, the headings dropped sampled.

**Done when** headings that only name their kind are left out over
every ad, judged right on a sample of those left out and those kept,
each chunk opens with its kind in title case, and the share embedded
and the test lines are measured.

## What happened

- **The rule** (`onlyNamesKind`, `internal/sieve/kindheading.go`): a
  heading's key with its fillers taken out (determiners, pronouns, "key",
  "main", and the verbs that introduce a list: "will include", "ideally
  have", "can expect to receive", "we're looking for someone who") is
  nothing, in a section of the chunk's kind, or is made of known
  phrases, one of them the chunk's own kind ("skills experience", "pay
  benefits"). The desirable's and the essential's headings stay, to mark
  their sub-lists, as do headings that say more ("Safeguarding and DBS
  Compliance", "Where you'll work", "The Successful Sales Engineer Will
  Need:", "Immediate Start" in a summary).
- **The learned headings,** D2's model: a heading of fillers alone in no
  known section, "What do you need?", "You should also have", is left out
  where it was learned as its chunk's kind. Used no further: most
  learned headings that still show carry content ("customer service",
  "competitive rates", "who this will suit"), which only naming the kind
  can't be told from by the learned kind alone.
- **A heading that names the work,** taken in from idea 2026-0095 at
  the maintainer's word, on an ad with "Your Day-to-Day" over the role's
  prose: a role heading of the responsibilities, or of the day to day
  ("Your Day-to-Day", "Duties will include:", "What you'll be doing"),
  left out by the rule, is the subheading "Responsibilities" over what
  it heads, prose or list, as the ad marks the boundary itself.
- **The kind's title** opens each embedded chunk: "Summary", "Role",
  "Requirements", "Benefits" (D3).
- **Measured** over every ad, without the classifier, against the run
  after 2026-0090: 7,688 heading lines out of the embedded text, every
  sampled one a wording of its chunk's kind ("In return for the above
  you can expect to receive:" 300, "We're looking for someone who:"
  168, "Your responsibilities will include:" 163, "Skills & Experience"
  150); "Responsibilities" over 1,318 more roles, nearly all a list
  whose heading went, and 30 more over prose under a heading of the
  work. With the classifier and the learned headings, as the lab runs: 82.1%
  of an ad's tokens embedded, in 202,166 chunks, the share up from
  81.5% as each embedded chunk's kind adds a word or so, more than the
  headings left out take away. The test lines can't move: the kind of
  each line is placed before the chunks are written, which this
  doesn't touch.
- **Outcome:** against Done when: headings that only name their kind
  are left out over every ad, every one sampled right, those that say
  more kept; each embedded chunk opens with its kind; the share and
  chunks measured. Idea 2026-0095 closed with it.
