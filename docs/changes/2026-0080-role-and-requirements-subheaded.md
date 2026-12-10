# 2026-0080. Role and requirements split by their shape

**Status:** shipped in v0.11.0

**Decisions:** D1 settled: the role's responsibilities under "Responsibilities", in the role chunk. D2 settled: the desirable under "Desirable", in the requirements chunk. D3 settled: the right to work the requirements' last paragraph, prose. D4 settled: the subheadings shown in the normalised view. D5 settled: "Essential" over the essential, only after prose.

**Origin:** roadmap 2026-0080

**Started:** 2026-12-09, in the commit that ships it

**Finished:** 2026-12-09

## Decisions

D1 to D4 were settled by the maintainer on 2026-12-09, in one message.

- [x] **D1.** How are the role's prose and its responsibilities told
  apart? Where there's a clear boundary between them, the
  responsibilities headed or listed after the prose, a heading of lower
  rank, "Responsibilities", goes over the responsibilities, in place of
  any heading they had, and both stay in the role chunk.
- [x] **D2.** And the essential requirements and the desirable? The
  same: "Desirable" over the desirable, in place of any heading they
  had for it, under the essential, in the requirements chunk.
- [x] **D3.** Where does the right to work go? Always the requirements'
  final paragraph, as prose, not a bullet.
- [x] **D4.** The subheadings appear in the normalised view too.
- [x] **D5.** A refinement of D2, settled by the maintainer the same
  day: if and only if the requirements chunk begins with prose, and the
  ad has a heading that marks the essential from the desirable
  ("Essential criteria:"), that heading becomes the standard
  subheading "Essential".

## The plan

**Serves:** structure.

**What:** in the sieve's chunks (`chunksOf`), each line and heading of
the role and the requirements keeps whether its section was the
responsibilities' or the desirable's, whether it's a list's item, and,
for the requirements, whether its words say it's desirable, by the
desirable phrases of `internal/sections/headings.txt`. A clear boundary
is one past which everything is the part to subhead: the role's
responsibilities, lines under their heading or the items that end it
after its prose; the desirable, lines under their heading or those at
the end that say so. There the chunk gets the subheading, and the
part's own heading goes. Lines of the right to work, and of
safeguarding, which already go last (D15, D17), are joined as one
paragraph of prose. The normalised view takes the chunks' text, so it
shows the subheadings as it is.

**Why:** judging showed the role and the responsibilities, and the
essential and the desirable, the hardest pairs to tell apart line by
line; a decision per section, by its shape, is steadier, and the
essential and the desirable matter to matching a candidate.

**Steps:** failing tests (responsibilities headed and listed, the
desirable headed and worded, the right to work last, no clear
boundary); the change; then over every ad, the chunks subheaded, the
share embedded, and the judged test lines of those kinds scored in
eight kinds by the subheading each falls under.

**Done when** the split is scored against the judged lines of those
kinds, and the chunks keep the essential and the desirable apart again.

## What happened

- **Outcome:** against Done when, met, with a caveat on the score. The
  chunks keep the essential and the desirable apart again.
- **Over every ad** (`chunk -json`, with the classifier): "Responsibilities"
  in 8,038 of 25,962 role chunks; "Desirable" in 5,364 of 27,769
  requirements chunks, against 591 before, the ads' own; "Essential" in
  641. The share embedded 81.55% to 81.44%, the headings dropped
  outweighing the subheadings; the facts unchanged at 97,849; no line
  changes kind, so the test lines hold at 80%.
- **The judged lines of those kinds,** 78 of the test lines, each given
  the kind its place under a subheading says: 55 right, against 60
  before. The difference is the judgements': seven are lists of tasks
  after the role's prose ("Conducting quality inspections to uphold
  repair standards."), which the maintainer judged the role on
  2026-12-04, before D1 made such lists the responsibilities; one more
  of the responsibilities and one of the desirable are found. The score
  can't settle this item until those lines are judged again under D1.
- **Changes from the plan:** "an advantage", "a plus" and "an asset"
  join the desirable phrases, as "Exposure to Python, SQL, or Excel is
  an advantage" was missed; a heading of the desirable is said
  "Desirable" alone wherever it is, boundary or not ("Desirable
  Experience"), at the maintainer's word; and the role's part before
  the boundary must be prose alone, as a role with a list of duties
  before a heading the sections stage read as responsibilities ("you
  will") got "Responsibilities" over its requirements. D5, "Essential",
  was added while the work was under way.
- **What's left:** the judged lines of the role and the
  responsibilities, judged again under D1.
- **D5 revised,** by the maintainer on 2026-12-09, reading an ad of the samples:
  an essential heading with no closing colon ("Essential Experience &
  Skills", an ampersand and no punctuation) is a heading, not prose, so
  it's "Essential" wherever it is; one ending with a colon reads as
  prose introducing its list ("Essential criteria:"), and is made
  "Essential" only where the requirements open with prose, as D5 had it.
- **And again,** the same evening, reading an ad of the samples: where the
  requirements split into the essential and the desirable, and the
  essential are listed, "Essential" goes over their list, in place of
  the ad's own essential heading, whatever its punctuation, or before
  the list's first item, after any prose that opens them, where they
  had none; it looked odd without it.

