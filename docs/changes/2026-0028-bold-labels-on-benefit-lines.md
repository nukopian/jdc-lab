# 2026-0028. Bold labels on benefit lines aren't headings

**Status:** open

**Decisions:** D1 open: which lines. D2 open: labels of a known kind. D3
open: a bold line among them. D4 open: under a heading of no known kind.
D5 open: how it's checked. D6 open: what's left to other items.

**Origin:** roadmap 2026-0028

## Measured before the decisions

On 2026-12-01, over the four samples' 27,094 distinct ads. The item was
written of 6 headings, in lists roadmap 2026-0024 split out of their
items; the shape is wider. A line or paragraph whose bold opening is read
as a heading, the rest of it as text under it, is in 4,020 ads, 6,424
times, 3,379 of them of no known kind:

| After the bold opening | No known kind | Known kind | Such as |
|---|---:|---:|---|
| a colon | 2,177 | 2,258 | "IR35 Status: Inside", "Please note: …" |
| nothing | 906 | 681 | an advertiser's name, then "is recruiting for …"; "Apply now by …" |
| a dash | 274 | 105 | "Collaboration - We work as a team" |
| a bar | 22 | 1 | a strapline |

**In runs.** 333 runs, in 317 ads, are two or more such lines in a row,
with the same mark and most of no known kind. What comes straight before
a run tells lists from the rest, by the runs read:

| Before the run | Runs | What they are |
|---|---:|---|
| a bold line or heading tag | 79 | mostly lists: "Our Values", "Key Responsibilities", "Candidate Profile", "Financial Rewards" |
| a line ending in a colon | 22 | lists: "There are vacancies across two shift patterns:" |
| anything else | 232 | mostly terms ("Grade: 9", "Reporting Office: …"), or an agency's notices |

Some of the 79 aren't lists: a field in bold ("Closing date: …") or a
code ("#LI-…") before notices.

**Where their text goes.** The 101 runs of the first two rows, in 92 ads,
are 409 lines of 5,342 words. Each is a section of its own, guessed at
alone, so a list under one heading is scattered: of the lines under a
heading of requirements, 12 are in the requirements' chunk and 21 in the
summary's; under responsibilities, 16 and 14, with 11 in the details;
under benefits, 27 are in the benefits' and 12 in the summary's. By
words, 192 are embedded where their section isn't, and 967 left out
where it is, some of them rightly, as facts or boilerplate.

## Decisions

- [ ] **D1.** Which lines are a list's? Recommended: two or more lines or
  paragraphs in a row, each with a short bold label and its text on the
  same line, all with the same mark after the label; straight after a
  heading with nothing under it, or a line ending in a colon, but not a
  field or a code. Two, not three, as 20 of the 101 are two, mostly
  shifts ("Early: …", "Late: …").
- [ ] **D2.** A label of a known kind among them ("Realistic OTE",
  "Taking Responsibility")? Recommended: a line too, where most of the
  run's labels are of no known kind; a run of mostly known kinds
  ("Experience:", "Benefits:") stays headings.
- [ ] **D3.** A bold line alone among them? 28 stand between two such
  lines. Recommended: a line of the list, as the item says, where the
  run goes on after it, and it's of no known kind.
- [ ] **D4.** A run under a heading of no known kind (23 of the 101)?
  Recommended: read the same way, so it's guessed at as one section, not
  as one for each line.
- [ ] **D5.** How is it checked? With only about a hundred runs, a sample
  isn't needed. Recommended: tune on half the ads, by a hash of their
  IDs, and judge every run read in the other half, at least 85% rightly a
  list of the section it's put in; and 20 runs not read, at least 15
  rightly not.
- [ ] **D6.** What's left to other items? Recommended: ideas of their own
  for the two bigger shapes found here: a sentence whose opening words
  are in bold, read as a heading (697 of the 906 go on in lower case);
  and lone labels that are terms ("Position type:", "IR35 status:",
  "Start time:"), read as headings of one line as they're not in the
  fields' list.

## The plan

Written when work starts.

## What happened

Nothing yet.
