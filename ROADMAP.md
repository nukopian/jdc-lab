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
commits is 2026-0007. Last id: 2026-0098.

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

Nothing: 2026-0097 is first in Next.

## Next

### 2026-0097. How often the chunks are wrong, measured

**Serves:** embeddings

**Size:** S (2)

**What:** a blind random sample of embedded lines, and one of the
details' facts, about 100 each, judged right or wrong as KINDS.md has
them, a model judging first and the maintainer settling.

**Why:** every reading of chunks so far has been by example, and each
finds a new template misplaced, a few hundred lines; without a rate,
no one can say whether that's a long tail or a crack, nor when reading
more stops paying. The wash-up of 2026-12-10 found eleven such things
in the 2026-12-01 sample's run, four of them in the facts.

**Done when** the share of embedded lines and of facts placed wrongly
is given with its margin in PIPELINE's What it measured, and a reading
round's finds can be weighed against it.

### 2026-0098. The role's prose found in the summary

**Serves:** structure

**Size:** M (3)

**What:** where an ad's role is a list alone, its prose is often in
the summary: the summary's penultimate paragraphs, those focused on
the task rather than the client ("You will supervise a multi-skilled
maintenance team and service partners…"), moved to the head of the
role, before its "Responsibilities". A paragraph about the client or
the employer stays in the summary, though it opens the same way
("You'll be working for an innovative fintech start-up…"), as does the
first, which says what the job is (the maintainer, 2026-12-10). 1,781
of the 6,966 ads whose role is only a list have a later paragraph
opening "You'll", "You will", "In this role" or "As a", by those
openings alone. Questions to settle before work starts: how to tell a
paragraph about the task from one about the client (its subject, the
work or the employer; a cue, or the classifier); how far back from the
summary's end, the last paragraph being often a call to apply; not
"This role would suit…", which says who'd suit, desirable; and a
paragraph that is half client, half task.

**Why:** the summary says what the job is at a glance, the role what
it's like; the role's prose in the summary blurs both, and leaves a
role of tasks with no account of the job.

**Done when** the paragraphs moved are judged right on a blind sample,
about 9 in 10, and none that says what the job is at a glance moves.

### 2026-0069. Pay's basis and ranges read more closely

**Serves:** metadata

**Size:** S (2)

**What:** what 2026-0066's checks found and left: an extra called
earning potential read as the total ("by up to a further £8,000");
"Earn £35,517 annually, with the opportunity to boost …" read as on
target, not base; "£90k-120k uncapped OTE", "estimated earnings" and
"basic annual earning potential" missed; and a range with its thousands
on its top figure alone ("£42-48,000", read as from £42), in 88 ads.

**Why:** pay as metadata is only as good as the pay it reads: a range
read as from £42 would drop its ad from a filter of "over £30,000".

**Done when** each is read as its ad means, checked on ads not yet
judged, of which few with an on-target figure are left in the held
half.

### 2026-0090. Pay that isn't the job's pay kept out of its facts

**Serves:** metadata

**Added:** 2026-12-09; to Next 2026-12-10. **Size:** M (3)

**What:** sums the pay grammar reads as the job's pay that aren't: a
joining bonus or golden hello ("A £500 Golden Hello", 105 ads), a
relocation sum ("up to £5,000 to help you settle in", 20 ads), a bonus
on top ("quality based bonuses up to £10k"; a benefits line with
"bonus" and a sum in 1,948 ads, not all wrong), a project's or
contract's value ("Project Value: £200,000"), hours that aren't the
job's ("Hours: 40 Per week" read twice; "Moving from more than 2 hours
away"), and a postcode's "0PA" read as per annum, about 150 lines. The
lines stay embedded in the benefits; their sums aren't the job's pay. A
basis for a one-off sum and a bonus in grammar's Pay, with a task
there, or cues here, as 2026-0063 keeps a referral reward out.

**Why:** a golden hello listed as pay looks like a second salary, and a
filter on pay is only as good as the pay it reads.

**Done when** none of those is the job's pay or hours, checked on ads
not yet judged, the job's own pay unchanged.

### 2026-0061. The service grown into a proof of concept

**Serves:** deployment

**Size:** L (5)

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

### 2026-0091. Headings of their kind's words alone left out

**Serves:** structure

**Added:** 2026-12-09; to Next 2026-12-09. **Size:** S (2)

**What:** a heading is left out of its chunk only when the whole of it
is one of its kind's phrases ("Benefits"), so "Pay & Benefits" (85
ads), "Our benefits" (40) and "The package" (172) stay in it as lines,
embedded. As D1 in its
[record](docs/changes/2026-0091-headings-of-their-kinds-words.md)
settles, a heading made only of its kind's words and a few fillers is
left out too, still marking its section; one ending with a colon, prose
introducing a list, stays.

**Why:** such headings add nothing to an embedding but the section's
name, which the chunk's kind already gives.

**Done when** they're left out over every ad, the headings with a colon
kept, and the share embedded and the test lines measured.

## Later

### 2026-0085. An employer's inclusion statement, boilerplate

**Serves:** structure

**Added:** 2026-12-08; to Later 2026-12-08. **Size:** S (2)

The sieve's policy cue (2026-0079, D12) knows equal opportunities and
"diverse and inclusive", but not an employer's inclusion statement in
other words: "We want everyone at Dornan to feel welcome, valued, and
supported. By embracing different backgrounds…" (ad 225682840, under
"Be Yourself:") goes to the classifier, which calls it the summary.
Phrases to add, judged before they're kept, as "inclusion" alone is
often a school's work with its pupils or a requirement ("Commitment to
inclusion and celebrating all abilities"): among the lines the
classifier puts in a job's kind, "be themselves" 10, "feel welcome" 12,
"valued and supported" 15, "different backgrounds" 9, "inclusive
environment" 32, "inclusion" 66. The same ad's "Dornan Strava Club:
employees can take part in fitness challenges…", a perk the classifier
calls the role, shows its other weak spot, the employer's culture.
A statement that goes on to name the people it would welcome ("… from
people with lived experience and/or knowledge of disability or social
exclusion") says who'd suit the job, and is desirable, not boilerplate
(the maintainer, 2026-12-10, judging 2026-0086's sample).

### 2026-0084. An employer's setting told by what it does

**Serves:** structure

**Added:** 2026-12-08; to Later 2026-12-09. **Size:** S (2)

Under an "About Us" or "About the School" heading, a line telling the
setting by what it provides ("we provide specialist education for
learners who need …"), rather than by what it is, is the employer's
own text to the sieve, boilerplate, and left out of search: 38 lines of
one wording alone. A cue for a setting told by its service, or the
classifier asked of the company heading's lines, measured on the
settings and pitches judged so far.

### 2026-0064. A heading with nothing under it left out of the embeddings

**Serves:** embeddings

**Added:** 2026-12-01; to Later 2026-12-04. **Size:** S (2)

On 2026-12-01, by the chunker, 1,459 chunks of 29,240 ads, 990 of them
the role's, were a heading and nothing else, as its lines all went to
the details or the boilerplate, or never came, and were marked to embed. Whether a bare
heading is worth embedding, or is to be left out, or is a title that
says what the job is, judged on a sample.

### 2026-0063. An agency's range and a referral reward kept out of every fact

**Serves:** metadata

**Added:** 2026-11-30; to Later 2026-12-01. **Size:** S (2)

Roadmap 2026-0052 reads the facts of boilerplate sentences only where
they're likely the job's: not a work pattern in an agency's notice or
its range of contracts, nor pay that's a referral reward or turnover.
The same cues fire on facts read outside boilerplate too, on 1,367 of
15,682 work patterns (8.7%) and 164 of 8,279 pay facts in the latest
run: whether to apply them to every fact read, judged on a sample, and
by how many ads each sentence is in, not by sentence alone, as one
sentence can be in hundreds. An agency's range is missed, too, where it
names one kind of contract ("daily supply, long term and permanent
opportunities across all age groups", in about 240 ads), and a permanent
job only offered is turned down in boilerplate alone.

Nor are the cues asked of the boilerplate sentences that roadmap
2026-0070 takes out of a details section: all their facts are listed,
as when they were details. Asked, 132 ads would lose 180 facts on the latest
run: 138 work patterns, mostly agencies' notices of their contracts,
rightly, and 5 pay, referral rewards, rightly too, but 37 hours, mostly
the job's ("guaranteed 42.5 hours per week"), as the cues keep no hours
from boilerplate. Measured at the wash-up of
2026-12-04 and left for this item.

## Ideas

An idea is a heading with its id, the date it was added, its size, and
a line or two on what and why. Each wash-up prunes them: each is kept,
promoted to Later or Next with its id, or dropped.

### 2026-0023. Split a list with no heading by its wording

**Added:** 2026-10-28. **Size:** M (3)

A list that follows a headed one, with no heading of its own, lands
under the heading before it, even when its lines read as another kind:
requirements under "Responsibilities:", embedded as duties. The
openings that already place a line's wording as duties or requirements
could split such a list off, as a section of its own.

### 2026-0068. Bold labels of terms read as fields

**Added:** 2026-12-01. **Size:** S (2)

A lone line with a bold label that's a term of the job ("**IR35
Status:** Inside", "**Start time:** …", "**Grade:** …") is a heading of
no known kind over one line, as its label isn't a known field's: some of
1,195 lone labels with a colon, and of the terms in 2026-0028's runs.
"Please note:", 185 of them, isn't one. Found by 2026-0028.

### 2026-0092. Courses that read as jobs said so in the summary

**Added:** 2026-12-10. **Size:** S (2)

Some ads are a training course, not a job, and say so only in passing:
"Please note that this is a training programme and course fees apply"
under "Step 4 - Guaranteed Job Placement", "This course is open to
everyone" under "To be eligible for the course, you must:". Such a line
belongs at the front of the summary, so the embedded text doesn't read
as a job. Found judging 2026-0086's sample.

### 2026-0093. The employer's pitch as the summary when there's none

**Added:** 2026-12-10. **Size:** M (3)

An ad with no summary of its own sometimes has only the employer's
pitch to say where the job is: "This is a fantastic opportunity to join
a thriving and highly regarded nursery in Fulham…". The pitch is left
out today; where nothing else says what and where the job is, it could
stand as the summary. A rule over the whole ad, not one line, so to be
measured first. Found judging 2026-0086's sample.

### 2026-0094. A three-layer classifier, MiniLM-L3

**Added:** 2026-12-10. **Size:** S (2)

2026-0086's D1 planned paraphrase-MiniLM-L3-v2, three layers, if
MiniLM-L6 held: perhaps twice as fast again. Trained and exported as L6
was, and judged as 2026-0086 judged L6, on a blind sample of the lines
it and L6 place on opposite sides of embedded and left out. Trained on
2026-12-10 (`models/classifier-minilm-l3-six`, unused): val 93.2%
against L6's 94.9%, and on the 214 hardest test lines, the classifier
alone, 66% against L6's 72% and bge-small's 75%, the loss mostly on
lines under no known heading (70% against 78%): weaker, so judging it
can wait.

### 2026-0095. A heading that leads the responsibilities made "Responsibilities"

**Added:** 2026-12-10. **Size:** S (2)

2026-0080 puts "Responsibilities" where the role's prose gives way to
its list, but a heading of the list itself, "Your Day-to-Day" or "Your
Role and Responsibilities", stays as the ad wrote it, in about 300 ads,
where the standard subheading would do. Found reading the 2026-12-01 sample's run.

### 2026-0096. A sentence the ad says twice embedded once

**Added:** 2026-12-10. **Size:** S (2)

"At present we are unable to offer visa sponsorship", after a sentence
of the same paragraph that already says so, is embedded twice: a
repeat within an ad, left out the second time, as KINDS.md's
boilerplate has "a line the ad says twice". 10 ads with the visa
sentence alone; other repeats not yet counted. Found reading the 2026-12-01 sample's run.
