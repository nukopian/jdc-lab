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
commits is 2026-0007. Last id: 2026-0086.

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

### 2026-0071. A review loop for the chunks

**Serves:** structure

**Size:** M (3)

A routine for reading the chunks by hand, before every release and
whenever asked: a fixed panel of ads and a few fresh ones, notes on
what's missed or in the wrong chunk, and an answer to each, a fix, an
idea or a reason. Each finding is kept as a labelled example too, so the
same reading can later score, or train, a model as well as the rules.
The plan is in its
[record](docs/changes/2026-0071-a-review-loop-for-the-chunks.md).

## Next

### 2026-0080. Role and requirements split by their shape

**Serves:** structure

**Size:** M (3)

**What:** with the role and the requirements each one section in the
sieve, split them again: the role's prose from the list of
responsibilities, which may not be bulleted, and the requirements from
the desirable, which come after them, usually marked, by finding the
point where each changes, working back from the section's end, rather
than placing each line apart.

**Why:** judging showed these pairs the hardest to tell apart line by
line, and the essential and the desirable matter to matching a
candidate. One decision a section, made by the shape of the text, is
cheaper and steadier than one a line.

**Done when** the split is scored against the judged lines of those
kinds, and the chunks keep the requirements' essential and desirable
apart again.

### 2026-0081. Rules learned from a model's labels

**Serves:** taxonomies

**Added:** 2026-12-08; to Next 2026-12-08. **Size:** M (3)

**What:** a model's cost paid once, offline, and rules at run time:
headings, then phrases, that go with one kind almost always in the
classifier's labels of the lines the sieve leaves, proposed as rules for
the maintainer to review, and those kept added to the headings the
sieve knows, so that it places their lines itself. Of the 55,348 lines
it leaves, 46,538 are under a heading, and 14,023 under 1,040 headings
of five lines or more whose lines the classifier gives one kind at least
90% of the time ("About the School", "Our Values"). A decision list
learned from cheap features (a heading's words, position, prose or
list, facts), or a language model asked for a phrase that catches
misplaced lines, can follow.

**Why:** each rule kept shrinks what the classifier is needed for, and
a rule can be read and corrected where a model can't. Promoted when the
maintainer asked whether the sieve could place what the classifier does:
the job's lines it can (2026-0040, step 7), the rest only by rules like
these.

**Done when** the headings proposed are reviewed, those kept are in the
sieve, the lines it leaves are counted again, and the test lines score
no worse; each learned rule checked on judged lines, as it inherits the
labels' mistakes.

Taken up on 2026-12-08, to cut the classifier's runtime; its questions
are in its [record](docs/changes/2026-0081-rules-learned-from-a-models-labels.md).

### 2026-0069. Pay's basis and ranges read more closely

**Serves:** metadata

**Size:** S (2)

**What:** what 2026-0066's checks found and left: an extra called
earning potential read as the total ("by up to a further £8,000");
"Earn £35,517 annually, with the opportunity to boost …" read as on
target, not base; "£90k-120k uncapped OTE", "estimated earnings" and
"basic annual earning potential" missed; and a range with its thousands
on its top figure alone ("£42-48,000", read as from £42), in 88 ads.

**Why:** pay as a filter (2026-0048) is only as fair as the pay it
reads: a range read as from £42 drops its ad from "over £30,000".

**Done when** each is read as its ad means, checked on ads not yet
judged, of which few with an on-target figure are left in the held
half.

### 2026-0044. Hours per month and per fortnight

**Serves:** metadata

**Size:** XS (1)

**What:** Hours knows only a day and a week, so "168 hours per month"
and "84 Hours per Fortnight" are read as bare hours, and, over 80,
dropped as implausible. Give Hours a month and a fortnight, with limits
of their own, about 744 and 336, so such hours are read with their
period.

**Why:** hours as a filter (2026-0048) compares hours across periods,
as pay is compared.

**Done when** such hours are read with their period, and the run shows
which facts moved.

### 2026-0048. Pay and hours as filters in the retrieval test

**Serves:** search

**Size:** M (3). **Depends on:** 2026-0069 and 2026-0044

**What:** test pay and hours as filters, as roadmap 2026-0034 tested
place and work pattern: queries with a range ("Warehouse Operative over
£30,000", "under 20 hours a week"), and pay compared across periods
("£12 an hour" against "£25,000 a year").

**Why:** place and work pattern paid as filters where the fact is read
right, and pay now says whether it's the base or on target (2026-0066),
so a filter on it can be fair.

**Done when** each query is ranked embedded and filtered, judged as
2026-0034's work patterns were, or by the fact's own text where it's
plain, and the record says where filtering pays.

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

## Later

### 2026-0042. Codes and straplines aren't headings

**Serves:** structure

**Added:** 2026-10-31; to Later 2026-12-04. **Size:** S (2)

Job-board codes ("INDPSAL", "#LI-KC1") on a line of their own, in bold,
are read as headings, in about 450 ads in the samples, and so are
straplines of terms between bars ("Permanent | Full-time | 37.5 hours
per week"), in about 400, some of them facts. Most are of no known
kind, starting a section the guess places; one with a kind's word in it
("Application Support | SQL") starts that kind's section, taking the
ad's opening with it. Read a line of codes as text, and one of three or
more terms between bars as text, or as facts. Found by roadmap
2026-0026, which reads those set in italic alone, of no known kind, as
text.

### 2026-0064. A heading with nothing under it left out of the embeddings

**Serves:** embeddings

**Added:** 2026-12-01; to Later 2026-12-04. **Size:** S (2)

1,459 chunks of the latest run's 29,240 ads, 990 of them the role's, are
a heading and nothing else, as its lines all went to the details or the
boilerplate, or never came, and are marked to embed. Whether a bare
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

### 2026-0029. Keywords and titles read as fields

**Serves:** taxonomies

**Added:** 2026-10-30; to Later 2026-12-04. **Size:** S (2). **Split from:** 2026-0008
(skills and occupations as taxonomy links, added 2026-10-25)

Read an ad's "Keywords:" lists, now filed as details, and its title as
fields of their own, the first step to linking them to the existing
taxonomies, so that they're filtered on, not embedded.


### 2026-0085. An employer's inclusion statement, boilerplate

**Serves:** structure

**Added:** 2026-12-08, to Later. **Size:** S (2)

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

## Ideas

An idea is a heading with its id, the date it was added, its size, and
a line or two on what and why. Each wash-up prunes them: each is kept,
promoted to Later or Next with its id, or dropped.

### 2026-0009. A fair test of embedding models

**Added:** 2026-10-25; to Ideas 2026-10-27. **Size:** L (5)

Rerun the first comparison of `BAAI/bge-base-en-v1.5` and
`intfloat/e5-small-v2` fairly, with E5's prefixes and many sections,
beside other small local models.

### 2026-0023. Split a list with no heading by its wording

**Added:** 2026-10-28. **Size:** M (3)

A list that follows a headed one, with no heading of its own, lands
under the heading before it, even when its lines read as another kind:
requirements under "Responsibilities:", embedded as duties. The
openings that already place a line's wording as duties or requirements
could split such a list off, as a section of its own.

### 2026-0025. Split inline lists into items

**Added:** 2026-10-30. **Size:** S (2)

Some ads run a list along one line, its items between bullet symbols
("Free parking • Pension • 25 days' holiday"). Cleaning drops the
symbols, so the list is embedded as one line of text: the symbols could
split it into items instead. 49 ads in the samples.

### 2026-0027. Keep what label emoji mean, wherever they are

**Added:** 2026-10-30. **Size:** M (3)

Cleaning writes a label emoji as its English label only when it opens a
line ("📍 Leeds" is "Location: Leeds"), and drops it anywhere else. So
a line of facts set between emoji ("📍 Bristol | 💰 £26,000-£28,000")
keeps the location's label but loses the pay's, a label emoji after a
bullet gets none, and only one of the 24 clock faces is mapped (about
56 lines in the samples open with another). The other way, a mapped
emoji used as decoration gets a label it shouldn't ("📞 Participate in
an on-call rota" would be a contact): a label could wait for text that
reads as a value of it.

### 2026-0030. Skills linked to a skills taxonomy

**Added:** 2026-10-30. **Size:** L (5). **Split from:** 2026-0008

Match the skills an ad names, in its keywords and its requirements, to
an existing skills taxonomy, so they're filtered on, not embedded.
Needs the taxonomy's data in the lab.

### 2026-0031. An occupation coded from the title

**Added:** 2026-10-30. **Size:** L (5). **Split from:** 2026-0008

Code each ad's occupation from its title against an existing occupation
taxonomy, to filter on, as titles embed well but don't group by
occupation.

### 2026-0032. A set of judged queries

**Added:** 2026-10-30. **Size:** L (5). **Split from:** 2026-0010 (does
it make search better?, added 2026-10-25; a first slice, with job titles
as queries, is in its
[record](docs/changes/2026-0010-a-first-retrieval-test.md))

Queries with the ads people judge right for them, so retrieval is
measured by more than titles. Needs people's judgements.

### 2026-0035. Compared with a managed embedding service

**Added:** 2026-10-30. **Size:** L (5). **Split from:** 2026-0010

Run the retrieval test against a managed service's embeddings too, to
see whether local models are competitive. Needs access to one.

### 2026-0037. The model run from Go

**Added:** 2026-10-30. **Size:** M (3). **Split from:** 2026-0011.

Run the chosen model with ONNX Runtime from Go, pooling (CLS or mean, as
the model expects) and normalising its output.

### 2026-0038. Go's vectors held to Python's

**Added:** 2026-10-30. **Size:** S (2). **Split from:** 2026-0011.
**Depends on:** 2026-0037

Tests that Go's vectors match Python's for the same text, within a
tolerance, as the ONNX demo's scores are held in all three languages.

### 2026-0039. Vectors ready for a search engine's dense field

**Added:** 2026-10-30. **Size:** S (2). **Split from:** 2026-0011.
**Depends on:** 2026-0037

Vectors normalised for an Elasticsearch `dense_vector` field with
`dot_product`, and quantised (`int8_hnsw`) to cut its memory.

### 2026-0046. Divide each ad once for every stage

**Added:** 2026-11-03. **Size:** M (3)

With the stages run at once, a run keeps the machine's processors busy,
about 60 s of their time in 12 s, so it's faster only for less work.
Four of the five stages divide every ad into blocks, headings and
sections again, and boilerplate and view each build the same index of
every ad. Divide each ad once, for every stage, either by a stage whose
output the others read, which the stages don't yet do, or by one
program for the stages that share the most. Found by roadmap 2026-0045.

### 2026-0049. Retrieval with boilerplate left out, on judged queries

**Added:** 2026-11-03. **Size:** M (3). **Split from:** 2026-0033.
**Depends on:** 2026-0032

Whether leaving what boilerplate's verdict takes out of the embeddings
costs retrieval, for queries a title can't answer: skills, duties,
conditions. The first retrieval test found nothing lost for job titles,
which can't see it. Waits on idea 2026-0032's judged queries.

### 2026-0065. Characters cleaning misses, and a fold it makes needless

**Added:** 2026-12-01. **Size:** S (2)

The bullet U+2981 opens 236 lines in 13 ads that aren't read as lists,
and "bold" letters from Unicode's mathematical alphabets (U+1D5F2, an
"e") in 6 ads match no rule; clean both. And `headings.Key` folds
quotes, dashes and spaces that cleaning has folded already, but in
titles and locations, which aren't cleaned: cleaning those first would
let the fold go. Tidiness, not speed: dropping it saves no measurable
time, and without that cleaning changes 6 ads.

### 2026-0068. Bold labels of terms read as fields

**Added:** 2026-12-01. **Size:** S (2)

A lone line with a bold label that's a term of the job ("**IR35
Status:** Inside", "**Start time:** …", "**Grade:** …") is a heading of
no known kind over one line, as its label isn't a known field's: some of
1,195 lone labels with a colon, and of the terms in 2026-0028's runs.
"Please note:", 185 of them, isn't one. Found by 2026-0028.

### 2026-0074. Repeats in other words found by embeddings

**Added:** 2026-12-04. **Size:** M (3)

A line an ad says twice in other words is embedded twice: "Full UK
driving licence and access to your own vehicle (essential)" and "Full UK
driving license and your own vehicle is a requirement". Exact repeats
are embedded once since roadmap 2026-0071's first round; these need a
measure of meaning. Embed an ad's lines, take pairs above a similarity
as repeats, and measure it on pairs judged by hand, as word overlap
alone takes "PhD in statistics" for "MSc in statistics": a narrow,
measured first use of a model in the chunker.

### 2026-0075. Lone lines that are headings no rule knows

**Added:** 2026-12-04. **Size:** S (2)

1,879 ads open their summary with a lone short line that isn't a place:
many are headings no phrase names ("Company Description", "Job
Introduction", "Vacancy Specification", "About Nurseplus"), others the
title in other words ("Teaching Assistant"). Add the commonest as
phrases, and leave out a lone line that names the job as the title does,
judged on a sample. Found in roadmap 2026-0071's first round.

### 2026-0076. Lines in capitals over a list read as headings

**Added:** 2026-12-04. **Size:** S (2)

A line in capitals over a list, with no other mark of a heading, is a
line of the summary, though it heads what follows: "WHY WORK WITH
TEACHERACTIVE?" over perks, "NQT SPECIAL SUPPORT". 144 such lines in
summaries, mixed with list items set in capitals ("- ADHD"), so a rule
needs judging. Found in roadmap 2026-0071's first round.

### 2026-0077. Chunking back to its speed before December

**Added:** 2026-12-08. **Size:** M (3)

Chunking every ad of the samples took 16 s on 2026-11-30 and takes 28 s
now, the same ads on the same machine, timed at each commit. Four
commits added 8 of the 12 seconds: job sentences and company list items
back from the boilerplate (+2.6 s), the employer's account of itself
and places (+2.1 s), remote and hybrid (+1.8 s), and the checks a job
requires (+1.6 s). Each adds work, so some cost is due; time each part
by the clock, then profile those four, and keep what pays, as the
2026-11-03 work did. Found while timing roadmap 2026-0040's classifier.

### 2026-0078. The lab's Python package installed into the venv

**Added:** 2026-12-08. **Size:** XS (1)

`jdclab` is found through `PYTHONPATH` and pytest's settings, which a
notebook's kernel in an editor may not have. Give `python/pyproject.toml`
a `[project]` table and a build system whose package directory is `lib`,
`pip install -e python/` into the venv, and keep `python/lib` on
`PYTHONPATH` as well, since Inline::Python doesn't read an editable
install's `.pth` file. Freeze with `--exclude-editable`, as
MAINTAINING.md says. Wanted when a notebook first imports `jdclab`.

### 2026-0082. "Contract" read as a work pattern only where it's one

**Added:** 2026-12-08. **Size:** S (2)

The facts grammar reads "contract" as a work pattern wherever it is:
"contract documentation", "a Contracts Manager", "construction contract
law", in 3,268 lines the sieve now leaves alone, which the chunker
lists in the details as a contract job. And it reads "permanent
contract" as two patterns, permanent and contract, which the cues count
as a range of contracts, an agency's (`chunk.ContractKinds`). 2026-0079's
sieve guards against both (`ofTheJob`, `ofOnePhrase`); the grammar
should read them right instead, for the chunker and the sieve alike,
judged on a sample, the details' facts compared before and after.

### 2026-0084. An employer's setting told by what it does

**Added:** 2026-12-08. **Size:** S (2)

Under an "About Us" or "About the School" heading, a line telling the
setting by what it provides ("we provide specialist education for
learners who need …"), rather than by what it is, is the employer's
own text to the sieve, boilerplate, and left out of search: 38 lines of
one wording alone. A cue for a setting told by its service, or the
classifier asked of the company heading's lines, measured on the
settings and pitches judged so far.

### 2026-0086. A smaller model for the classifier

**Added:** 2026-12-08. **Size:** M (3)

The six-kind classifier, bge-small, 12 layers, takes about 5½ of the 6
minutes `chunk` spends over every ad. A 6-layer encoder, such as
all-MiniLM-L6-v2, retrained in six kinds as bge-small was, would be
about twice as fast: kept only if the test lines score as well. To try
if 2026-0081's rules don't bring the time down enough. Measured first,
on 10,000 of the lines the sieve leaves: running the model in several
sessions at once gains at most 11%, Core ML won't run it, and 8-bit
quantization (2026-0083, dropped) runs 1.85 times faster but loses 4
points of the test lines.
