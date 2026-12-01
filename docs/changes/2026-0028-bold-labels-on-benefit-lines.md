# 2026-0028. Bold labels on benefit lines aren't headings

**Status:** shipped, unreleased

**Decisions:** D1 settled: runs of two or more, after a heading or a
colon. D2 settled: known kinds too, if most aren't. D3 settled: a bold
line amid a run. D4 settled: under any heading. D5 settled: every run off
the tuning half judged. D6 settled: ideas 2026-0067 and 2026-0068.

**Origin:** roadmap 2026-0028

**Started:** 2026-12-01, in 68d772095a7c5b4bbc57e6bc88150d8b5d5fd569

**Finished:** 2026-12-01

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

- [x] **D1.** Which lines are a list's? Settled on 2026-12-01: two or more lines or
  paragraphs in a row, each with a short bold label and its text on the
  same line, all with the same mark after the label; straight after a
  heading with nothing under it, or a line ending in a colon, but not a
  field or a code. Two, not three, as 20 of the 101 are two, mostly
  shifts ("Early: …", "Late: …").
- [x] **D2.** A label of a known kind among them ("Realistic OTE",
  "Taking Responsibility")? Settled on 2026-12-01: a line too, where most of the
  run's labels are of no known kind; a run of mostly known kinds
  ("Experience:", "Benefits:") stays headings.
- [x] **D3.** A bold line alone among them? 28 stand between two such
  lines. Settled on 2026-12-01: a line of the list, as the item says, where the
  run goes on after it, and it's of no known kind.
- [x] **D4.** A run under a heading of no known kind (23 of the 101)?
  Settled on 2026-12-01: read the same way, so it's guessed at as one section, not
  as one for each line.
- [x] **D5.** How is it checked? With only about a hundred runs, a sample
  isn't needed. Settled on 2026-12-01: tune on half the ads, by a hash of their
  IDs, and judge every run read in the other half, at least 85% rightly a
  list of the section it's put in; and 20 runs not read, at least 15
  rightly not.
- [x] **D6.** What's left to other items? Settled on 2026-12-01: ideas of their own
  for the two bigger shapes found here: a sentence whose opening words
  are in bold, read as a heading (697 of the 906 go on in lower case);
  and lone labels that are terms ("Position type:", "IR35 status:",
  "Start time:"), read as headings of one line as they're not in the
  fields' list.

## The plan

**Serves:** structure

**What:** read a run of lines that each open with a short bold label,
with the same mark after it, straight after a heading or a line ending
in a colon, as lines of a list under that heading, not each a heading of
its own; and a bold line amid such a run as one of its lines.

**Why:** each label is now a heading of its own, mostly of no known
kind, so a list under one heading is guessed at line by line and
scattered across chunks (see the measurements above).

**What's known:** the measurements above. Headings splits a bold opening
off its line as a heading without saying so, and knows no kinds; the
sections stage does, and already reads some headings as text
(`Joined`, `Demoted`). So headings marks a heading it split off a bold
opening, `lead` in the parts' JSON, and sections joins a run's labels
back to their lines, as items of a list, before dividing.

**Steps:**

1. Save a run before: `go run ./cmd/pipeline run claude/before-0028`.
2. Failing tests first, in made-up text: a run of two or more after a
   heading, and after a line ending in a colon, is a list; a label of a
   known kind among most of none, and a bold line amid the run, are its
   lines; a run of mostly known kinds, a run with mixed marks, a run with
   no mark, a lone label, and a run after a field or a code stay as they
   are.
3. `headings` marks a heading split off a bold opening; `sections` joins
   runs.
4. Run again, `pipeline compare`: heading uses and unmapped sections
   before and after, and that nothing else moved; chunk every ad, and
   where the runs' text goes.
5. D5's check: every run read off the tuning half judged, and 20 runs
   not read; kept in the private data store.
6. PIPELINE.md's Headings or Sections and Known gaps, the README, and the
   CHANGELOG.

**Done when** such runs are lists under their heading, with tests in
made-up text; D5's checks pass; a run against the one before shows what
moved; and PIPELINE.md says how.

## What happened

- **Outcome:** met. `headings` marks a heading it split off a line's bold
  opening (`lead`, in the parts' JSON), and `sections.Joined` reads a run
  of such lines by D1 to D4 as the items of a list under the heading or
  line before it (`labelled`). `TestDivideBoldLabels` holds each shape,
  in made-up text, and those left as they are; written first, it failed
  on the four that are lists.
- **D5, passed:** the rule was written from the measurements above, over
  all the ads, and wasn't changed after; every run in half of them, by a
  hash of their IDs, was judged, by a judge that hadn't seen the rules:
  of 37 runs read, 35 are rightly a list of the section they're put in
  (95%, 85% needed); of 20 runs not read, drawn at random (seed 2801), 17
  rightly not (15 needed).
- **The 2 wrong** both follow a sentence ending in a colon, which is
  text, not a heading, so the list joins the section before it ("Training
  will initially be carried out on day shift …:", then the shifts, under
  "We're looking for someone who is:"). Before, each line was a section
  of its own, guessed at alone. **The 3 missed:** a list whose labels are
  mostly of a known kind ("Competitive Salary:", "Overtime
  Opportunities:"), left as headings by D2, and two whose heading isn't
  straight before them. None is fixed, to keep the sample a check.
- **Measurements:** runs `claude/before-0028` and `claude/after-0028`:
  blocks, heading counts, boilerplate and the view unchanged; heading
  uses 95,820 to 95,476, of a known kind 81% to 82%, ads with every
  heading known 16,692 to 16,707; 139 headings of no known kind are gone.
  Over every ad, 80 runs, 346 lines in 70 ads, are read as lists, 23 of
  them under benefits, 15 requirements and 13 details. Chunked, those 70
  ads have 1,747 fewer tokens under headings of no known kind (5,083 to
  3,336) and 611 more embedded, as lists placed by their heading join its
  chunk.
- **Found in the wash-up:** the chunks above were measured against the
  boilerplate index of the run before. With the latest run rebuilt by
  this change, 8 more ads change: lines that are now a list's items
  repeat across one employer's ads, and are found as boilerplate, as an
  agency's "Your Impact as …" list is in 4 ads. `pipeline compare` showed
  boilerplate unchanged, at its precision.
- **What's left:** a list after a sentence ending in a colon; lists of
  mostly known labels; ideas 2026-0067 and 2026-0068.
