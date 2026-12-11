# Roadmap

What the lab means to do, and why. The [CHANGELOG](CHANGELOG.md) says
what it has done, and the README's
[Where it stands](README.md#where-it-stands) where it is now.

Each item is something the lab should be able to do, or find out, and
names the part of the lab's question it serves:

- **structure:** finding an ad's parts, its headings, sections and
  boilerplate;
- **metadata:** facts with a definite value, such as salary and hours;
- **taxonomies:** links to skills and occupations;
- **embeddings:** which models, for which parts;
- **search:** whether any of it makes search better, for less;
- **deployment:** running it all from Go.

Items come in four groups, the most useful first in each:

- **Now:** being worked on, each with a plan detailed enough to pick up
  cold, in its [change record](docs/changes/README.md); never more than
  three, so that it stays a queue;
- **Next:** decided, but not started;
- **Later:** meant to be done, but not yet planned;
- **Ideas:** might be done, or never; kept so they aren't lost, in a
  line or two, newest last.

Each item has an id, its year and a serial, such as 2026-0007. The year
is when the item was added, and the serial counts from 0001, starting
again each year. An id is given when the item is added, whichever group
it goes in, and is kept as the item moves, so that 2026-0007 means the
same item in a commit message years later. It names the item's change
record, its line in the CHANGELOG ("(roadmap 2026-0007)") and any branch
for it. A `TODO.md` task with a record takes an id from the same
sequence, though it never appears here. Items numbered 1 to 53 before
2026-11-09 kept their numbers as serials, so "roadmap 7" in older
commits is 2026-0007. Last id: 2026-0109.

Each item has a size too, a guess at how much work it is, as a T-shirt
size and its story points: XS 1, S 2, M 3 and L 5. An item bigger than
L is split into items that aren't, each saying what it was split from
("Split from:"). An item that can't be done before another says so
("Depends on:"), and is never in a group ahead of it.

An item whose questions aren't all settled says so, and its record
lists them. Work on it starts only once each is settled, or moved to
another item or task.

When an item ships, it leaves here for the CHANGELOG, whose line for it
ends with its id and links to its record. An item that's dropped is
deleted, and the commit that drops it names its id. Unless a plan says
otherwise, its figures are from the first sample, `ads-20261024` (1,890
distinct ads), and its commands run from the lab's folder, with `RUN`
standing for a run's name (see [Before and after](docs/PIPELINE.md#before-and-after)).

## Now

### 2026-0097. How often the chunks are wrong, measured

**Serves:** embeddings

**Added:** 2026-12-10; to Later 2026-12-10, the maintainer thinning the backlog first; to Next 2026-12-10, as the stopping rule for polishing before the service; to Later 2026-12-10, at the maintainer's word; the classifier's second opinion folded in 2026-12-10; to Now 2026-12-11, its decisions settled. **Size:** M (3)

Blind random samples of the chunks, about 100 embedded lines, 100 left
out and 100 facts, judged by the maintainer as KINDS.md has them, give
the share placed wrongly with its margin; then the classifier's second
opinion on prose lines a heading placed, judged on a sample above a cut
picked from its spread, is kept or dropped. What it turns up goes to
Next, each done or dropped before 2026-0061. The plan, and its settled
decisions, are in its
[record](docs/changes/2026-0097-how-often-the-chunks-are-wrong.md).

## Next

### 2026-0105. Who'd suit the job, kept under an applying heading

**Serves:** structure

**Added:** 2026-12-11, from 2026-0097's sample. **Size:** S (2)

**What:** a line under an applying heading ("Apply Today",
"Interested?", "Still interested…?") that says who'd suit the job ("If
you're an experienced HGV Technician… looking for…") is desirable, and
one that says what's required a requirement, as KINDS.md has them (D13),
not boilerplate by its heading (D8); a call to apply that says nothing
of who'd suit stays boilerplate.

**Why:** 6 of the 19 lines in 2026-0097's sample left out wrongly
([record](docs/changes/2026-0097-how-often-the-chunks-are-wrong.md)), the commonest cause of the job's text lost, which
is 19% of what's left out.

**Done when** such lines are placed by what they say, the lines moved
are judged on a sample, and the left-out rate's cause is gone from a
fresh draw's misses.

### 2026-0106. The employer's setting kept under its "About" heading

**Serves:** structure

**Added:** 2026-12-11, from 2026-0097's sample. **Size:** S (2)

**What:** under "About the School", "About Us" and the like, a line
saying what the employer is and whom it serves ("Our school supports
pupils with SEMH needs", "Our staff work across 4 main campuses…") is
the summary, as KINDS.md has the setting (2026-0053), not boilerplate;
its pitch about itself stays boilerplate.

**Why:** 4 of the 19 lines left out wrongly in 2026-0097's sample.

**Done when** the setting under such headings is the summary, the pitch
still boilerplate, judged on a sample of the lines moved.

### 2026-0107. Notices of what the candidate must have or pass, requirements

**Serves:** structure

**Added:** 2026-12-11, from 2026-0097's sample. **Size:** S (2)

**What:** a notice that the candidate must pass a check or have a
standing, no criminal record, the Rehabilitation of Offenders Act
exemption, drug and alcohol testing, a code of conduct on safeguarding,
is a requirement, as D15 has safeguarding and D17 the right to work,
not the recruiter's notice; equal opportunities stays boilerplate.

**Why:** 5 of the 19 lines left out wrongly in 2026-0097's sample.

**Done when** such notices are requirements at the requirements' end, as
safeguarding is, judged on a sample of the lines moved.

### 2026-0108. Facts the grammars misread

**Serves:** metadata

**Added:** 2026-12-11, from 2026-0097's sample. **Size:** M (3)

**What:** pay's period read where it follows the figure ("£12.71 per
hour", "basic salary per year", "Day Rate: £320-345"); a range read
whole ("between £170 and £280 a day", "between £50,000 and £60,000");
hours per week or per day kept; and sums that aren't the job's pay kept
out (overtime earnings, an overtime rate, a later rise, a holiday-pay
uplift, a project's value, "realistic earnings with overtime" as
on-target), and "permanent" said only after a fixed term.

**Why:** the maintainer judged 5% of the facts wrong, and the Claude
judge 16%, 11 of its extra misses wrong by the values read: the
filters these facts feed would miss or mismatch jobs.

**Done when** each case reads rightly in the fact grammars' tests, and a
fresh draw of facts, judged, has none of them.

### 2026-0109. Lines of other kinds under a benefits heading

**Serves:** structure

**Added:** 2026-12-11, from 2026-0097's sample. **Size:** M (3)

**Depends on:** 2026-0097, whose second opinion from the classifier
may place the pitch first.

**What:** under a benefits heading, the employer's pitch or a call to
apply ("Ready to Join Us?", "Join one of the UK's most established…")
is boilerplate, and a duty or a requirement goes to its own kind, as a
line's kind is its own; what's left once the second opinion is judged.

**Why:** 6 of the 10 lines embedded wrongly in 2026-0097's sample, and
5 of the 15 rightly embedded in the wrong kind.

**Done when** such lines leave the benefits, judged on a sample, and
what the second opinion already moves isn't done twice.

## Later

### 2026-0061. The service grown into a proof of concept

**Serves:** deployment

**Moved:** to Later 2026-12-10, by the maintainer; to Next 2026-12-10, after the error rate, at the maintainer's word; to Later again 2026-12-10, at the maintainer's word. **Size:** L (5)

**Depends on:** 2026-0097, 2026-0105, 2026-0106, 2026-0107, 2026-0108 and 2026-0109, the items it gave rise to, each done or dropped first (the maintainer, 2026-12-11).

**What:** grow 2026-0060's service towards what another system would
call: an ad in, every element of its representation out, its chunks,
what to embed, its facts as metadata, and later its taxonomy links and
vectors, behind an API that stays the same while what's behind it
changes, rules now and perhaps a model later (2026-0040).

**Why:** if the lab's representation of an ad ends behind a service,
starting from one keeps each step a working proof of concept, rather
than a port at the end.

**Done when** its questions are settled and planned in a record: the
API's contract and how it's versioned, which elements it returns, how
boilerplate is judged for an ad never seen, and how it would run beside
other services.

## Ideas

An idea is a heading with its id, the date it was added, its size, and
a line or two on what and why. Each wash-up prunes them: each is kept,
promoted to Later or Next with its id, or dropped.

None now.
