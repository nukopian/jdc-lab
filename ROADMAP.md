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
commits is 2026-0007. Last id: 2026-0076.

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

### 2026-0040. Sections the rules can't place, classified by their text

**Serves:** structure

**Added:** 2026-10-30; to Later 2026-12-01. **Size:** L (5)

A small classifier, trained on the sections the rules already place,
reads the text under a heading of no known kind, and the lines of a
list with no heading, and says which kind it is, where it's confident;
the guess still decides the rest. It has to beat the guess's 39 to 43
in 50, on text the rules couldn't place. Run from Go, it needs
2026-0036 to 2026-0038; used offline, to suggest phrases for
`headings.txt`, it needs none of them.

One way to build it: fine-tune a small encoder, such as DistilBERT, to
classify text, trained on what the rules place with confidence and on
a language model's labels for what they can't, and scored on text
judged by hand that it never trains on. Exported to ONNX and quantised
to int8, a model that size typically reads a block in a few
milliseconds on a CPU. The same model might also tell boilerplate from
an employer's own account of the role, which the verdict takes too
often (2026-0050). Its open questions are in its
[record](docs/changes/2026-0040-sections-the-rules-cant-place-classified.md).

Roadmap 2026-0053 kept a company's setting where it says what the place
is, whom it serves by age, or its size, but not where it says what the
place does ("we provide specialist education for learners who need
…"), which the same words as a pitch can't tell apart: a classifier
could, and the 80 company texts judged for 2026-0053, settings and
pitches, with 2026-0033's 54, are a first labelled set for it.

The offline use has had a first try, `python/bin/heading_suggest.py`:
on the three samples together, `BAAI/bge-small-en-v1.5` embeds 13,303
mapped headings and 9,638 unmapped ones in under a minute, and each
unmapped heading's ten nearest mapped ones vote for its kind. The vote
gives back the rules' own kind for 85% of mapped headings, and 99% of
those with nine-tenths of the vote or more, but that flatters it, as their neighbours
share the phrases the rules matched. Read by eye, 32 of 40 unmapped
headings with nine-tenths of the vote were given the kind a reader would:
missing phrases ("what do you need", "to be considered you must",
"caring and investing in you") and pay, places and hours read as
headings. The misses are names of advertisers, slogans, job titles and
codes, given a kind with as much confidence, after a mapped heading
with the same name and a phrase ("why" and the name). Its suggestions
are worth reading; applied as they stand, they'd be no better than the
guess. Next: leave out headings that are mostly a name, and let a weak
nearest neighbour say no kind. `BAAI/bge-base-en-v1.5` took three times
as long and agreed on 71% of unmapped headings, for no clear gain. A
section's text, not its heading, is still the part to classify.

Cheaper ways to place what the rules can't come first, as baselines to
beat or evidence to add (they were idea 2026-0041), each learning
from the rules' own labels, most promising first. Each taken up becomes
an item of its own, so that this one stays within L:

- **Openings mined by kind:** count the first two to four words of the
  lines in placed sections, and rank each opening by how often it
  occurs and how consistently it belongs to one kind, to suggest
  entries for `openings.txt`, as `heading_suggest.py` does for
  `headings.txt`.
- **Word counts, not embeddings:** a naive Bayes or logistic regression
  classifier on words and pairs of words (TF-IDF), in Go: the baseline
  any model has to beat.
- **Place in the ad:** sections come in a fairly fixed order, so a
  sequence model (an HMM, decoded with Viterbi) can place an unmapped
  section by the kinds around it.
- **Static embeddings:** a model distilled into a table of token
  vectors (Model2Vec's `minishlab/potion-base-8M`), embedding by lookup
  and average, without ONNX Runtime; one for the fair test (2026-0009).
- **Names found before embedding:** a capitalised run found in mapped
  headings such as "Why X" and "About X", or across an advertiser's
  ads, left out or stripped, to stop `heading_suggest.py` giving names
  a kind.
- **Taxonomy hits as evidence:** many skills in a section point to
  requirements (2026-0030), benefit words to benefits.
- **Facts as evidence:** pay in a sentence, beside holidays or a
  pension, points to benefits, and perks are among the guess's
  misses; hours and patterns point to the role. Pay alone is
  weak, as ads open with it too, so first count, in placed sections,
  which kind each fact in a sentence sits in, and how many unmapped
  sections have one. A fact that is mostly one kind's becomes evidence
  in the guess, as openings are; one that isn't is a clue for place in
  the ad.
- **A judged set of sections:** sections judged by hand, chosen where
  the ways above disagree most, to measure any of them on text the
  rules couldn't place.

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

### 2026-0036. The model's tokenizer in Go

**Added:** 2026-10-30. **Size:** L (5). **Split from:** 2026-0011
(embeddings from Go, added 2026-10-25)

Tokenize as the chosen model does, in Go, matching Python's tokenizer
token for token, so nothing in the pipeline needs a Python service.

### 2026-0037. The model run from Go

**Added:** 2026-10-30. **Size:** M (3). **Split from:** 2026-0011.
**Depends on:** 2026-0036

Run the chosen model with ONNX Runtime from Go, pooling (CLS or mean, as
the model expects) and normalising its output.

### 2026-0038. Go's vectors held to Python's

**Added:** 2026-10-30. **Size:** S (2). **Split from:** 2026-0011.
**Depends on:** 2026-0036 and 2026-0037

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
