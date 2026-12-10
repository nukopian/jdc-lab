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
commits is 2026-0007. Last id: 2026-0100.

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

### 2026-0090. Pay that isn't the job's pay kept out of its facts

**Serves:** metadata

**Record:** [2026-0090](docs/changes/2026-0090-pay-that-isnt-the-jobs-pay.md), in progress: sums that aren't the job's pay, the basis and ranges, hours and postcodes, done; the cues over every fact and a blind sample to come.

**Added:** 2026-12-09; to Next 2026-12-10, taking in 2026-0069 and 2026-0063 the same day. **Size:** L (5)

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
there, or cues here, as a referral reward is kept out of boilerplate's
facts.

Taken in from 2026-0069, pay's basis and ranges: an extra called
earning potential read as the total ("by up to a further £8,000");
"Earn £35,517 annually, with the opportunity to boost …" read as on
target, not base; "£90k-120k uncapped OTE", "estimated earnings" and
"basic annual earning potential" missed; and a range with its thousands
on its top figure alone ("£42-48,000", read as from £42), in 88 ads.

Taken in from 2026-0063, a fact that isn't this job's: the cues that
keep an agency's range of contracts and a referral reward out of
boilerplate's facts fire on facts read elsewhere too, on 1,367 of
15,682 work patterns (8.7%) and 164 of 8,279 pay facts (2026-12-01), to
be judged before they're applied to every fact, by how many ads each
sentence is in; an agency's range naming one kind of contract ("daily
supply, long term and permanent opportunities", about 240 ads) is
missed; and the cues aren't asked of what 2026-0070 takes out of a
details section, where asking would drop 180 facts in 132 ads, the work
patterns and pay rightly but 37 hours wrongly, as the cues keep no
hours from boilerplate.

**Why:** a golden hello listed as pay looks like a second salary, and a
filter on pay is only as good as the pay it reads.

**Done when** none of those is the job's pay or hours, checked on ads
not yet judged, the job's own pay unchanged.

## Next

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
openings alone. Its
[record](docs/changes/2026-0098-the-roles-prose-found-in-the-summary.md)
settles D1 to D4 (a cue first, then the classifier; the run of task
paragraphs back from the summary's end; the role's prose only; only
where the role is a list alone; a paragraph half client, half task
stays; done when about 9 in 10 moved are judged right).

**Why:** the summary says what the job is at a glance, the role what
it's like; the role's prose in the summary blurs both, and leaves a
role of tasks with no account of the job.

**Done when** the paragraphs moved are judged right on a blind sample,
about 9 in 10, and none that says what the job is at a glance moves.

### 2026-0100. The summary found in the role

**Serves:** structure

**Size:** S (2)

**What:** the mirror of 2026-0098. Where an ad has no summary and
plenty of role prose, the role's opening lines that frame the job
("This is a casual, part-time role…", "As a Care Assistant at one of
our care homes, you'll help residents…") become its summary, up
to the first line about the work ("You'll assist with daily
living…"). "You'll" alone can't tell them apart: the framing "As a
[title] at [employer]" can. At most two lines move, never the whole
role, and only where the move is clearly right (the maintainer,
2026-12-10). Checked once the chunks are built, as only then is it
known that the ad has no summary: the same pass as 2026-0098, and its
cue turned round. 3,330 of 29,239 ads have a role and no summary,
3,179 of them with three role lines or more. To settle: how many lines
may move, what counts as a line about the work, and how long a role
must be.

**Why:** the summary says what the job is at a glance; an ad without
one leaves the normalised description opening on duties.

**Done when** the lines moved are judged right on a blind sample,
about 9 in 10, and no role is left without its account of the work.

### 2026-0091. A heading that only names its kind replaced by the kind

**Serves:** structure

**Added:** 2026-12-09; to Next 2026-12-09; reframed 2026-12-10.
**Size:** M (3)

**What:** any heading that only says what its chunk is, however it's
worded, is left out of the chunk's text, and the normalised text gives
each chunk its kind instead, in title case ("Summary", "Role",
"Requirements", "Benefits"), its subheadings ("Responsibilities",
"Essential", "Desirable") kept within (the maintainer, 2026-12-10).
Today only a heading that is exactly one of headings.txt's phrases is
left out; the rest stay as embedded lines: "Your responsibilities will
include:" (632 ads), "You will ideally have:" (348), "Duties will
include:" (144), "In return for the above you can expect to receive:"
(300), "Pay & Benefits" (71). Over every ad, headings that aren't a
known phrase head embedded lines in 17,992 ads' roles, 21,525 ads'
requirements and 12,629 ads' benefits, though many of those say more
than their kind and stay ("Safeguarding and DBS Compliance", "Where
you'll work", "The role is ideal if you want:", a brand's strapline).
Its [record](docs/changes/2026-0091-a-heading-that-only-names-its-kind.md)
settles D1 (a heading ending with a colon is left out too) and D3 (the
kind's name in the embedded text too), and has D2 (what counts as only
naming the kind) open, to settle when work starts.

**Why:** a heading that only names its section adds nothing an
embedding needs, and its wording varies by ad; a chunk's kind, said
the same way in every ad, gives the normalised description a fixed,
predictable shape.

**Done when** headings that only name their kind are left out over
every ad, judged right on a blind sample of those left out and those
kept, each chunk opens with its kind in title case, and the share
embedded and the test lines are measured.

## Later

### 2026-0097. How often the chunks are wrong, measured

**Serves:** embeddings

**Added:** 2026-12-10; to Later 2026-12-10, the maintainer thinning the backlog first. **Size:** S (2)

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

### 2026-0085. An employer's inclusion statement, boilerplate

**Serves:** structure

**Added:** 2026-12-08; to Later 2026-12-08. **Size:** S (2)

The sieve's policy cue (2026-0079, D12) knows equal opportunities and
"diverse and inclusive", but not an employer's inclusion statement in
other words: "We want everyone at [Employer] to feel welcome, valued, and
supported. By embracing different backgrounds…" (ad 225682840, under
"Be Yourself:") goes to the classifier, which calls it the summary.
Phrases to add, judged before they're kept, as "inclusion" alone is
often a school's work with its pupils or a requirement ("Commitment to
inclusion and celebrating all abilities"): among the lines the
classifier puts in a job's kind, "be themselves" 10, "feel welcome" 12,
"valued and supported" 15, "different backgrounds" 9, "inclusive
environment" 32, "inclusion" 66. The same ad's "[Employer] Strava Club:
employees can take part in fitness challenges…", a perk the classifier
calls the role, shows its other weak spot, the employer's culture.
A statement that goes on to name the people it would welcome ("… from
people with lived experience and/or knowledge of disability or social
exclusion") says who'd suit the job, and is desirable, not boilerplate
(the maintainer, 2026-12-10, judging 2026-0086's sample).

### 2026-0061. The service grown into a proof of concept

**Serves:** deployment

**Moved:** to Later 2026-12-10, by the maintainer. **Size:** L (5)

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
lines under no known heading (70% against 78%). But over every ad
(2026-12-10), it places 4,989 of 766,196 lines on the other side of
embedded and left out from L6, about as many as L6 against bge-small
(4,667), and L6 tied once judged: so it may hold, and only judging can
tell. The gain is small (a run from about 215 s to perhaps 120 s), so
judging waits until speed matters, as in the service (2026-0061).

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
sentence alone; other repeats not yet counted. Found reading the 2026-12-01 sample's run. Near repeats too: an ad's framing line said again later in other
words ("As a Bank Care Assistant, you could be doing…"), found
adding 2026-0100.

### 2026-0099. Lines of other kinds stranded in the summary

**Added:** 2026-12-10. **Size:** S (2)

The summary holds lines of other kinds where an ad puts them before
any heading: list items that are tasks ("- Keeping the vehicle clean,
tidy and presentable"), requirements ("The successful Bodyshop Manager
will have a proven track record…"), who'd suit ("Are you a qualified
and passionate Nursery Nurse…?"), headings ("Working hours per
week:"). Counted first, then each moved to its chunk where a rule can
tell it. Split from 2026-0098's D3.
