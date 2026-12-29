# How the pipeline works

How the lab turns a job ad into its parts: which text is a heading, a
field, a section, or boilerplate. This is the working answer to the
lab's first questions: what sections ads have, how their headings vary,
how many can be recognised without AI, and how much of an ad is worth
embedding at all.

It covers each stage in order, how to run it, what it decided and why,
what it measured, and what it doesn't do yet, with an item in the
[roadmap](changes/ROADMAP.md) for each. Keep it up to date: a
change to a stage changes this document in the same commit
([MAINTAINING.md](MAINTAINING.md#before-committing)).

## The flow

```
data/ingestion/extract-DATE.xml   an export, as received
        │  cmd/xml-to-jsonl        internal/mysqlxml
        ▼
data/ingestion/ads-DATE.jsonl     a sample: one ad per line: id, title, location, html
        │
        │  internal/blocks         HTML → blocks, with cues      (cmd/blocks)
        │  internal/walls          walls → a line a sentence     (counted by cmd/blocks)
        │  internal/headings       blocks → parts, with roles    (cmd/heading-counts)
        │  internal/sections       parts → sections, by kind     (cmd/sections)
        │  internal/boilerplate    sections → boilerplate        (cmd/boilerplate)
        │  internal/view           all of it → ads to read       (cmd/view)
        ▼
data/runs/RUN/  ads.jsonl (every sample)  blocks/  headings/  sections/  boilerplate/  view/
```

Each stage is a package in `internal/`, with tests and examples beside
it, and each has a program in `cmd/` that runs it over every ad, writes
what it found to a folder, and prints a summary. The programs don't
read each other's output: each reads a sample and runs the stages before
its own, which are fast. So any folder in `data/` except `ingestion/`
can be deleted and rebuilt.

A **sample** is one export's ads, converted: a `.jsonl` file in
`data/ingestion/`, named by the export's date. `cmd/pipeline` runs
every stage on all the samples together, and keeps each **run** under a
name of its own in `data/runs/`: `latest` for where the pipeline
stands, and runs in `claude/`, such as `claude/before` and
`claude/after`, for comparing a change. A run lists the samples it read
in `samples.txt`. To check a rule on one sample alone, run a stage's
program on it by hand (below).

The ad is kept as it was received. Blocks, the first stage, **cleans**
its text for the stages after it, and for search: structure in English
words, not symbols (see [Blocks](#2-blocks-what-a-reader-sees)). After
that, every stage only adds to what the one before it found, and a
separate **key** (see [Keys](#keys)) is normalised further for
matching.

## Running it

From the lab's folder. Convert each new export into a sample, named by
its date:

```
go run ./cmd/xml-to-jsonl data/ingestion/extract-20261025.xml data/ingestion/ads-20261025.jsonl
```

Then run every stage on the samples together, as the run `latest`:

```
go run ./cmd/pipeline run latest
```

It takes about 12 s: `data/runs/latest/sections/` holds the
sections stage's tables, and `data/runs/latest/sections.txt` its
summary. A run of the same name is replaced.

It builds the stages first, so the code as it stands is what runs, and
runs them all at once, as none reads another's output, and needs about
2.5 GB of memory while boilerplate and view both run. It ends with how
each stage ran,
also kept in `data/runs/latest/timings.tsv`:

```
sample  stage               ads      wall       cpu    ads/s      peak
all     sections          28000    10.23s     9.97s     2737    204 MB
all     boilerplate       28000    11.02s    18.82s     2540   1165 MB
```

`wall` is the time on the clock, `cpu` the time on the processors (more
than `wall` when a stage uses several), and `peak` the most memory the
stage held at once (on macOS and Linux; 0 elsewhere). `compare` leaves
the timings out, as they move a little on every run: compare two runs'
`timings.tsv` by hand.

Run together, the stages share the machine's processors, so each takes
longer than alone: sections and boilerplate about half as long again,
and blocks, the shortest, twice as long. For a stage's timings to
compare from run to run, as when making it faster, run them one at a
time, in about 30 s:

```
go run ./cmd/pipeline run -serial claude/before
```

Most of a run is boilerplate's and view's, as both judge every text of
every ad, and every stage splits each ad into blocks first, so what
they share pays several times over. On 2026-11-03 they were profiled
and made faster ([record](changes/2026-0059-a-faster-pipeline.md)):
keys and cleaned text read ASCII from a table, long texts alike are
compared as sorted runs of words, and grouped once, and whether a text
is phrased as a job line is asked only of those repeated enough to be
judged. Run one at a time, a run went from 128 s to 67 s, boilerplate from 45 s to 20 s,
view from 50 s to 22 s, and blocks from 5.6 s to 3.4 s, every stage's
output the same, byte for byte. grammar v0.5.3 keeps each rule's
starts, not only the last one searched for, which the lab asked for:
run back to back, a run went from 52 s to 42 s with it, and
heading-counts from 6.9 s to 4.3 s. grammar v0.5.6, with phrase needs
and an anchored search, which the sieve's profile asked for (see
[the sieve](#the-sieve-which-places-the-lines)), took a run one stage
at a time from 43.1 s to 39.2 s, and its time on the processors from
81.5 s to 74.3 s (two runs each, interleaved, on 2026-12-12), every
stage's output the same, byte for byte:
heading-counts 20% faster, blocks 11%, sections 10%. View, which runs
the sieve with the classifier and the learned headings, barely moved,
as the classifier's share is most of its time.

Boilerplate and view then divided their ads into sections, and compared
long texts to find those alike, on one processor; roadmap 2026-0045 spreads
both across every processor
([record](changes/2026-0045-boilerplate-and-view-on-several-processors.md)),
while texts are still added to the index, and joined into groups, in
order, so the groups keep their names. Run alone, boilerplate went from
12.7 s to 7.1 s and view from 13.8 s to 8.3 s; a run took 12.1 s rather
than 15.5 s with the stages at once, and 29.4 s rather than 40.6 s one
at a time, every stage's output the same. With the stages at once, a
run now keeps the machine's processors busy, about 60 s of their time
in 12 s on four fast cores and four slower ones, so it's faster only
for less work: dividing every ad into sections, done again by four of
the five stages, is a large part of it. Doing it once for every stage
(roadmap idea 2026-0046) was dropped on 2026-12-09, as a chunk run's
time is the classifier's, not the stages'.

Each stage's program can also be run alone, on one sample, into any
folder:

```
go run ./cmd/blocks         data/ingestion/ads-20261025.jsonl data/blocks
go run ./cmd/heading-counts data/ingestion/ads-20261025.jsonl data/headings
go run ./cmd/sections       data/ingestion/ads-20261025.jsonl data/sections
go run ./cmd/boilerplate    data/ingestion/ads-20261025.jsonl data/boilerplate
go run ./cmd/view           data/ingestion/ads-20261025.jsonl data/view
```

`cmd/heading-uses` is for looking at one heading across a sample's ads,
and `cmd/shape` at one ad down every stage, from its HTML to its chunks,
when improving the stages (see [Improving it](#improving-it)).
`go install ./cmd/...` puts the programs in `bin/`, on the lab's `PATH`,
so they can be run by name. Ads whose HTML is the same as an earlier
one's are counted once by every stage after blocks.

## 1. Ingestion: the export to JSON Lines

**Package** `internal/mysqlxml`, **program** `cmd/xml-to-jsonl`.

The ads arrive as a MySQL `--xml` export: a `<row>` per ad, a `<field>`
per column. XML is awkward to work with, so it's converted once to JSON
Lines, one ad per line, with the lab's own field names (`internal/ads`
holds the `Ad` type, and reads the file for a `range` loop):

| Field | What it is |
|---|---|
| `id` | the ad's reference |
| `title` | its job title |
| `location`, `location_canonical` | where it is, as written and as a place name; `null` if missing |
| `html` | the description, as HTML |

Nothing else changes, except that XML parsing turns each CRLF into LF.
Control characters such as U+0002, which XML forbids but MySQL writes
as they are, come through unchanged: the reader stands each in for a
private use character while it parses, and refuses an export already
holding one.
Duplicates stay in: later stages leave them out of their counts.

## 2. Blocks: what a reader sees

**Package** `internal/blocks`, **program** `cmd/blocks`.

`blocks.Split` reads the HTML with Go's HTML tokenizer and returns the
blocks a reader would see, in order:

| Kind | What it is |
|---|---|
| `paragraph` | a block of text on its own: a `<p>`, a `<div>`, a heading tag, or loose text |
| `line` | one of several lines a `<br>` or a newline split a block into |
| `list` | consecutive list items, each an item of its own |

Each block has its text as a browser shows it (entities decoded, runs
of spaces made one), **cleaned** (`internal/clean`), and its **cues**:
what the markup says that the text doesn't.

Cleaning keeps what means something to search, and makes structure
English:

| What | Becomes | Example |
|---|---|---|
| A symbol that opens a line, stands for one thing, and is followed by a value of it | its English label, unless the line has one, is bold, or ends as a heading does (`:` `?` `!`) | "📍 Leeds" → "Location: Leeds", a field; also 💷 💰 Pay, ⏰ ⏱ and every clock face Hours, 📧 Email; but "💷 What We Offer" keeps no label, 📞 just goes, as it's as often decoration, and a line of pieces between bars with such a symbol among them, a strapline, takes none, for the sieve to split (roadmap 2026-0027) |
| Lines in a row that open with the same symbol, not ending with it | a list, each an item | "✅ Weekly pay" and "✅ Free parking" on lines of their own → two items |
| A list run along a line, three or more items of at most six words each, between bars or bullets, after the ad's header and not in bold | a list, each an item (roadmap 2026-0025) | "Company Van \| Fuel Card \| Paid Overtime" → three items; "Full Time \| 40 Hours Per Week", two, and "Uxbridge \| Permanent \| Full-time" atop the ad stay whole |
| A bold line of a job board's code ("INDPSAL", "#LI-KC1"), or of a statement of the right to work ("UK work authorisation required") | not bold, so no heading: text for the sieve, which places a code as the recruiter's (roadmap 2026-0042) | "#LI-KC1" → boilerplate; "HS2", capitals and figures, isn't a code |
| A bold line of three or more terms between bars | a strapline, for the sieve to split, not a heading (2026-0042) | "Permanent \| Full-time \| 37.5 hours per week" → three details |
| Six or more such items in one of the ad's last three blocks, after its header, bold or not; or a list under a heading "Keywords" or "Key Words" | a line labelled "Keywords: ", which the headings stage reads as a `keywords` field, metadata (roadmap 2026-0029) | "Installation \| Project Engineer \| LEV \| … \| Wigan \| Warrington" at an ad's end → one field, not embedded |
| A line that opens with `*`, with `-` before a space or a letter, or with `+`, `>`, `–` or `—` before a space | the same: the mark goes, and lines in a row with it are a list | "*Home based" → "Home based"; "-5 degrees" keeps its minus |
| A line that opens with an item's number or letter, before a space: "1." or "1)" (of one or two figures), "(1)", "a)", "(a)", or a small letter and a full stop | lines in a row with the same kind of mark are a list; the number or letter stays, as it's the ad's text (record 2026-0121) | "1. Survey sites" and "2. Write reports" → two items; "2026.", "1.5 days" and "A. N. Other" are no items |
| Other emoji and pictographs, and symbols used as bullets | nothing: when in doubt, a symbol goes | "✅ Long term work" → "Long term work"; "📢 Hiring now 📢" → "Hiring now" |
| Invisible and control characters, Word's bullet, the replacement character | nothing | |
| Odd spaces, such as the no-break space | a plain space | |
| Typographic quotes, dashes and ellipses, and full-width forms | plain ASCII; an em dash ` -- ` | "Mon–Fri…" → "Mon-Fri...", "rest—then" → "rest -- then" |
| Letters, accents, figures, currency signs | kept | "Café", "£30,000" |

Of the three samples' 864,828 lines, 1.1% open with a symbol; the label
symbols are about 1,150 of them.

| Cue | Example |
|---|---|
| `heading` | the text was in `<h1>` to `<h6>` |
| `bold` | all of it was in `<strong>` or `<b>` |
| `italic` | all of it was in `<em>` or `<i>`; over the three samples, 4,723 paragraphs, lines and items |
| `bold_lead` | it starts with bold text: `Salary:` in "**Salary:** £30,000" |
| `added` | the English label cleaning added: `Location: ` for "📍 Leeds" |
| `gap` | a blank line came before it: two `<br>`s with nothing between, or a blank line in text laid out by its newlines (not the space every paragraph has); over the three samples, 69,126 lines and paragraphs. Nothing reads it yet |
| `run_in` | a heading found run into a wall, split off as a line of its own: set by [Walls](#3-walls-a-sentence-to-a-line), never by blocks |

**Lists.** A list item is one piece of text, and a sublist's items join
its list. But ads run headings, fields and footers into their items,
the last item most of all, and some put paragraphs, headings and further
lists inside one, up to the whole ad. So an item ends at a `<br>`, `<p>`
or `<div>` after its text, and the text after it in the `<li>` is lines
or paragraphs of their own; so is text outside any item of its own. Each
stands where it is, and ends the list before it, so that nothing comes
out of the ad's order. An item that really is two lines (`Days<br>Nights`)
is split too: the price of finding what's run into the others.

**Tags left open.** Ads leave out end tags, so an opening tag is taken
to end what's open before it, as a browser takes it: a `<p>`, a list or
a heading tag ends a `<p>` or a heading tag still open, keeping the
heading's cue, and a `<p>` or `<br>` after an item's text ends the item
(see Lists), so a list never closed doesn't swallow the rest of the ad.
Bold opened in a paragraph ends with it, closed or not: in the samples,
each of the 5 paragraphs a `<strong>` left open ran into is a footer
after a forgotten `</strong>`, not text meant bold. Italic is read the
same way. Bold or italic around paragraphs goes on. HTML's other block-level tags, such as `<aside>`, `<center>`
and `<figure>`, end blocks too, though none is in the samples.

It decides nothing. Whether a bold or italic block is a heading is the next stage's
call, which keeps the HTML parsing apart from the judgement, so either
can change without the other.

**Newlines.** Many ads are laid out by their newlines as much as by
their tags: plain text, with no tags that lay out blocks, and ads with
tags round only part of their text, such as a footer, or with bare lines
between their tags. So a newline ends a line, and a blank line a block,
outside list items and heading tags, though a browser would show a
space. In an ad with tags, only a newline with text either side, and no
tag between, counts: one beside a tag is how the source is formatted,
often a tag to a line. And there a newline before a lower-case letter,
or after a comma, "&" or a word such as "to" that a line can't end with
("Welcome to" before a name), is a line wrapped in the source, so it
stays a space. Over the three samples, that keeps 2,480 more lines than
reading every newline in a tagged ad as a space. A **wall** of text with
no newlines at all stays one paragraph here: the next stage,
[Walls](#3-walls-a-sentence-to-a-line), splits it into sentences.

On the sample, no ad uses heading tags: headings are bold paragraphs, or
lines ending with a colon. 3 ads have a paragraph over 1,500 characters
(of the three samples' 28,000, 16).

## 3. Walls: a sentence to a line

**Package** `internal/walls`, with `internal/sentences`; counted by
`cmd/blocks`, shown by `cmd/shape -stage walls`.

Some paragraphs are too long to be one thing: a **wall** of text, over
400 characters (`walls.MinChars`), written as one block, with headings
and standard text run into it. Walls splits each into its **sentences**
(`internal/sentences`: a full stop, question mark or exclamation mark,
a space and a capital; not after an abbreviation or an initial, as "e.g.
Sage" or "J. Smith", nor before a lower-case word or a figure), each a
`line`, as a `<br>` would make it, so the stages after read a wall as
they read lines.

A **run-in heading** is a heading run into the start of a sentence. It's
split off as a line of its own, with the cue `run_in`, which headings
takes as it takes bold:

| Sign | Example |
|---|---|
| A known heading phrase (`headings.txt`) ending with ":" or "-", or followed by a capital word that opens a sentence ("The", "We", "As", "Reporting"…) | "… completion. The Role Reporting to the MD …" |
| A title of two to six words, each capitalised but small words such as "and", not opening with a word such as "As" or "At", followed by a capital "The", "A" or "An" | "Required Attributes and Experience The ideal …" |

A capital alone isn't enough: in "Privacy Shield", "The Team Leader" and
"You will have CSA accreditations" it goes on with the phrase, or the
phrase opens a sentence. And a field's label stays with its value:
"Salary: Depending on experience" is a field.

It's a stage of its own, between blocks and headings, because blocks
only records what the markup says, and headings can't read the heading
phrases sections keeps. Every program that reads headings runs it.

Over the three samples, 10,874 walls are split into 35,305 lines, 66 of
them headings run in, from "The Legal Bit:" to "Required Attributes and
Experience".

## 4. Headings: what each block is

**Package** `internal/headings`, **program** `cmd/heading-counts`.

`headings.Read` gives each block, and each list item, a **role**, and
returns them as **parts**:

| Role | How it's recognised | Example |
|---|---|---|
| `heading` | short (`MaxWords`, 10, or `MaxIntroWords`, 20, with a cue and ending in `:`), with a cue (heading tag, all bold, or all italic without a bold lead) or ending in `:` or `;`; a word that isn't a conjunction; no money, long numbers or times of day (a bare range of hours, such as 8-5, only beside a range of days); no pattern of work ("4 on 4 off", or days or nights beside a range of days), nor only facts ("Permanent \| Full-time", "Monday - Friday"), unless it ends in `:`; no contact details an export took out ("(phone number removed)"); not ending in `.` | "**Key Responsibilities**" |
| `field` | "Label: value", "Label \| value" or "Label - value", where the label is a known one | "Hours: 40 per week" |
| `repeat` | only the ad's title or location again | "**Delivery Driver**" at the top |
| `text` | everything else | |

A few rules refine this:

- **A bold lead that isn't a field** is a heading run into its text:
  "**Key Responsibilities:** You will…" is a heading, then text. A
  colon after the bold goes with the heading, not the text:
  "**NOTE**: Only candidates…" is the heading "NOTE:" over "Only
  candidates…" (283 lines no longer open with ": ").
- **The ad's title run into the rest of its line** is split off as a
  repeat, and the rest read as it would be alone, when the rest is a
  field, or a heading, the line having been one with the title too
  ("**General Foreman Responsibilities:**"), or, after a mark that ends
  the title (a dash, bar, colon, comma or opening bracket), a short
  line that isn't a sentence and doesn't open in lower case, as text
  ("Electrician (Permanent)", "Support Worker - Hull £12.93 ph"). A
  line that goes on as a sentence, or with the title made plural or
  longer ("Panel Beater / Panel Technician"), stays whole, as does a
  label cleaning added. After only a space, a heading of no known kind
  is the title made longer ("Head Chef Manager"): sections joins it
  back into one heading.
- **A field's label written as a heading,** with a short value (up to
  `MaxValueWords`, 15) on the next line, is joined into one field:
  "**Working Hours**", then "Monday to Friday".
- **A long line in bold or italic that ends with a colon** introduces
  what follows, as a heading does, so it can have up to `MaxIntroWords`
  (20) words: "**As a Mobile Mechanic, you'll get benefits that go the
  extra mile:**". Without the colon, or without the bold, italic or a
  heading tag, it's a sentence.
- **Italic is a weaker cue than bold.** Ads set notes, straplines and
  job-board codes in italic as often as headings, so a heading only
  italic set apart is marked (`italic`), and sections reads one of no
  known kind as text. An italic line with a bold lead,
  "***Directorate:** Transformation*", is read by its lead.
- **Conjunctions alone aren't headings.** "**OR**", "**and**",
  "**Either:**" or "**Plus:**" on a line of their own join what's before
  them to what's after, so the section carries on.
- **List items are never headings.** A bold item is far more often a
  point made strongly than a heading.
- **In plain text, a heading is known by how it stands.** In an ad
  whose markup marks no heading (no heading tag, no line in bold, no
  bold lead), a line set off by blank lines, past the ad's header (its
  first block of 8 words or more), short, with no mark, and not a
  sentence, is a heading if it has "&" in it, or is in title case, of
  two words or more without figures and ending on a capital: "Skills &
  Experience", "Key Responsibilities", but not "Send your CV to us
  at", whose address cleaning took away. Any other such line is marked
  `alone`, for sections to read by its words. Capitals count for
  nothing: "WHAT WE OFFER" is read by its words, as any other text, and
  "MULTIPLE SHIFTS AVAILABLE" is a line of the ad. A line one of a run of
  such lines set off alike is a list's item, a paragraph each, not a
  heading; and a paragraph a line, as HTML has it, says nothing of where
  the headings are, so only text laid out by blank lines has them. A
  line with a blank line before it and its lines straight after is a
  heading by its look alone ("&" or title case), unless the
  next line is in title case too, as a list's items often are. And
  after a line ending in a colon, nothing is a heading by how it stands
  until a sentence, or a list, ends the list the colon introduced:
  "…our rewards package including:", then its items, however they
  stand. Any other short line there that isn't a sentence is marked
  `plain`, for sections to read as a heading if it's wholly of
  headings' phrases (record 2026-0121, at the maintainer's word).
- **Field labels are a list** (`fieldLabels`), so that a labelled bullet
  such as "Financial reporting: Oversee the accounts" isn't taken for
  data.

Each rule errs towards text: a heading missed is only counted as text,
but text taken for a heading would start a section that isn't there.

`cmd/heading-counts` writes `headings.tsv` and `fields.tsv`, how many ads
use each heading and field label, by key, with its commonest spelling.

### Keys

`headings.Key` is the form of text used for matching and counting: lower
case; typographic quotes and odd spaces folded to plain ones; dashes,
typographic or not, and punctuation other than `' & /` made a space;
bullets, emoji and invisible characters dropped. It folds what cleaning
does as well, as titles and locations reach it uncleaned. "What You’ll Be Doing:" and "what you'll be doing"
have the same key. The table of characters it folds includes those these
ads use, such as Word's bullet and the emoji variation selector.

## 5. Sections: what each heading starts

**Package** `internal/sections`, **program** `cmd/sections`.

`sections.Divide` divides an ad's parts into **sections**. What comes
before the first heading is the summary, and each heading starts a
section of its **kind**:

| Kind | Holds | Example headings |
|---|---|---|
| `summary` | the ad's opening, and introductions | "Overview", "The opportunity" |
| `role` | what the job is | "About the role", "Job description" |
| `responsibilities` | what the job involves | "What you'll be doing", "Main duties" |
| `requirements` | what the job needs | "About you", "Essential criteria" |
| `desirable` | what would help | "Desirable", "Nice to have" |
| `benefits` | what the job offers | "Why join us?", "What's on offer" |
| `company` | who the employer is | "About us", "About the company" |
| `apply` | how to apply | "How to apply", "Interested?" |
| `legal` | notices | "Equal opportunities", "Safeguarding" |
| `details` | the job's terms | "Job details", "Working Hours" |
| `unmapped` | under a heading of no known kind | anything not yet recognised |

What each kind is, for a line rather than a heading, and how a hard
line is placed, is in [KINDS.md](KINDS.md), for labelling and judging
lines alike.

A heading of no known kind that the ad's title ran into is the ad's
**subtitle**, "Oldham" of "Head Chef - Oldham": text in the section
it's in, and not counted as a heading by `cmd/sections` (the headings
stage, which knows no kinds, still counts it). Before, the whole line
was an unmapped heading, and everything under it, sometimes the whole
ad, was unmapped too. A label after the title, ending in a colon
("You:") or over a list, is a heading still.

**Sentences with bold openings.** A line whose bold opening, of no
known kind, runs on into its sentence, in lower case or after a comma or
semicolon ("**[Agency]** are working with …"), is one line of
text where it is, not a heading over the rest (`sentences`); an opening
going on with a capital ("**Ready to join us?** Apply online") or a
bracket, or of a known kind ("**Apply now** with your CV"), is a heading
still. Over the samples, 733 lines in 694 ads; of 40 judged, 40 are
right ([record](changes/2026-0067-a-sentence-whose-opening-words-are-bold.md)).
One that joins a details section is embedded as the details' sentences
are (see Sentences in details, below).

**Lines with bold labels.** A run of two or more lines that each open
with a short bold label, split off as a heading (`lead` in the parts),
with the same mark after each label, a colon, a dash or a bar, and most
labels of no known kind, straight after a heading with nothing under it
(not a code, "#LI-…", or a field in bold) or a line ending in a colon, is
a list under it: its lines are items, label and all ("Early: 06:00 -
14:00"), not each a heading of its own over one line. A bold line of no
known kind amid such a run is one of its lines. Over the samples, 80 runs,
346 lines in 70 ads; of 37 judged, 35 are right, the 2 wrong after a
sentence ending in a colon, which is text, so the list joins the section
before it ([record](changes/2026-0028-bold-labels-on-benefit-lines.md)).
A lone label is a heading still; the sieve reads most such terms as
fields, and the 76 left in the chunks (2026-12-10) weren't worth a rule
(idea 2026-0068, dropped).

A heading only italic set apart (see [Headings](#4-headings-what-each-block-is)),
of no known kind and over no list, is text too, and not counted as a
heading: "Hybrid/Flexible working options available", a strapline, a
code. Over the three samples, italic gained 131 heading uses of a known
kind ("Desirable:", "What's on Offer", "Week 1 - Nights") and 18 of no
known kind, each over a list ("Cost Analysis and Commercial Support");
116 more, of no known kind, are read as text.

**The phrases are data.**
[`internal/sections/headings.txt`](../internal/sections/headings.txt)
holds synonym rules, in the format Elasticsearch and Solr use: each the
kind first, then the phrases that mean it.

```
benefits, benefit, perk, offer, offering, what's on offer, on offer,
	what we offer, in return, what's in it for you, ...
```

A `grammar` word list (github.com/nukopian/grammar) finds the phrases
anywhere in a heading's key, as whole words, in any case, and in the
plural ("duty" finds "Main Duties"). So adding a synonym means adding a
phrase to the file, not changing code.

**A kind's name is a phrase too,** as "benefits" is in the rule above,
unless its rule is written the other way round, phrases first and
`=> kind` at the end:

```
equal opportunity, equal opportunities, diversity, ...,
	legal information, the legal bit => legal
```

Legal's rule is, because "legal" in a heading more often names a job's
field than a notice: "The successful Legal Secretary will have:" isn't
one; and so is role's, as "role" is in headings of every kind ("Role
Requirements", "Benefits of the role"). `internal/sections` asks grammar to read `=>` so, with its
`MapOnly` option: by default, as in Elasticsearch, the name would be a
phrase too.

**"Why" first.** A heading starting "why" is benefits, whatever phrases
are in it: it's a pitch to the reader, as in "Why join us?", and also
"Why you'll love this role" or "Why should you apply?", whose phrases
would otherwise make them responsibilities or apply.

**Choosing between kinds.** Where a heading has phrases of two kinds, the
kind whose rule comes first in the file wins. The file's order is the
ranking: desirable, benefits, legal, requirements, responsibilities,
company, apply, details, role, summary. So "Desirable skills" is desirable, not
requirements, and "What our client offers" benefits, not company. One
exception: a heading wholly of requirements' and benefits' phrases,
joined by "&", "and" or a comma, takes its first phrase's kind, as its
author listed what it heads, most important first. "Experience,
Training and Qualifications" is requirements, where "training" alone
is a benefit; 85 headings in 84 ads moved so, all rightly. The first
phrase choosing whatever the kinds was tried too, and put about 400
"Pay & Benefits" headings in details, so it's only these two kinds.

**Phrases that overlap all count.** In "To succeed in this role, you will
need:", both "in this role you will" (responsibilities) and "you will
need" (requirements) are found, so requirements wins; read only left to
right, the first would have hidden the second. A phrase wholly inside a
longer one doesn't count: "Company Profile" is company, though
"profile" alone is requirements. grammar's `Outermost` option finds
them so.

**With no phrase**, a heading starting "about" is company ("About" and a
company's name), and one that's a field's label is details. Any other
starts an `unmapped` section: so the text under it counts as unmapped,
rather than hiding in the section before, and unmapped's share of the
text measures what's left to map.

**A plain line** with no cue starts a section if it's exactly a
kind's phrase, as `<p>Responsibilities</p>` is, "&" read as "and"
("Skills & Experience", record 2026-0121); or, in an ad with no markup
to mark a heading, if it's short (up to `MaxListWords`) and wholly of
headings' phrases, its other words only joiners ("and", "&", "or",
"of", "the", "your", "our"), however it stands: "Desirable Skills", but
not "Excellent communication skills"; or if it's short (up to
`MaxListWords`, 6 words), not a sentence, has a kind's phrase in it, and
a list follows it, or it's a line of plain text set off on its own
(`alone`, above): a sub-heading such as "Highly Desirable" or
"Essential Experience & Qualifications" among the requirements, or "Key
Skills". "Our responsibilities to you" with no list after it stays text.
The rule took 4,111 more lines as headings on the three samples; of a
sample of 30 of the rarer ones, one was wrong ("Duties required",
requirements by "required", over "duty").

`cmd/sections` writes each ad's sections to `ads.jsonl` (a section
started by a plain line is marked `by_name`), and three tables
to work from: `unmapped.tsv` (headings of no known kind, with the text
under each), `disagree.tsv` (headings whose phrases point to two kinds,
and the kind that won), and `named.tsv` (plain lines taken by name).
[Improving it](#improving-it) has how to use them.

## 6. Boilerplate: what ads repeat whatever the job

**Package** `internal/boilerplate`, **program** `cmd/boilerplate`.

Boilerplate is text about the advertiser, not the job: its description of
itself, its standard benefits, its notices. The ads don't say who placed
them, so it's found by **repetition**: a text of `MinWords` (8) words or
more, by its key, in ads for different jobs.

**Not always word for word.** Standard text often has the ad's own
title or place written in ("we're recruiting a Chef in Leeds"), or a
few words changed, such as a school's or an agency's name. So a text is
known by up to three keys, and counts as repeated, or boilerplate, if
any of them does:

- its own key;
- its key with the ad's title and places, where they stand as whole
  words, as placeholders, so "a Chef in Leeds" and "a Nurse in York"
  key alike;
- for a text of `LongWords` (20) words or more, its group of **texts
  alike**: long texts that share at least `Overlap` (60%) of their runs
  of five words, a group taking in any text alike to one of its own.

Short lines are matched only by the first two: phrased alike, as
"assist with goods in and goods out" and "assisting with goods in and
goods out processes" are, they're more often about the job than
standard text.

**Different jobs, not different ads.** An advertiser posting one job in
ten towns repeats every block of it, and none of that is boilerplate. So
what counts is how many **groups of similar titles** a text appears
under. Two titles are one group if one's words are all in the other, or
they share at least half their words: "Support Worker" and "Residential
Support Worker" are one group; "Crane Operator" and "Forklift Driver" are
two. A text under `MinGroups` (2) groups or more is **repeated**.

**Boilerplate or template.** Related jobs from one advertiser also share
lines that describe the job, such as "Excellent ICT skills", which are
worth keeping. So a repeated text is:

- a **template** for the job if it's found at least as often in the
  sections that describe the job (role, responsibilities, requirements,
  desirable) as outside them;
- **boilerplate** if it's found more often outside them; or if it's found
  mostly in the run of repeated texts that ends its ads, and talks as a
  footer does, whatever its section; or if it's under `Widespread` (5)
  groups or more;

but never by the first two if it's phrased as a job's requirement or
duty is, by its opening in `openings.txt` ("Ability to", "Experience
of", "Liaise with"), nor by the last if it's phrased so and found
mostly in the sections that describe the job. A job line under a
heading of no known kind, or in a summary, is found mostly outside them,
but is still about the job.

The verdict belongs to the text, over every ad it's in, so a heading
misfiled in one ad doesn't change it. Footers, an agency's notices or an
equal opportunities statement, often come after an ad's last heading,
so they land under its requirements and look like templates: where they
stand gives them away. The **ending run** of an ad is its texts from the
last back to the first that isn't repeated, passing over those too
short to count (`Ends`). A footer **talks as one** with a word of
applying, getting in touch, the agency or its notices (`FooterLine`):
an advertiser's list of requirements can run to the end of its ads too,
but seldom has any. "We", "our" and "us" don't count: an employer's own
account of the role, repeated across its ads under titles in different
groups, uses them as freely as its footer does ("you'll support each of
our residents", "to join us you'll need"). And "Ability to work
independently and as part of a team", in ads for 176 groups of titles,
is a job line still: it says little of any one job, but it is about the
job.

**A setting.** An employer's account of the kind of place a job is in,
a special school or a care home, is repeated across its ads like
standard text, and found in its company sections, but a job seeker
searches for it. So a text found mostly in company sections that
describes the place is never boilerplate (`SettingLine`): it says what
the place is ("is a specialist independent school", "is a luxurious
care home"), whom it serves by age ("for pupils aged 7 to 19"), or its
size ("28-bed residential care home", "2-form entry"), and has none of
an agency's or of applying's words ("one of the UK's leading education
recruitment agencies", "safeguarding", "candidates"). A home is one
people are looked after in, not "a home improvement company" or
"working from home". A school's or care home's
pitch uses the same nouns, "our therapeutic, supportive and inclusive
approach enables every pupil …", and stays boilerplate: a first rule
that took any text naming a setting kept as many pitches as settings,
22 of 40 judged right
([record](changes/2026-0053-the-setting-kept-from-the-companys-text.md)).
This one keeps 85 texts, 36,600 characters in embedded sections, and
36 of 40 judged are a setting or mixed; company text found as
boilerplate goes from 50% to 48%. A setting told by what a place does,
"we provide specialist education for learners who need …", isn't
found, and is left to a model (roadmap 2026-0040).

**Walls.** A wall's sentences are judged one by one, and the wall whole,
as it was before it was split: a wall judged boilerplate, by the same
rules, makes each of its sentences boilerplate too, however short, or
changed a little from ad to ad. "Acme is a disability-confident
employer." is too short to count on its own, but not in Acme's footer.
A sentence repeated enough to be judged on its own keeps its own
verdict, whatever its wall's.
A wall repeated whole in the sections that describe the job, as an
employer's own duties are, stays a template for the job, and its
sentences with it.

`cmd/boilerplate` writes `repeated.tsv`: every repeated text, and every
sentence of a wall judged boilerplate, with its groups (by the key that
finds the most), ads, characters, the kinds of section it's in, and its
verdict.

**Checking the verdict.** `cmd/boilerplate-check` lists every text found
as boilerplate in `check.tsv`, with the rule that decided (`Why`: found
mostly elsewhere, a footer, widespread, or a wall's verdict, and the key
that found it), its characters in all and in the sections whose text is
embedded, and three flags: it holds a fact, it's phrased as a job line,
or it's mostly in the sections that describe the job:

```
go run ./cmd/boilerplate-check data/runs/latest/ads.jsonl data/runs/latest/boilerplate-check
```

What the verdict takes out of search is its text in the sections that
are embedded: the summary, the company's, and those that describe the
job; benefits, apply and legal are left out whatever their text. Of
boilerplate's 11.2 million characters, 4.5 million are there. On
2026-11-03 a sample of 450 texts was judged
([record](changes/2026-0033-boilerplates-verdict-checked.md)):
about a third of that text, 35% (±8), isn't boilerplate alone, and a
quarter is about the job, about 2% of all the ads' text. What's taken
is a large employer's own description of the role, repeated across its
ads under different titles ("As a Bank Care Assistant, you could be
doing anything from …"); the setting, a school group's or a care
provider's account of what it does; requirements and checks written
into an agency's notices; and facts. The flags don't single it out: the
texts flagged and not are about as often misfiled.

Roadmap 2026-0050 keeps the first of those
([record](changes/2026-0050-an-employers-own-account-of-the-role.md)):
"we", "our" and "us" no longer make a footer, and a job line found
mostly outside the sections that describe the job is no longer
boilerplate. 466 texts leave boilerplate, 233,000 characters, 180,000
of them in embedded sections, 4% of what the verdict took out of
search. Of the judged sample's texts that leave, 27 are about the job
and 5 boilerplate; of 40 others, drawn at random, 33 are about the job
or mixed. Job lines leave cleanly (22 of 23); footers less so (11 of
17), as some an employer's account of itself, in "we" and "our", leave
with them.

## 7. View: ads to read

**Package** `internal/view`, **program** `cmd/view`.

The figures say how much moved, not what a change did to real ads, and
reading ads is how most faults are found. So each run also writes
`view/ads.md`: 20 of the run's ads in their chunked form, in
Markdown, to read in an editor's preview or as text, exactly as `chunk`
makes them (see [Chunking an ad](#chunking-an-ad)): each chunk with its
kind, heading, use, size and what placed it, its lines, a list's items
as a list, and the boilerplate gathered at the end.

The ads are chosen by a fixed hash of their IDs, and written in its
order, so a diff of two runs' views shows what a change did, ad by ad.
Sixteen are always the first by the hash; up to four more are chosen on
purpose, as a random draw mostly shows the easy cases: an ad with no
heading, one with an unmapped section, one over half boilerplate, and
one with text in no section or out of order (below), each where none of
the others shown is one already. A change to the pipeline can change
those four, but never the sixteen, nor any ad's place among them.

It also checks every ad of the run, comparing the letters and digits
of what its HTML shows with those of its sections. Text in no section
should never happen, nor should text out of the ad's order, and neither
does on the three samples. The view shows where, for each ad it has,
and the summary counts both over the run.

## Chunking an ad

**Package** `internal/chunk`, **program** `cmd/chunk`.

Everything above, for one ad, as an embedding job would take it: its
sections as chunks, each with its kind and heading, its text (a
list's items as "- " entries), what to do with it, about how many tokens it is (four
for every three words), and what placed it there.

```
go run ./cmd/chunk <ad id>
go run ./cmd/chunk -json <ad id>
go run ./cmd/chunk -yaml <ad id>
go run ./cmd/chunk -title "Driver" ad.html
go run ./cmd/chunk -pages data/pages/ads.tsv
```

The text is to read at a glance, JSON (`-json`, a line an ad) is for
programs, and YAML (`-yaml`, a document an ad) is for people who want
the structure too: each chunk's text is a block of its lines.

The JSON also gives the ad as a **normalised job description**,
`normalised`: its title, then its summary, role, responsibilities,
requirements (the desirable among them) and benefits, those it has, in
that order, whatever order the ad wrote them in, each part its chunk's
kind, heading and text. It's the job description the lab means each ad
to become, to read whole; its details and boilerplate aren't in it
(roadmap 2026-0073), but for the lines of pay, the details' and the
benefits' own, which open its benefits, once each, as what the job
offers (roadmap 2026-0087, 2026-0088). The text and YAML leave it out,
as it repeats the chunks.

Given many ads, `chunk` and `shape` find them all in one reading of the
run's ads, so a few thousand cost little more than one: 500 ads spread
through the samples took 111 s when each was looked for on its own, and
take 3 s. Chunking every ad of the samples by the chunker, the sieve's
forerunner, all 29,239 on 2026-12-04, took about 28 s, about 1,050 ads a second. It took 17 s on 2026-11-03 (26 s
before), once roadmap 2026-0043 read facts only in lines that can hold
them, grammar v0.4.3 and v0.5.2 matched them faster, with fewer
allocations (see [Facts](#facts)), and keys and cleaned text were made
faster. The facts and boilerplate rules added from 2026-12-01 to
2026-12-04 took it to 28 s, timed at each commit on the same ads.
Winning that back was dropped on 2026-12-09, as the sieve had taken the
chunker's place, and the classifier takes most of its time:
378 s over every ad on 2026-12-09 with bge-small. A model half as deep,
MiniLM-L6, ran in 215 s, and took its place on 2026-12-10 (roadmap
2026-0086, [record](changes/2026-0086-a-smaller-classifier.md)): it
places 4 points fewer of the test lines, but where the two differ on
whether a line is embedded, a blind sample judged them about as often
right:

```
xargs go run ./cmd/chunk -json < ids.txt > chunks.jsonl
```

`xargs` runs it once for each batch of a few thousand IDs, so the run's
ads are read once a batch: still a few seconds in all.

### How the chunker placed lines, until 2026-0111

The rest of this section is how the chunker, the sieve's forerunner,
placed an ad's lines, kept as the account of what was measured with
it; it was retired by roadmap 2026-0111
([record](changes/2026-0111-the-chunker-retired.md)). The sieve, which
places them now, is in [The sieve, which places the
lines](#the-sieve-which-places-the-lines). Much carries over: the title
a chunk of its own, one chunk of each kind, a heading that only names
its kind left out, what's embedded and what's metadata, and the
normalised description. The unmapped sections' guess and the run's
`repeated.tsv` as the boilerplate's verdict don't: the sieve leaves a
line no step places to the classifier, and judges each ad on its own.

The ad's **title**, its title field, is a chunk of its own, first and
embedded: titles embed well alone, and kept apart they don't dilute the
summary. A title the ad writes again, as a "Job Title:" field, leaves
the embedded chunks, so as not to be embedded twice, and is listed in
the details, as every field is; so does a title written again as the
first line embedded ("Welder" over the summary), in 9,022 ads before
roadmap 2026-0071's first round. A section
left with no text, all of it taken out so, isn't a chunk. An ad's chunks of each kind are one chunk, where the first
of them stands: two summaries are one, the ad's own details and those
gathered from its other sections are one, and the desirable join the
requirements. Each section's heading is a line over its own lines,
"Desirable" over desirable lines with none, so that "Essential" and
"Desirable" are the requirements' sub-lists; but a heading that only
names its kind, wholly a phrase of `headings.txt` ("Requirements", "The
Role", "Key Responsibilities"), isn't in its chunk's text, as the
chunk's kind says it, and stays the chunk's heading: about 45,000 lines,
155,000 tokens, left the embeddings so, in the first round; what placed each is said
in turn, and each fact is listed once. The summary, role, responsibilities, requirements,
desirable and benefits chunks are embedded; details are metadata, with
their fields. The benefits are embedded since roadmap 2026-0072, as
what a job offers is part of what a search finds, and of the normalised
job description; their lines of facts go to the details, as an embedded
chunk's do, but they aren't asked whether they're boilerplate, as a
job's perks are its own however often its employer repeats them (asked,
they'd lose 32,573 lines in 8,170 ads). Among them, a field is a term
of the job, not a perk, so leaves the text for the details; the
section's heading only labels them, so isn't in the text; and an
agency's notice ("acting as an employment business") or a call to
apply within a line goes to the boilerplate. A field whose label names the
job's title ("Position: Permanent") leaves an embedded chunk with its
facts listed still. Applying and legal text, under its heading or by
its opening, is boilerplate, whatever it says, as far as search is
concerned: its lines go to the boilerplate chunk, each with its kind,
"apply:" or "legal:", and a field among them to the details (from
2026-12-04, when 7,215 apply chunks and 1,875 legal ones became 4.6
points of the boilerplate chunk's share of tokens). So is the
employer's account of itself, from 2026-12-04, the maintainer's choice
in roadmap 2026-0071's first round: a company section's lines go to the
boilerplate chunk, marked "company:", but for its setting (a school for
pupils aged 3 to 11, a home for 40 residents), which is about the job
and goes with the summary (roadmap 2026-0053); and so does prose under a
"Why …" heading of the benefits that speaks as the employer ("At Acme,
we are committed to …"), but for a perk said so. 15,059 company lines
and 3,525 lines of such prose, in 5,419 ads, left the embeddings so;
but a company section's list items stay, where their wording places
them or with the summary, and a sentence that says what the job is
("We are now looking for a … Care Coordinator to join our Hastings
team", naming a word of the title) stays with the summary, as it does
though an agency repeats it: 3,997 lines came back so. A referral
scheme, wherever it is, is boilerplate, and its reward no pay; and a
list of short items opening the ad, before its first sentence, is its
terms, in the details, a place as its location. So is a short line
there, before the first sentence, alone or in a shorter list, that
names places ("Derby or Glasgow"), as the location, or states a term
the facts read ("Typical Shifts are 7.30am-2.30pm", "Harrow -
Full-Time - October Start"), unless it's a work pattern in a line of
the title's words ("Part-Time Flatbed Driver"), which says what the job
is: 909 lines in 823 ads, from roadmap 2026-0040's test set.
A lone place's name atop the summary, or a heading that's only one
("Warrington" in bold over the ad's opening), is the job's location, a
field of the details, places being those the run's ads give as their
locations (`chunk.UsePlaces`), but not a work pattern given so
("Hybrid"): 473 ads. And a line that repeats one before it in the ad,
or its title, is embedded once, 4,018 lines in 2,108 ads, though
"Essential" and "Desirable" may stand twice, over sub-lists. Text
found as boilerplate leaves the
embedded chunks for a **boilerplate** chunk of its own, at the end,
left out, each line with the section it came from: this is where to
see what the verdict takes, and whether it's right. Other chunks keep theirs, so an
advertiser's standard perks are still a list of benefits.

An **unmapped** section, under a heading of no known kind, is placed by
a **guess**, from what's already known about its text, and its chunk
says what placed it. The evidence is weighed in this order, the first
that holds placing it:

| Evidence | Placed as | Example |
|---|---|---|
| At least half its lines open as one kind's do (`openings.txt`), and fewer than half are boilerplate | that kind | "guessed requirements: 3 of its 6 lines open as requirements do" |
| At least half its lines are boilerplate | left out | an agency's standard footer |
| Its heading speaks for the advertiser: "we", "our", "us", or it opens "who are" or "join" | left out | "Who are Acme?" |
| It comes after the ad's apply or legal text | left out | |
| It has no lines of text, only fields or facts | left out (its fields and facts are details) | |
| A heading ending in a colon, over a line or two of at most 15 words | details | "IR35 Status:" over "Inside IR35" |
| Nothing else | the summary | a job title used as a heading, over the job's pitch |

Text left out goes to the boilerplate chunk, under its heading, with
why (`unmapped "Agency:" (after applying): …`); its fields become a
details chunk. The summary as the default is a choice: read by eye,
most unmapped text is about the job (its pitch, duties and
requirements in words `openings.txt` hasn't), and four samples of 50
guesses put 39 to 43 of each where a reader would; the misses are
mostly the employer's culture, perks and notices, under headings no
rule covers, now embedded. Each ad totals its tokens, its embedded
tokens and its unclassified ones (the unmapped text left out), so the
last shows what's left to map. The
chunks come in a fixed order: summary, role, responsibilities and
requirements first, then the rest in the ad's order, the chunks of
lines placed by their wording and of lines of facts after its own, and
the boilerplate last. Boilerplate is what the run's
`boilerplate/repeated.tsv` says, so a run comes first (`-run` chooses
which, `data/runs/latest` by default). That's quicker than reading
every ad again, but the table has only texts as written, so `chunk`
misses boilerplate the stage finds with the ad's own title or place
taken out, or as a near-copy; the view, which reads every ad, finds
those too, and so can gather more. What placed a chunk is the
heading and the phrase in it that won, with any phrases of other kinds
it outranked, or the rule (`it starts "why"`), or that nothing came
before it, so a wrong kind points at the line of `headings.txt` to
change.

### Lines placed by their wording

**Package** `internal/wording`.

A line no heading placed can say by its opening what it is: "Experience
of…" or "Must have…" is a requirement, "Conduct site surveys…" or
"Responsible for…" a responsibility, "Free parking" or "33 days
holiday" a benefit. The openings are data, in
`internal/wording/openings.txt`, in the rule format `headings.txt`
uses, read by a grammar: a word list found only at a line's start, the
longest opening winning, so "you'll have" is a requirement and "you'll
have the opportunity" a benefit. The sieve applies them to a summary's
lines and a role's list items, a role's own prose staying, saying which
openings placed each. When the chunker applied them the same way, on
the three samples, 8,524 lines moved, in 13% of ads; of 40 checked by
eye, one was wrong. Lines
about applying ("If you're interested…", "Click apply") and notices
("Your data…", "By applying…") have openings too: they move such lines
out of the summary, and out of the benefits, where nothing else would
place them, 1,713 lines in the first round of roadmap 2026-0071; but
they don't count in the guess, as "Apply now" can close a section about
the candidate.

### Facts

**Package** `internal/facts`, its grammars in `internal/grammars`.

The facts ads state in lines of their own are read by grammars, with
[grammar](https://github.com/nukopian/grammar), one for each kind, each
in Raku's grammar syntax, so a rule reads much as the text it matches.
Headings use the same grammars to keep facts out (see the heading role
above), so that a line is a time, or a rota, by one set of rules:

| Fact | Reads | Values |
|---|---|---|
| pay | "£45k - £55,000 per annum", "£12.71ph", "50,000pa"; a bare figure after a pay label, "Pay Rate - 13.10" | `min`, `max`, `currency`, `period`, and `basis` and `uncapped` (below) |
| hours | "40hrs pw", "37.5 hours per week", "12 hours per day", "40 hours", "40 hour week", "a 37.5-hour working week" | `per_week`, `per_day`, or `hours` with no period |
| pattern | "Full-time", "Permanent", "Temp to perm", from a word list of canonical values; remote and hybrid are read apart (below) | `value`, and `remote` |
| schedule | "Monday to Friday, 8am - 5pm", "Mon-Fri 07:00-15:30", "M-F 8-4", "4 on 4 off", "a four-day week" | `days`, `times`, `rota`, `days_a_week` |
| location | a UK postcode, "NE8 1AQ" | `postcode` |
| check | "Enhanced DBS required", "right to work in the UK", "two references", "SC clearance", "must be over 18"; read apart (below) | `check`, and `level`, `min` or `offered` |

A figure is pay only with a currency sign or a period ("5 years" isn't),
and not before "bonus", with at most a word between ("£250 referral
bonus" isn't); hours are no more than their period holds, 24 a day, 168
a week, or, with no period, 80, a long week's, so "272 hours" of leave,
"2026 Hours" after a date and "0600hrs" aren't hours, nor is "24 hours"
inside "224 hours"; "Contract" as a field's label ("Contract type: Temp to
Perm", "Contract: Permanent") is no work pattern, though other patterns
before a colon are ("Part-Time: 25 hours per week"), nor is "temporary"
before a thing ("temporary fencing", "temporary works", "temporary
fixes"), which was read in 797 ads;
and in a range, "£25-28k", the top figure's k is the bottom's too; a
bare "h" is hours only with a period after it ("24h support" isn't); a
bare range of hours is a time only after a range of days; and a time
starts at a figure that isn't inside another, so "Friday7:00am" is a
time, but "745am" none, rather than "45am". The sieve
takes a **line of facts** out of an embedded chunk, or an unmapped
section, into a details chunk of its own, with each fact and its
values: a line with a postcode in it, of at most 30 words; or one that
starts with a fact, in its first three words, of at most 25 words, not
a sentence or a question, and, if its only facts are work patterns,
which sentences use too, nothing else, or at most two other words set
apart by "|", "," or "/": "Leeds | Permanent" is a line of facts,
"Contract administration" isn't. A details chunk keeps its lines, and
gains the facts read from them. A known field label followed by " - "
is a field, as one followed by a colon is.

**Checks only code can make** are in the grammars too, as code
assertions: `<?{ pay($/) }>` in Pay calls a Go function that says
whether the figure so far has a currency or a period, and
`<!{ implausible($/) }>` in Hours one that compares the hours with
their period. So each rule is written once, beside the rest of what
makes a fact, and a match that breaks it is never made, rather than
made and thrown away; headings, which keep facts out, use the same
grammars and so the same checks.

**Why a fact wasn't found.** When a test of `facts.Find` expects a fact
and gets none, it says why, for each kind missing: that
`grammars.MayHold` skipped the line; or where the kind's grammar gave
up, from grammar's `FindErr`, as `expected <day>, found "5pm"` for
"Monday to 5pm"; or that the grammar matched and `Find` turned the
match down. For a figure with no currency or period, which Pay's `pay`
assertion turns down, that's where Pay got furthest: after the figure,
expecting a period.

**Fields and facts in details too.** A field, or a fact in a line of
prose, is metadata wherever it's written, but also part of what its
section says: a working pattern in the role, salary in the benefits. So
it stays in its section's chunk, and the details chunk of lines of
facts lists it as well, without its text, so no token counts twice:
every field, with its label and value, and every fact read in a
section's lines. Not those in the company, apply and legal sections,
though: there "temporary, contract and permanent roles" are an
agency's, and "within 48 hours" a reply's. Each fact is listed once, by
its kind and values: an ad states "Full Time" and "full-time", or its
pay in a field and in prose, and the values are the same; one the ad's
own details section lists already isn't listed again. The pages and the view show
each chunk's fields, and the pages its facts.

**Sentences in details.** A details section's lines are metadata, but
not its sentences: a line of at least 8 words that isn't a line of facts
(`prose`) is asked whether it's boilerplate, then placed by its wording,
as a summary's lines are ("You will be responsible for …" to the
responsibilities), or else joins the summary, and is embedded; its facts
are listed in the details still. Over the samples, 8,728 lines in 3,050
ads; of 40 judged, 31 are right, mostly requirements with the summary or
an agency's text that isn't repeated; of 20 left as details, 20
([record](changes/2026-0070-prose-under-a-details-heading.md)).

**Facts in boilerplate.** Text found as boilerplate leaves the
embedded chunks, but standard text can still state the job's terms: an
agency's paragraph ends "This advert is for a temporary position", a
care group's lists the shifts. So the facts of a sentence found as
boilerplate, in a section about the job, are listed in the details
where they're likely the job's, by their kind, sentence by sentence
(`boilerplateFacts`): a schedule always; pay, unless the sentence
speaks of referring or recommending someone, or of turnover or
revenue; a work pattern, unless the sentence is an agency's notice
("acts as an employment agency for permanent recruitment …") or names
two kinds of contract or more ("temporary, contract and permanent
roles"), and never permanent where that's only offered ("the option to
make this role permanent may become available"); hours and places never, which there are mostly "24 hours a
day", "within 48 hours" or a registered address. The rule comes from
roadmap 2026-0033's judged sample, where "this role" or "this position"
found 6 of 45 such facts
([record](changes/2026-0052-facts-of-this-job-read-in-boilerplate.md)).
Over the latest run, 1,409 ads gain 2,226 facts, 867 work patterns, 687
schedules and 672 pay; 687 ads gain a kind of fact they had none of.
Of 40 sentences that gain one, drawn at random and judged, 33 state a
fact of the job; the rest are mostly an agency describing itself
("a temporary staffing agency") or a pattern's word used otherwise
("full-time students"). Judged by sentence, the sample hid how often
one of the wrong ones is repeated: the option to become permanent is
one agency's sentence in 506 ads, and `offered`, added on 2026-12-01,
takes a wrong "permanent" from 130 ads whose other text doesn't state
it, leaving none of them without a work pattern.

**Checks.** The checks an ad says its job requires are read too, as
facts of kind `check`: DBS (and PVG and AccessNI), with its level where
it's given, barred list, right to work, references, security clearance,
with its level, minimum age, overseas police check and drug test, and
that sponsorship isn't offered. They're read apart from the other facts
(`facts.Checks`, by the grammar `Check`), as "Enhanced DBS required"
would otherwise be a line of facts, and leave the requirements; so they
only add to the details. And they're read from all of an ad's text but
its headings, boilerplate, legal and applying too: in 2,849 of the 6,350
ads that have one, no check's words are in the embedded text.

A check counts as required unless its sentence says otherwise: that it's
the job's own work ("carry out right to work checks"), a benefit and no
more ("free DBS check"), knowledge, desirable, not required, or only
perhaps ("may involve", "depending on the role"); an "if applicable"
turns down the check beside it alone. A DBS check with no level gives
way to one with a level. Of 27,094 distinct ads, 23% have a check: DBS
14%, right to work 8%, references 4%, no sponsorship 3%, security
clearance 2%, the rest under 1% each. Of 40 ads drawn at random, not
tuned on, 38 have every check right, and the 20 commonest sentences are
all right; of 20 that name a check and have none read, 18 rightly, 9 of
them one agency's notices
([record](changes/2026-0062-the-checks-a-job-requires.md)). Reading them
adds about 8% to chunking's time. The sieve didn't list them from
2026-12-08, when it became the default, until roadmap 2026-0119
([record](changes/2026-0119-the-ads-own-facts-back-in-the-sieve.md))
brought back the facts read from the whole ad (`chunk.Listed`): this,
remote and hybrid, and on-target pay with no currency sign; over every
ad of the four samples it lists 9,921 checks in 6,766 ads.

**Remote and hybrid.** Where a job is worked is read apart too, as
facts of kind `pattern` (`facts.Arrangements`), in place of the words the
pattern grammar finds; from 2026-12-08 until roadmap 2026-0119 the
sieve listed the grammar's instead, line by line, remote 952 times and
right 3 times in 17 judged (2026-0118), and lists 190 since. That grammar still says what's a line of facts,
so no chunk's text changes. **Remote** is with nothing required on site;
**hybrid** is some of each:

| An ad says | Read as |
|---|---|
| "fully remote", "Location: Remote", "home-based" | remote |
| days at home or in the office, "hybrid role", "Remote & office" | hybrid |
| remote, with travel, visits or customers' sites, there or in another sentence | hybrid, `remote: with visits` |
| remote, with days in the office in another sentence | hybrid |
| "remote or hybrid", a choice | both |
| a promise of it ("flexibility to work from home"), and nothing else | hybrid |
| a negation, or another sense ("remote support", "hybrid vehicles") | neither |

The wordings read are a list of those that are the job's, as the other
senses are endless, and none is read in what's said of the employer or
of applying. Of 27,094 distinct ads, 151 are remote, 28 a choice, 2,727
hybrid and 273 hybrid with visits; before, 869 were remote, and 19 of
the 21 judged weren't. Of 40 ads read as remote, drawn at random and
judged, 33 are, one short of the 34 asked for; of 40 read as hybrid, 39;
of 20 that name it and aren't read as remote, 19 rightly; and the 40
commonest sentences are all right. The wrong are mostly promises and
visits in other words ("working from home is encouraged"). Being strict,
it misses some: none of the 3 ads roadmap 2026-0034 judged remote is
read so, though one travels monthly
([record](changes/2026-0047-remote-read-only-where-its-from-home.md)).
Reading them adds about 10% to chunking's time.

**Base and on target.** A pay fact says, in `basis`, whether it's the
base or what can be earned on target, with commission, bonus or
overtime, where the words beside its figure say so, before it or after,
up to the next figure (`payBasis`):

| An ad says | Read as |
|---|---|
| "£35,000 basic", "Base salary: £46,000" | `base`, min 35,000 |
| "OTE £60,000", "on-target earnings up to £52,000" | `on target`, max 60,000: the most, not the least |
| "OTE £60,000+", "in excess of £60,000" | `on target`, min 60,000: a floor |
| "£39,700 pa (OTE £50k)" | `base`, then `on target` |
| "£60,000 (£30,000 basic + £30,000 top-up)" | `on target`, then `base` |
| "uncapped commission, OTE £60,000" | `on target`, `uncapped: yes` |
| "£40,000 + commission", "earn up to £16 per hour" | no basis |

A plain figure in the same sentence as one on target is the base; a
bonus, allowance or reward isn't either. An on-target figure with no
currency sign, "OTE 45k", isn't read by the pay grammar, as it would make
its line one of facts; `facts.BareOnTarget` reads it, and the sieve
adds it to the details. A figure with no basis gives way there to the
same figure with one. Of 27,094 distinct ads, 1,754 have a base and
1,095 an on-target figure, 851 both. Of 40 bases drawn at random and
judged, 39 are right; of 40 on target, 35, one short of the 36 asked
for: the wrong are mostly an extra called earning potential ("by up to a
further £8,000"); of 20 ads naming on-target earnings with none read, 16
rightly; and the 20 commonest lines are right
([record](changes/2026-0066-base-pay-told-from-on-target-earnings.md)).
Reading them adds about 4% to chunking's time.

Since 2026-12-10, a sum that isn't the job's pay is no fact of the
details: a golden hello, a joining, sign-on or relocation sum, a bonus,
allowance or overtime rate on top, a project's value or a turnover
(`facts.NotTheJobs`); "a further £8,000" is such a sum now. A range
written "£42-48,000" reads from £42,000; "Hours: 40 per week" is hours,
not pay; and a postcode's "0PA" isn't pay. Facts went from 86,892 to
84,026; 100 changed facts drawn at random were all right
([record](changes/2026-0090-pay-that-isnt-the-jobs-pay.md)). A line
whose only sums are such is the benefits, whatever its heading.

**Reading facts cheaply.** Reading facts was most of what chunking
cost, as every grammar ran over nearly every line of an ad, and the
chunker, the sieve's forerunner, read some lines two or three times.
Two things made it cheaper, each changing no fact:

- **A line that can't hold a fact is skipped.** `grammars.MayHold` says
  whether a line could hold a match of a grammar, by what every match
  has, and `facts.Find` runs only the grammars it says could match:

  | Grammar | A line needs |
  |---|---|
  | pay, hours, postcode, and pay after a label | a digit |
  | schedule | a digit, a day's first three letters, or "M - F" |
  | pattern | no check since grammar v0.5.6, whose phrase needs reject a line holding none of its phrases' longest words |

  Letters are matched as the grammars' case folding matches them. On
  2,000 ads, with the pattern check that was here until grammar v0.5.6,
  62% of lines could hold no fact at all, and most of the rest only
  some. Each check is kept beside its grammar; a test runs
  `facts.Find` with skipping on and off over made-up lines and 2,000
  ads of the samples, and the facts are the same.
- **Each line was read once per ad.** The chunker kept what it read of
  each line while it chunked an ad, handing each use a copy of its own,
  as listing a fact in the details changes it; it went with the chunker
  (roadmap 2026-0111).

Measured by `BenchmarkFindSamples` (every line of 2,000 ads of the
latest run) and `BenchmarkAdOfSamples` (the same ads chunked, from their
sections; it went with the chunker, roadmap 2026-0111), on 2026-10-31:

| | `facts.Find` | chunking | allocations, chunking |
|---|---:|---:|---:|
| before | 5.5 s | 9.3 s | 358 million |
| reading each line once | | 5.4 s | 203 million |
| skipping lines | 1.8 s | 3.3 s | 115 million |
| both | 1.8 s | 2.2 s | 75 million |
| both, with grammar v0.4.3 | 1.1 s | 1.4 s | 25 million |
| with code assertions, grammar v0.5.0 | 1.2 s | 1.6 s | 27 million |
| naming what they read, grammar v0.5.1 | 1.1 s | 1.4 s | 25 million |
| grammar v0.5.2's faster matcher, scalar v0.6.5 | 0.51 s | 0.65 s | 3.1 million |
| rejecting a line with no needed character, grammar v0.5.5 | 0.47 s | 0.62 s | 2.9 million |
| the same, at v0.14.0's rules, on 2026-12-12 (chunking's benchmark gone with the chunker) | 0.61 s | | |
| phrase needs, and the pattern grammar's check gone, grammar v0.5.6 | 0.56 s | | |
| grammar v0.9.0, on 2026-12-28 | 0.52 s | | |
| native code assertions, grammar v0.10.0 | 0.47 s | | |
| facts and checks read from native matches too | 0.45 s | | |

Chunking every ad of the samples went from 128 s to 45 s, then to 34 s
with grammar v0.4.3, whose matcher keeps its results in slots rather
than making a closure for each (grammar 2026-0009, measured on these
benchmarks before its release), and its output stayed the same, byte
for byte. grammar v0.4.4 and scalar v0.6.2 moved neither benchmark,
nor any chunk. Code assertions, measured on 2026-11-02, cost 8% on
both benchmarks, and 4% chunking every ad (37.7 s to 39.2 s), as each
builds the match so far, every capture of it, though Pay's reads two.
Pay's alone gave chunks the same, byte for byte. With grammar v0.5.1,
each assertion names the captures it reads, and only those are built:
reading facts and chunking are back to their cost before assertions,
with 2–4% more allocations, and chunking every ad 2% quicker than with
v0.5.0 (37.8–38.0 s against 38.6–38.8 s, three runs each, interleaved),
its output the same, byte for byte. grammar v0.5.2's faster matcher
(grammar 2026-0025), with scalar v0.6.5 making a match's values in
one allocation, more than halved both benchmarks, with 87% fewer
allocations, and chunking every ad took 26.0–26.8 s against 37.2–37.9 s
(three runs each, interleaved), its output the same, byte for byte, as
every stage's was. grammar v0.5.5 works out the characters every match
of a grammar needs, such as a digit for pay, and rejects a line with
none of them before reading it (grammar 2026-0023). Measured on
2026-11-09 against v0.5.3, ten runs each, interleaved: reading facts
6% quicker (497 ms to 466 ms), chunking 4% (647 ms to 620 ms), with
8–12% fewer allocations, and every stage's output the same, byte for
byte. `MayHold` still checks for a digit before the four grammars that
need one. For those its check and grammar's overlap, but it still pays:
measured on 2026-12-27 with grammar v0.8.0, ten runs each, interleaved,
reading facts took 2.8% longer without it for pay, hours and postcodes
(561 ms to 576 ms), with 9% more allocations, as grammar makes an empty
array for each search that finds nothing. Asking `Find` first, which
makes none, was slower still, by 8%.
grammar v0.5.6's phrase needs (grammar 2026-0026) reject a line holding
none of a word list's phrases' longest words. `MayHold`'s check by hand
for the pattern grammar, its phrases' first words, lowercased each line
first, and was slower than grammar's own, so it's gone. Measured on
2026-12-12, eight runs each, interleaved: on v0.5.6, dropping the check
made reading facts 6% quicker (606 ms to 571 ms); against v0.5.5 with
the check, v0.5.6 without it is 9% quicker (613 ms to 558 ms), with 4%
fewer bytes and 2% fewer allocations. Every stage's output stayed the
same, byte for byte. The schedule grammar's check stays: its "M - F" branch
leaves grammar's needs as "M", "-" or a digit, which most lines hold,
and without the check reading facts took 6.5% longer.

### Pages before and after

**Package** `internal/page`, **program** `cmd/chunk -pages`.

For showing what chunking does to an ad, to people who don't read YAML,
`chunk -pages FILE` writes web pages: each ad as posted, or, in a tab
behind it, as its normalised job description, beside its chunks, each chunk coloured by what's done with it (embedded, metadata,
left out, or gathered as boilerplate), with its kind, size, what placed
it, and its fields and facts, under a bar of where the ad's tokens go;
and an index of them all. Each page shows the ad's chunks as roadmap
2026-0079's sieve places them; `chunkd`'s pages do the same. The normalised
description shows each part under its kind's name but the summary; the
role's name only after a summary, to set the two apart, and with no
summary none, the role taking the summary's place (an ad of the samples shows
it). FILE lists the
ads, an ID, a tab and why it's there a line, and the pages go beside it. As `chunk` writes them, a
rerun shows the sieve as it stands. The ad as posted is cut down to
the tags that lay text out, with no attributes, scripts or styles, and
the pages are written with `html/template`, which escapes everything
else. They show ads, so they live in the private data store, in
`data/pages/`: a dozen chosen to show where chunking does well and
where badly.

### A service, and a page to try it

**Package** `internal/service`, **program** `cmd/chunkd`.

To try the sieve on any ad at once, to show the work or check it,
`chunkd` serves it on this machine:

```
go run ./cmd/chunkd
```

then open <http://127.0.0.1:8060/>. It loads the run's ads, the first
of each ID, in about a second. Its page finds an
ad by its ID, or by words: first the ads whose title and place have
every one, then those whose text has, as an employer's name is only
there; a search of every ad takes about 10 ms. It shows an ad as
`chunk -pages` does, beside its chunks; or takes a title, a place and a
description, pasted as HTML or as plain text, its lines kept (an ad
copied from a web page is pasted as its HTML, where the browser offers
it), and
shows that the same way. Its JSON API finds and shows the run's ads
for programs:

```
curl 'http://127.0.0.1:8060/api/ads?q=driver+leeds'
curl http://127.0.0.1:8060/api/ads/<ad id>
```

Each answers with the ad and its chunks, as `chunk -json` writes them;
the sieve judges each ad on its own, its boilerplate included, so a
pasted ad's chunks are what `chunk` makes of the same HTML. Its
`POST /api/chunk`, for an ad of a program's own, gave way to `sieved`'s
`POST /v1/parse` (below). `-run` serves another
run, and `-addr` another port; it listens on this machine only, and
refuses a request for any other host's name, as a web page open in a
browser here could otherwise read the ads, which aren't the lab's to
publish. The service another system calls is
[`sieved`](#sieved-the-service), on the sieve as a library
([2026-0113](changes/2026-0113-the-sieve-as-a-library.md)), as
2026-0061's [record](changes/2026-0061-the-service-grown-into-a-proof-of-concept.md)
decided; chunkd stays the lab's viewer.

It holds the code as it was built, and the run as it was read: the
rules' word lists and the pages' templates are built in too. So after a
change to any of them, or a new run of the pipeline, it has to start
again. [watchexec](SETUP.md#tools) does that whenever one changes:

```
watchexec -r -e go,txt,html,jsonl -w cmd -w internal -w data/runs/latest/ads.jsonl -- go run ./cmd/chunkd
```

`-r` stops the running service, and the program `go run` started for
it, before starting it again, so the port is free; `-w` names what to
watch, the code and the run's ads, which a run of the pipeline
rewrites; and `go run` builds the code as it stands. A
restart takes a few seconds.

### The sieve, which places the lines

**Package** `internal/sieve`.

[Roadmap 2026-0079](changes/2026-0079-a-sieve-beside-the-chunker.md)
places an ad's lines: it takes out first what's surely the job's, the
facts, the header block and the lines under known headings, reads the
rest in order, and has the classifier place what's left (2026-0040).
It takes the sections from the stages before (`chunk.SectionsOf`), and
gives its chunks with the title and totals (`chunk.Titled`). Every
program that places lines uses it: `chunk`, `chunkd`, `view`, `shape`,
`lines`, `retrieval-set` and `pipeline run`; `-classify=false` runs it
without the classifier, its leftover lines uncategorised. It replaced
the chunker, the lab's first way of placing lines, which was the
default until 2026-12-08 and was retired by roadmap 2026-0111
([record](changes/2026-0111-the-chunker-retired.md)); the figures below
that compare the two are from before then.

```
go run ./cmd/chunk <ad id>
go run ./cmd/chunk -classify=false <ad id>
```

Its steps so far, after one that splits a strapline (roadmap 2026-0089):
among an ad's first three lines, one that opens with the job's title,
or follows it, and holds pay ("Sales Engineer Birmingham £45,000 -
£50,000 + Commission + Training + Progression"), or, anywhere, a line
of pieces between bars that had label emoji among them ("📍 Scunthorpe
| 💰 Up to £24 per hour", roadmap 2026-0027) or was all in bold
(2026-0042), is split at " | ", " + ",
" - " and " -- ", and at " / " where it comes twice or more, not inside
a fact, nor where it's prose or the title made longer with a slash;
each piece is a line of its own: the title left out, a piece with pay
or one joined by " + " the benefits, a place, a start or a contract's
length the details, a first piece made only of the title's words, once
it's none of those, the title in short, left out ("Administrator" of
"Administrator (Legal)"), and the rest to the steps below. On
2026-12-09, straplines split in 2,002 ads; in the first round, 2,305
pieces in 618 ads, 90% of 80 judged blind rightly placed, the share
embedded and the test lines unchanged. A place first, "Leeds" of
"Warehouse Operative Leeds", was taken for the title in short until the
wash-up of 2026-12-10, in 11 ads.

1. **Facts** (D4): a line stating a fact of the job, its pay, hours,
   schedule, postcode or work pattern, is the job's: details if it's
   only facts (`chunk.FactLine`), and kind `job`
   otherwise, for a later step to give its kind. Not the job's: money
   that's a referral reward or turnover ("references" isn't a
   referral), a time to reply or call, a company's legal address,
   permanence only perhaps later, "contract" not said of the job
   ("contract documentation"), a range of contracts away from the ad's
   top, an agency's range naming supply or a term beside permanent work
   ("daily supply, long term and permanent opportunities", roadmap
   2026-0101), and, but for a line that opens by framing the job
   ("We're looking for…"), any fact in a line with a recruiter's
   notice or account of itself, which is left uncategorised, marked as
   the recruiter's. 51,223 lines, 7%: 20,907 details and 30,316 the
   job's; 4,480 left as the recruiter's. On 40 lines of each rule,
   judged, pay, schedules, hours and postcodes were all right, work
   patterns 34 and a range near the top 37. The details list a fact
   once however often its ad says it ("Monday to Friday" atop it and
   under "Hours"): 11,352 repeats in 6,886 ads gone on 2026-12-10.
   Since 2026-0097's sample (roadmap 2026-0108): pay's period after
   "basic salary" or in a rate's label ("Day Rate: £320-345"), "between
   £170 and £280 a day" one range, a sign typed twice, hours of "work a
   week", sums on top ("£3,000 more per year", "increasing to £28,000
   after 12 months", "£2.21 holiday pay", a project's value) not the
   job's pay, and a pattern naming an agency's kind ("a temp education
   agency") or permanence after a fixed term not the job's. Since the
   draw at v0.13.0 (roadmap 2026-0110): a period after a space or a word
   ("/ hour", "gross per week"), a range each of whose figures has its
   period ("£16.50p/hr-£17.50 p/hr"), and a pattern's word qualifying a
   career or training ("hybrid training"), in an agency's name ("[Agency]
   Permanent Recruitment for…") or of permanence only perhaps on offer,
   not the job's.
2. **The header block** (D7): of the lines atop the ad, before its first
   sentence, a line only of places' names is the job's location
   (`chunk.PlacesLine`); and the title again, in other words or with up
   to three more, not a sentence nor anyone speaking, is `title again`,
   left out, as the title's own chunk embeds it. 1,538 lines the title
   again and 427 places; of the header's 9,461 lines, 4,405 are left.
   Judged, places 38 of 40 and the title again 33, its misses lines
   adding a second job, a shift or a setting.
3. **Who a line is about** (D12): the recruiter's, applying, by its
   opening or a call to apply within it, and notices, an agency's notice
   of itself, or a recruiter saying what it is ("X is a specialist
   recruiter for…"), unless the line also says who's sought, a job's
   reference ("JOB REF - 5464"), in a short line or one asking for it
   to be quoted, its facts kept, privacy, how applications are handled, a referral scheme,
   and in prose its statements of equal opportunities and diversity;
   and the client's, its pitch, in prose, the employer speaking of
   itself in words of pride, awards, history or standing, but not its
   setting nor who's sought; and a job board's code alone, a hashtag
   ("#LI-KC1", "#2003") or four figures or more as a paragraph ("0854",
   but not "2391" in a list, a qualification), "Terms & Conditions Apply"
   alone, a bank role's clause of what cover is, and an employer's
   closing invitation ("…, this is a rewarding place to be"), the last
   four found reading the 2026-12-01 sample's run on 2026-12-10: 541 lines left out of
   the embedded text. All are boilerplate, wherever they are. An
   ad's footer sits under its last heading, so this comes before the
   headings. But a line that opens by saying who'd suit and then calls
   them to apply ("If you're an experienced SEN Teaching Assistant…, we'd
   love to hear from you") is a desirable requirement (D13, KINDS.md),
   in the requirements, with its facts, under an applying heading too
   if it names something specific, experience, a qualification, a
   licence or the title's words (roadmap 2026-0105). Before it, what a line says
   settles its kind whatever its heading: a statement of safeguarding is
   a requirement (D15), and so is a check the candidate must pass, of a
   criminal record, drugs, health, background or credit, but not a duty
   doing checks nor a policy welcoming applicants with convictions
   (roadmap 2026-0107), pay above the job's rate a benefit (D16), and
   the right to work needed, or visa sponsorship not offered, a
   requirement, its "permanent" or "full" no work pattern, while visa
   sponsorship offered is a benefit (D17): 2,667 lines, 1,314 moved,
   404 of them from the boilerplate; judged, 38 of 40 moved rightly,
   the cue for an offer then narrowed. A line only of the job's terms
   whose pay is described as a perk, commission, a car, an allowance, a
   bonus, overtime ("£45,000 - £50,000 basic + commission, company car"),
   is a benefit, embedded, its pay still a fact in the details, as
   KINDS.md has it (roadmap 2026-0087): 3,154 lines, the 60 of them
   judged all rightly moved. Every other line of pay in the details, a
   bare figure too ("£50k - £65k base salary"), is a benefit as well,
   embedded, its pay still a fact in the details, unless it names the
   job's reference, and so is a field of pay ("Salary: £28,000"), its
   line embedded, still a field of the details (roadmap 2026-0088):
   8,738 more lines and 8,656 fields. Statements of safeguarding and
   the right to work go at the end of their chunk, as they say less of
   the job than the rest of their section. A heading goes in the chunk
   of its lines: the kind it gave them, or the kind they were all given,
   by whatever rule, or the details' over fields alone; only over lines
   placed apart is it uncategorised, left to place. One that only names
   its chunk's kind ("Job Responsibilities:" over the role) isn't said
   again in its text (`chunk.Standard`): about a
   point of the text, 147,450 tokens.
4. **Known headings:** a line under a heading of a job's kind takes it,
   in six kinds, but for prose under a details heading, which says what
   the job is (2026-0070); and under a summary heading, a line, or under
   a role heading, an item, takes the kind its wording gives ("Overview",
   then "Manage customer orders…", is the role). Prose after the last
   item of its section's list, outside the details, isn't the heading's:
   the recruiter's sign-off runs on there with no heading between
   ("Please visit our website to view other positions…"), so the later
   steps and the classifier place it. Over every ad on 2026-12-09, 3,805
   such lines left the embedded chunks for the boilerplate, about 100
   moved between the job's kinds, and the test lines held at 80%.
   Under a benefits heading, a call to apply ("Ready to Join Us?") and
   the employer's pitch about itself ("Join one of the UK's most
   established…") are boilerplate, unless the line offers something or
   names a perk before a dash or colon, and a line worded as what's
   required, or as a duty not opening as offers do, takes that kind
   (roadmap 2026-0109).

5. **The rest in order** (D6): the ad's opening, before any heading,
   is the summary until a list begins, but for a line its opening gives
   another kind and a line of the job's facts; prose under a details
   heading the summary or what its opening gives (2026-0070); under an
   applying heading, a line worded as what's required the requirements
   (roadmap 2026-0105), and the rest under it or a legal heading,
   boilerplate; under the company's, its setting, what it is, does,
   serves or where it is but for its pitch (roadmap 2026-0106), the
   job's facts and who's sought the summary, the rest boilerplate; under an unmapped heading, the kind most of its lines'
   openings give. A line closing a section that its heading placed and
   its opening contradicts is placed again by its opening (1,209 lines).
   51,003 lines (6.7%) and 12,499 of the job's without a kind were left
   then, for the classifier; with D17, 55,348 and 11,097 (the right to
   work no longer a work pattern). The job's are the summary when the
   classifier isn't run (see `-classify` below).

The sieve's chunks keep the eight kinds' pairs apart by their shape
(roadmap 2026-0080): where the role's prose gives way to its
responsibilities, headed or listed after it, "Responsibilities" goes
over them, in place of their heading, and over a role that is only a
list too, in 6,955 ads on 2026-12-10, and over what a heading of the
work heads ("Your Day-to-Day"), prose or list (roadmap 2026-0091); the desirable at the end of the
requirements, headed or saying so ("would be an advantage", "is a plus
but not essential"; "an asset", "a plus" and "an advantage" only as a
verdict on what the line names, not in "maintain an asset register",
and never in a line that says it's required), go under "Desirable",
and a heading of the desirable anywhere is said so; where
the requirements open with prose and the ad heads the essential, that
heading is "Essential", and requirements that are a list alone, up to
any "Desirable", are under "Essential" too (roadmap 2026-0091); a
role line ending with a colon heads its list in place of
"Responsibilities"; once every line is placed, the summary's last
paragraphs about the task go to the head of a role that is a list
alone (542 paragraphs in 511 ads, roadmap 2026-0098), the role's
opening lines that frame the job, at most two, make the summary of an
ad with none (880 lines in 688 ads, roadmap 2026-0100), and a summary
line labelled "Benefits:" goes to the benefits; and the right to work and safeguarding are the
requirements' last paragraph, prose. On 2026-12-09, "Responsibilities"
in 8,038 role chunks, "Desirable" in 5,364 requirements chunks and
"Essential" in 641. Those three stand apart in a chunk's text, a blank
line before and after, and the normalised view shows them as
subheadings under its kind's heading; a heading that only names its
kind, however it's worded ("Duties will include:", "Skills &
Experience", "In return for the above you can expect to receive:"), is
left out for it: 7,688 such heading lines on 2026-12-10 (roadmap
2026-0091). The normalised description shows them, as it takes the
chunks' text.

Once every line is placed, more moves between chunks, in an order a
second pass over every ad leaves unchanged (the wash-up of 2026-12-10).
The advertiser's own lines go to the boilerplate: a heading naming only
the advertiser ("Why [Agency]?", "About [Agency]", "Safeguarding
Statement") with its account of itself, the employer's awards, a motto
under "Our Vision & Purpose", and a line only naming the role ("The HGV
Technician Role") (roadmap 2026-0103). Lines of another kind leave the
role and the summary: what's required for the requirements, before
their list; a line introducing a list, with its list, for the chunk it
names, the duties, an offer or what's required (roadmap 2026-0099); and
training the employer offers for the end of the benefits (roadmap
2026-0104). An employer's inclusion statement is boilerplate, and a
welcome naming experience is desirable (roadmap 2026-0085). An empty
summary takes the role's opening lines that frame the job, in any
sentence, or else, by its place, the role's first line of prose that's
not a task, a requirement, a closer, the pitch or a line ending in a
colon: ads with no summary 3,522 to 1,595 on 2026-12-10 (roadmap
2026-0100). A role or requirements that open with a list get
"Responsibilities" or "Essential" over it; a short line of pay is the
benefits whatever its heading; a sentence the ad has already said is
embedded once, and a lone pay line a listed item repeats is left out
(roadmap 2026-0096). Throughout, a line ending in a colon and the list
it introduces move together, or neither moves; and one blank line sets
two lists apart.

The classifier is MiniLM-L6, retrained in six kinds
(`train_classifier.py --kinds 6`), since 2026-12-10 (roadmap 2026-0086).
On 2026-0040's 214 test lines in six kinds, the sieve with it places 76%
of the flagged lines rightly, against the rules' 59%. With it, the
sieve ran every ad in 215 s on 2026-12-10, and in 231 s on 2026-12-12,
with the rules added since (`chunk -json` over all 29,597 ads, two runs
each, interleaved: 238 s on grammar v0.5.5, 231 s on v0.5.6, the
classifier most of it). Without the classifier, the same takes 41.8 s
since grammar v0.5.6, against 58.3 s before; the chunker, while there
was one, took 28 s. Served one ad at a time by `chunkd`, over 500
random ads, an ad takes 8.1 ms at the median and 48.5 ms at p95 with
the classifier, as on v0.5.5, and 1.9 ms and 3.9 ms without it,
against 2.4 ms and 4.6 ms. With
bge-small, twice as deep, it placed 80%, above Qwen3.5 4B's 79%, in
378 s: the loss is on the lines under no known heading (82% to 75%).
But over every ad the two place 10,809 of 766,196 lines differently,
and only 4,667 of them cross between embedded and left out; on a blind
sample of 100 of those, judged embed or leave out, bge-small was right
on 49 and MiniLM-L6 on 51, and on 30 of them judged by the maintainer,
16 and 14. So where an ad's embedded kinds make one text, the speed
costs nothing in what's embedded; were chunks embedded on their own,
the lines moved between embedded kinds would need judging too.

Before the chunker was retired, the two were judged where they
differed. On the maintainer's 91 such lines, the sieve was right on 63
and the chunker on 20, with bge-small; on 600 lines in three samples of
200, 40 of each of the five commonest differences, those worded as D13
judged again by it, the sieve as it stood on 2026-12-10 was right on
388 and the chunker on 243. The sieve still loses where a benefits or requirements heading
holds a line that isn't of its kind, most often at the section's end.

The cues the sieve reads a line by, whose it is and what a fact in it
means, are grammars in `internal/grammars`, beside the facts': each
cue's phrases and patterns in a data file, `cues.txt`, to extend as
ads show more ("please apply, get in touch => applying"), and
`grammars.Holds` to ask a line for one.

Asking cost the sieve more than anything else it does. Profiled over
3,000 ads on 2026-12-12, cue searches were 39% of its time: 718,049 of
them over 63,851 distinct lines, about 11 a line, and 98% found
nothing. A cue's phrases can start with almost any letter, so grammar
tried almost every position of almost every line. grammar v0.5.6 works
out phrase needs, words every match holds one of, such as each
phrase's longest word, and rejects a line holding none before trying
it
([grammar 2026-0026](https://github.com/nukopian/grammar/blob/main/docs/changes/2026-0026-phrase-needs.md)).
The same profile found `wording.Of`'s opening grammar, anchored at `^`, tried at
every position: `Find` took 465 ms where `Subparse` took 126 ms, with
the same results, so grammar now tries such a grammar only at the start
([grammar 2026-0032](https://github.com/nukopian/grammar/blob/main/docs/changes/2026-0032-anchored-search.md)).
Both were measured here on grammar's branches before its release, alone
and together, timing the sieve itself in a test: over every ad, without
the classifier, it went from 60.6 s to 41.6 s (−31%, two runs each,
interleaved), or from 58.7 s to 41.9 s without the learned headings
either. Over 3,000 ads, phrase needs alone took 22% off, and the
anchor 7.5%. Every ad's chunks stayed the same, byte for byte. Timed
through `chunk -json` on the released versions, which also reads the
ads and writes the chunks, it went from 58.3 s to 41.8 s, as above.

The classifier, 2026-0040's, run from Go, places what the sieve leaves: the
lines no step placed, and the job's lines without a kind, which it
can't make boilerplate, as their facts are the job's (D4), so they take
its next likeliest kind; of 11,097 such lines it called 1,491
boilerplate, mostly a large employer's own pay and hours, repeated
across its ads. Without the classifier, the job's lines without a kind
are the summary, the ad's account of the job, where it puts 87% of
them; with bge-small, it did better on the test lines, 81% to 79% of
all six kinds, as it finds a line of pay terms the details. On the test
lines it gives Python's kinds but for that rule, on one line.
`lines` and `chunk` place
ads 2,000 at a time, so that the classifier is asked of all their
lines left at once, sorted by length into small batches: asked an ad
at a time, a run's lines took 9 m 43 s.

```
go run ./cmd/lines data/runs/claude/sieve-classified.jsonl
```

`cmd/headingrules` proposes headings whose lines the classifier places
in one kind nearly always, in 3 or more ads, for the maintainer to
review, and writes those kept to `data/learned/headings.txt`, in the
private data store, as some name an advertiser; the sieve then places
their lines itself, before the classifier is asked, unless
`-learned=false`, and without the store says so and places without
them ([roadmap
2026-0081](changes/2026-0081-rules-learned-from-a-models-labels.md)).
The maintainer reviewed the 180 of 283 proposed that cover 90% of their
lines, and kept 177, 54 of them in another kind than the classifier's
("Our Values", 470 lines, boilerplate, not the summary): 6,141 lines
are placed by them, 1,664 of them in another kind than the
classifier gave. It isn't for speed: the classifier is asked of 60,300
lines, not 66,441, but runs each repeat once already, so a run is 4%
quicker. On the test lines, with bge-small, 80% in six kinds, a line
lower than without them, where the maintainer's judgement of the line
and of its heading differ.

Proposing reads a run placed without the learned headings, whose lines
the classifier never sees, and `-keep` adds to the headings kept
before:

```
go run ./cmd/lines -learned=false data/runs/claude/sieve-classified.jsonl
go run ./cmd/headingrules data/runs/claude/sieve-classified.jsonl data/judgements
go run ./cmd/headingrules -keep data/judgements/2026-0081-headings.jsonl data/judgements/2026-0081-headings-lines.jsonl data/learned/headings.txt
```

`-sentences` takes out of a job's paragraph of more
than one sentence any sentence that's the recruiter's or the client's
by itself, as boilerplate (D14, as amended), but not the employer's
pitch in the summary, where it gives context: 1,279 sentences over every
ad, rightly taken out on 39 of 42 judged. Placing every sentence on its own was tried first, and was right
less often than placing the paragraph, 14 to 40 on 60 judged, as a
paragraph is the recruiter's as a whole when one sentence says so. It's
being measured before it's kept, so it's off unless asked for.

`cmd/sievecheck` drew lines the sieve and the chunker placed
differently, and, with `-sentences`, sentences the sieve placed
otherwise than their paragraph, for judging by hand; it was retired
with the chunker (roadmap 2026-0111), and its judgements are kept in
the private data store.

Every other line is in one chunk of kind `uncategorised`, left out,
its tokens counted as unclassified. `cmd/lines` writes every line as
the sieve places it, with the rule that did, and counts them;
`-classify=false` leaves out the classifier:

```
go run ./cmd/lines -classify=false data/runs/claude/sieve-lines.jsonl
```

`pipeline compare` reads the stages' summaries, which don't depend on
the chunks, so a change to the sieve is measured on its lines and
chunks, line by line.

`cmd/errorrate` draws the blind random samples that say how often the
chunks are wrong ([roadmap
2026-0097](changes/2026-0097-how-often-the-chunks-are-wrong.md),
`internal/errorrate`): from a run's lines as the sieve places them, 100
it embeds and 100 it leaves out, mixed on one page to judge by kind, so
the page shows nothing of which pool a line came from; and from the
same run's chunks, 100 of the facts the details list, each with the
line or field it was read from, on a page of its own, judged right, not
the job's, or misread. Each draw is uniform over every line or fact
there is, the ads the samples share counted once, and seeded, so the
same run draws the same samples. Beside each page it writes what the
page shows, for the Claude judge, and a key of what the sieve did, to
score both against:

```
jq -r .id data/runs/claude/2026-0097/ads.jsonl | sort -u | xargs go run ./cmd/chunk -json -run data/runs/claude/2026-0097 > data/runs/claude/2026-0097/chunks.jsonl
go run ./cmd/errorrate data/runs/claude/2026-0097/sieve-lines.jsonl data/runs/claude/2026-0097/chunks.jsonl data/judgements
```

With `-second` it asks the classifier's second opinion of every line a
known heading placed in an embedded chunk, prose and list items, which
the classifier never sees when the sieve places lines, and prints how
likely it finds them boilerplate, in tenths; with `-cut`, it draws 100
of those at that probability or more onto a page to judge, each among
the three lines before and after it in its ad. On 2026-12-11, of
487,164 such lines, 4,130 were 0.6 or more, in 12 m 43 s:

```
go run ./cmd/errorrate -second -cut 0.6 data/runs/claude/2026-0097/sieve-lines.jsonl data/judgements
```

No judge is taken as right, the maintainer included: with `-review`, it
writes a page of the lines the maintainer and the Claude judge judged
differently, embedded or not, each with both verdicts, to judge again:

```
go run ./cmd/errorrate -review -name 2026-0097-second data/judgements/2026-0097-second-lines.jsonl data/judgements/2026-0097-second-judged.jsonl data/runs/claude/2026-0097/judge-out-second.jsonl data/judgements
```

### The sieve as a library

**Packages** `pkg/sieve` and `pkg/sieve/onnx`.

[Roadmap 2026-0113](changes/2026-0113-the-sieve-as-a-library.md) makes
the sieve a library another Go module can import: the half of one
public module that will be the service, `sieved`, too (its D3). A
caller builds a sieve once, and sends it batches of ads, naming the
artefacts it wants back: `text`, the job description to embed, made
from the embedded chunks in one place for every caller; `chunks`, each
with what placed it, its fields and facts, and the ad's token totals
in an object of their own, there only with the chunks; or `facts`.
Each ad has its own status, so an ad that panics fails alone, and the
ads of a batch the deadline stops are marked so that they can be sent
again: `SIV504E` when the deadline came, `SIV499I` when the caller
went. The classifier stops between its batches of eight once either
happens, so the work ends within a few milliseconds of the caller's
waiting. A failing classifier fails the batch, as the sieve's fault,
not the ads'. A chunk's use is `embed`, `metadata` or `leave_out`, a
name a client's code can take as it stands; the lab's runs and pages
still say "leave out". The places it knows, a name a line, are an
option too, so that a lone line naming one atop an ad is read as its
location: without them, it knows only each ad's own locations, and the
lab's programs' places, set for a run, never reach it.

```go
s, err := sieve.New(sieve.Options{Classifier: c, Learned: headings})
res, err := s.Parse(ctx, sieve.Request{Ads: ads, Want: []sieve.Artefact{sieve.Text}})
```

Without a classifier it runs on rules alone, in plain Go;
`pkg/sieve/onnx` has the lab's, run by ONNX Runtime, loaded only once
its files match their manifest of checksums, `SHA256SUMS`
([SETUP.md](SETUP.md)). `onnx.OptionsFromEnv` reads the classifier's
folder from `$SIEVE_CLASSIFIER` and the learned headings from
`$SIEVE_LEARNED`, the places it knows from `$SIEVE_PLACES`, and the
classifier's threads from `$SIEVE_THREADS`,
as ONNX Runtime otherwise takes every core of the machine, not a
container's share. Every answer carries a version
stamp: the module's version and grammar's and scalar's, with the
checksum of the program itself where any of them isn't a release (in
the lab, under `go run` and in tests), the platform it runs on
(`linux/arm64`), and checksums of the learned headings, the places and
the classifier's files, so the same ad and the same stamp always give
the same answer. The platform is there because the same quantised model
can rank a line differently on another CPU,. Failures are diagnostics coded
`SIVnnnS`, listed in [DIAGNOSTICS.md](DIAGNOSTICS.md), which is
generated from their registry. The library traces each batch through
OpenTelemetry's API, which does nothing until a program installs its
SDK.

`chunkd` runs on it. Over 500 random ads, with the classifier, its
pages and API answers were the same, byte for byte, before and after
(2026-12-14), and again after 2026-0114's changes to the wire format
(2026-12-15), and its tests check the library's chunks are the lab's
sieve's, with the classifier and without. The other programs still
call `internal/sieve` directly.

### sieved, the service

**Package** `pkg/sieve/server`, **program** `cmd/sieved`.

[Roadmap 2026-0114](changes/2026-0114-sieved-the-service.md) serves the
library over HTTP, for anything that isn't Go, and for the demo.
`pkg/sieve/server` is an `http.Handler` a deployer's own program can
mount; `sieved` is the thin command that serves it:

```
go run ./cmd/chunk -places > data/runs/latest/places.txt
go run ./cmd/sieved -classifier models/classifier-minilm-l6-six -learned data/learned/headings.txt -places data/runs/latest/places.txt -try
```

then open <http://127.0.0.1:8080/> to paste an ad and see its text,
chunks and facts, or ask it. An ad copied from a web page is pasted as
its HTML, where the browser offers it, which keeps the bold and lists
that mark its headings; plain text is sent with its lines and blank
lines, by which the sieve finds its headings (record 2026-0121):

```
curl -d '{"ads": [{"id": "1", "title": "Chef", "html": "<p>We cook for 200 covers.</p>"}], "want": ["text", "facts"]}' http://127.0.0.1:8080/v1/parse
```

`POST /v1/parse` takes the library's request and gives its result: 200,
with a status for each ad, once the batch could be read, and otherwise
the code's own status and `{"code", "message"}`. `GET /health` answers
204 while the process lives, and `GET /v1/ready` 200 once it has
loaded its artefacts, checked, and placed an ad of its own to warm up;
503 before then, and from the moment it is told to stop. It sheds load
rather than queueing it: past `-max-in-flight` requests at once, by
default as many as the CPUs it may use, a request waits at most
`-wait`, 100 ms, then answers 503, `SIV503E`, with `Retry-After`. Each
request is worked on for at most `-deadline`, 2 s, and stops sooner if
its caller hangs up; its body too is read within the deadline, so a
caller sending it slowly is answered 408 rather than holding a slot. A
batch holds at most 50 ads, an ad 100,000 characters, a body 8 MiB,
each a flag. Every failure, a wrong path or method included, answers
with its `SIV` code. Every flag has an environment
variable, as `SIEVE_LISTEN` for `-listen`, and a flag given wins.
Started bare, it listens on 127.0.0.1:8080 and places by rules alone.
On SIGINT or SIGTERM it stops saying it's ready, goes on taking work
for `-grace`, so that a load balancer can stop sending it first (off
unless set), finishes what it has for up to `-drain`, 10 s, and frees
the classifier last. Its logs are
JSON, each with its `SIV` code; with an `OTEL_EXPORTER_OTLP_ENDPOINT`
it sends traces and metrics by OTLP over HTTP, and a caller's
`traceparent` joins its spans to the caller's trace.

Given the run's places, its chunks are chunkd's: over the same 500
random ads, in batches of 50, with the classifier and learned headings,
every chunk and total matched (2026-12-15), in about 4.9 s on this
machine, about 100 ads a second. Without the places, 15 differed, each
a lone line naming a place atop the ad, which chunkd read as its
location and `sieved` as its opening; so the places became an option of
the library, in the version stamp, and `chunk -places` writes a run's.
Its tests shed load, reach the deadline, lose a caller, and stop with a
request in progress, which is answered before the classifier is freed.

[Roadmap 2026-0116](changes/2026-0116-the-cache-and-the-figures.md)
gives the library a cache, `Options.Cache`, an interface of bytes by
key, so that a durable store such as Redis fits behind it, and one in
memory, `MemoryCache`, which drops the least recently used past its
bound. Before it works anything out, the sieve looks it up: an ad's
result, by the version stamp and the ad's title, HTML and locations;
and each line's verdict, by the classifier, the platform, the heading
and the text.
Over every ad of the run (29,240), a quarter of the lines the
classifier is asked about repeat another (27.6%), mostly boilerplate
recurring across ads; 1.1% of ads repeat whole, and 8.8% of the texts
they sieve to. A store that fails is logged, `SIV810W`, at most once
every ten seconds, and the work done as on a miss. `sieved` caches in
256 MiB by default, `-cache-size`, and limits Go's heap softly to the
cache and 128 MiB more, unless `GOMEMLIMIT` sets a limit. With the
cache, its chunks matched chunkd's over the same 500 ads, cold and
warm.

`sieve-figures` takes the figures a deployment is sized by, with their
conditions ([SETUP.md](SETUP.md#the-classifier-for-go) says how). Taken on
2026-12-15 on this machine, an Apple M2 with four performance and four
efficiency cores, at 7b9123c, against grammar v0.6.1 and scalar v0.6.5,
over the run's first 500 ads, each sent once untimed first, asking for
chunks and facts. The load average stood at 1.5 as the first started,
and up to 4.8 as the classifier's own threads raised it; each figure is
one run's.

| Through | One ad a request: ads a second; median, p95, p99 | CPU an ad | Batches of 50: ads a second; a batch's median | CPU an ad |
|---|---|---|---|---|
| The library, by rules alone | 761; 1.2 ms, 2.5, 3.9 | 1.6 ms | 767; 66 ms | 1.6 ms |
| The library, with the classifier | 85; 6.0 ms, 41, 59 | 47 ms | 115; 425 ms | 32 ms |
| The same, on one thread | 31; 13 ms, 126, 176 | 33 ms | 40; 1.2 s | 25 ms |
| `sieved`, with the classifier | 83; 6.3 ms, 42, 58 | | 111; 443 ms | |

Nearly all of a request's time is work. An empty ad's round trip
through `sieved` takes about 0.1 ms, and a real ad's JSON, both ways,
about 0.3 ms more: about 6% of a single ad's 6.3 ms, and 4% of a
batch's. The classifier is about three quarters of the time and 97% of
the CPU. Its threads, one a core, trade CPU for waiting: an ad costs
40% more CPU than on one thread, but its median halves and its p95
falls by two thirds; a server busy with many requests at once would do
better on fewer. Batches pay only with the classifier, whose own
batches they fill: a third more ads a second, a third less CPU an ad,
but each caller waits for the whole batch. Most ads are cheap; the few
with many lines left for the classifier make the p95 seven times the
median. Finding facts is 0.2 to 0.3 ms of an ad's rules, done whether
asked for or not, as the sieve places lines by them: under 1% of an
ad's CPU with the classifier, so there's little to gain by making it
quicker.

Over every ad of the run, 29,240 in batches of 50, read once from
cold, a 256 MiB cache made the library 13% quicker, 137 ads a second
against 122, at 25.4 ms of CPU an ad against 29.1: 23% of the lookups
of verdicts hit, a little under the 27.6% that repeat, as twin lines in
the same batch both miss, but only 0.8% of the ads, which pays across
runs rather than within one. An ad found whole in the cache takes 0.04
ms. `sieved` itself, over the same run with the same cache, peaked at
695 MiB without a limit on Go's heap and 586 MiB with its own, at the
same speed (132 ads a second without, 129 with its own and 132 with
the same limit set by hand, which says how far runs differ). About 200
MiB of that is ONNX Runtime's, with the model, outside Go's heap; by
rules alone, without a cache, the library held about 43 MiB.

[Roadmap 2026-0115](changes/2026-0115-the-image-and-the-demo.md) puts
it in an image, for amd64 and arm64: Debian's slim image, ONNX Runtime
1.31.0 from its release, checked against its checksum, and `sieved`,
run as a user with no privileges, about 48 MB to download and 150 MB
unpacked. The classifier, the learned headings and the places are
mounted read-only, each optional. The demo is one command, from the
lab's folder, `docker compose up`, with the page on
<http://127.0.0.1:8080/>; [SETUP.md](SETUP.md#the-image-and-the-demo)
says what it needs. In the image on arm64, under Colima on this
machine, its chunks matched chunkd's over the same 500 ads (2026-12-15),
in about 11 s, about 45 ads a second, as Colima's machine has six of
the eight cores. CI builds the image on an amd64 and an arm64 runner,
and starts each by rules alone.

## Testing retrieval

**Package** `internal/retrieval`, **programs** `cmd/retrieval-set`,
`python/bin/retrieval_eval.py` and `python/bin/retrieval_facts.py`.

A first test of whether representing an ad by its parts finds it
better. `cmd/retrieval-set` takes 5,000 of a run's ads, by a fixed hash
of their IDs, and writes, for each, the text each representation would
embed: the whole ad; the ad without its boilerplate; the sections that
describe the job; the summary; and each section, a vector each. Its
queries are the 50 commonest groups of similar titles, each written as
its commonest title, and an ad is relevant to one if its title is
similar to it. The title field is left out of every representation.
The Python program embeds them with `BAAI/bge-base-en-v1.5`, ranks the
ads for each query, and writes `report.txt`:

```
go run ./cmd/retrieval-set data/runs/latest/ads.jsonl data/runs/latest/retrieval
python python/bin/retrieval_eval.py data/runs/latest/retrieval
```

Embedding takes about 20 minutes on a Mac's GPU. What it showed, and what it
can't, are in its
[record](changes/2026-0010-a-first-retrieval-test.md): a job title is
a narrow query.

**Facts as filters.** `cmd/retrieval-set` also writes, in its `facts`
folder, every distinct ad of the run as a listing: its own and whole
texts, its place as the export gives it, and the work patterns its
facts found. Its queries are a job title with a place ("Quantity
Surveyor in London", 30 of them) or a work pattern ("part time Teaching
Assistant", 20, four each of part time, temporary, contract, hybrid and
remote). Each is ranked two ways: **embedded**, the whole query against
every ad, and **filtered**, the title alone against the ads the fact
lets through. A place query's relevant ads are those with a similar
title in the place, by the export's own field; a work pattern's are
judged, from a pool of each way's top ten:

```
python python/bin/retrieval_facts.py rank data/runs/latest/retrieval/facts
python python/bin/retrieval_facts.py pool data/runs/latest/retrieval/facts
python python/bin/retrieval_facts.py score data/runs/latest/retrieval/facts
```

`rank` takes about 40 minutes on a Mac's GPU; `pool` writes
`pool.jsonl`, the ads to judge into `judgements.jsonl`, and the
judgements of 2026-11-03 are kept in the private data store. On
2026-11-03 ([record](changes/2026-0034-metadata-as-filters-in-the-retrieval-test.md)),
filtering on the place gave precision at 10 of 0.657, against 0.313
embedded, of a best possible 0.707; on a work pattern, 0.589 against
0.394. Part time, temporary and hybrid are read right nearly always,
and filtering pays most there (part time 0.90 against 0.40); remote was
misread, in negations and other senses, and didn't help; it's read
afresh since (see [Facts](#facts)). Those figures are from the
chunker's facts. Since roadmap 2026-0111 the listings take the
sieve's, and the work patterns of 5,880 of 27,094 listings (21.7%)
differed: `contract` 4,047 to 1,713, `hybrid` 3,040 to 2,242,
`permanent` 7,178 to 5,970 and `remote` 180 to 761, until roadmap
2026-0119 brought remote and hybrid back to 180 and 3,040.

Run again on 2026-12-12 on the sieve's facts
([record](changes/2026-0118-facts-as-filters-on-the-sieves-facts.md)),
over 27,094 ads: filtering on a place gave 0.647 against 0.330
embedded, and on a work pattern 0.629 against 0.365, of a best
possible 0.812. By pattern, filtered against embedded, and how often
the facts that found the pattern were judged right:

| Pattern | Embedded | Filtered | Facts right |
|---|---:|---:|---|
| part time | 0.40 | 0.78 | 41 of 44 |
| temporary | 0.65 | 0.78 | 46 of 47 |
| contract | 0.18 | 0.47 | 24 of 29 |
| hybrid | 0.33 | 0.57 | 25 of 28 |
| remote | 0.00 | 0.08 | 3 of 17 |

Contract is read far better than by the chunker (25 of 46). Remote
wasn't: the sieve read remote and hybrid line by line, without the
chunker's weighing of the whole ad (roadmap 2026-0047), so a "remote
location", "not suitable for remote" and "3 days office / 2 days WFH"
were remote to it; roadmap 2026-0119 brought the rule back, so the
remote row above is from before it. The
judgements, 167 of 2026-11-03 reused and 127 by the Claude judge by the
same rules, its 21 disagreements with the facts reviewed by the
maintainer before scoring, are kept in the private data store.

## Lines for a classifier

**Programs** `python/bin/label_lines.py` and
`python/bin/train_classifier.py`; until roadmap 2026-0111, the chunker's
lines from `cmd/lines`, `cmd/testset`, `cmd/testscore`,
`cmd/labelcheck`, `cmd/trainset` and `internal/wordcount`.

How roadmap 2026-0040's classifier was made. The programs that built
and scored its training set started from the chunker's lines, and were
retired with the chunker by roadmap 2026-0111
([record](changes/2026-0111-the-chunker-retired.md)), so this section
is the account of what they did, with their figures as they were. The
training set, the labels and the judgements they made are kept in the
private data store, and the classifier is unchanged; training one
again from the sieve's lines would be work of its own.

The classifier places, after the rules, the lines they flagged as
unsure. `chunk.Lines` gave every line of text of an ad, with the
heading of its section, the kind the chunker gave it, one of
[KINDS.md](KINDS.md)'s eight, a line in no chunk being boilerplate, and
a **flag** where the rules were unsure: `unmapped`, in a section of no
known kind; `header`, atop the ad before its first sentence;
`employer`, the employer's prose; `wording`, placed by its wording
alone. A line had one flag, the first of those that fitted.

`cmd/lines` wrote them for a run, one line a line, each ad once, and
marked an ad **held back**, for the test set alone, when the first byte
of the SHA-1 of its ID is even, as it still does for the sieve's lines.
On 2026-12-04: 758,299 lines of 29,240 ads, 101,223 of them flagged
(13.3%), in about 30 seconds.

`internal/wordcount` was the cheapest classifier of a line's kind, the
baseline a model had to beat: naive Bayes on its words, pairs of words
and its heading's words. `cmd/testset` trained it on the unflagged lines
of the ads not held back, with the rules' kinds as labels, 325,676
lines, and it agreed with the rules on 83.3% of the held-back ads'
unflagged lines: it learnt the kinds. On their flagged lines it
disagreed with the rules far more: 50% of `unmapped` lines, 44% of
`header`, 55% of `employer` and 21% of `wording`. From those,
`cmd/testset` drew the **test set**: for each flag, 50 lines where the
two disagreed and 25 at random, 300 in all, with a fixed seed, written
with the rules' and the classifier's kinds, and a page to judge them on
by hand, offline, which showed each line with only its ad's title and
heading. How they were judged is in the data store's
`judgements/2026-0040-judging.md`. A line the rules made the job's
location is details, though its text is only a field's value.

The maintainer judged 214 of them, 16 as can't tell. Scored on the
rest, each flag's lines weighted back to all the held-back lines, as
most were drawn where the two disagree:

| Flag | Held-back lines | Rules | Word-count |
|---|---|---|---|
| `unmapped` | 30,097 | 37% | 46% |
| `header` | 4,700 | 50%, then 72% | 47% |
| `employer` | 8,312 | 78% | 58% |
| `wording` | 7,572 | 34%, 81% with D11 | 47%, 81% with D11 |
| all | 50,681 | 44%, then 47%, 54% with D11 | 48%, 53% with D11 |

About 50 lines a flag gives a margin of some 13 points a side. The
header's misses were mostly lines of terms left in the summary, which
the rules now put in the details. The wording's were list items under
a role heading, "Carry out routine servicing", which the rules place
as responsibilities and the maintainer judged role, against KINDS.md
as written: a question of the definition, not the rules. Such a line
fits both, so KINDS.md keeps it a responsibility, and a score counts
role or responsibilities for it as ambiguous, not wrong (2026-0040's
D11): 35 lines, and the figures "with D11".

`cmd/testscore` scored them so, from the run's lines, the test lines,
the judgements and any model's labels, in eight kinds or, with `-kinds
6`, in the six of [roadmap 2026-0079](changes/2026-0079-a-sieve-beside-the-chunker.md)'s
sieve, the role taking in the responsibilities and the requirements the
desirable ([KINDS.md](KINDS.md#six-kinds-for-the-sieve)).

In six kinds the rules place 59% of the flagged lines rightly, the
word-count classifier 62%, bge-small 74% and Qwen3.5 4B 79%, 5 to 9
points more than with D11.

**Labels from a local language model** (D2): `python/bin/label_lines.py`
asks a model kept in `models/` for each line's kind, giving it
[KINDS.md](KINDS.md) whole, with the line, its ad's title and its
heading, and reads the first of the eight kinds its answer names. It
reads lines as `cmd/lines` writes them, and nothing
leaves the machine. Every prompt opens with the same definitions, so
the model reads them once and starts each line from a copy of that
state: Gemma takes 4.2 s a line so, not 12.2 s, with the same labels
on the 30 lines run both ways; `--plain` reads each whole prompt.
`--mlx` runs a model converted for MLX, quantised to fit in memory, on
the same prompt: Gemma 4 E4B at 4 bits takes 0.3 s a line, and
Qwen3.5 9B 1.1 s. Its labels are checked before any trains on them:
40 of each kind, judged, at least 34 of 40 right. The models tried
first are Gemma 4 E2B and Qwen3.5 4B, both Apache 2.0, downloaded from
Hugging Face into `models/`:

```
HF_HUB_DISABLE_XET=1 python -c "from huggingface_hub import snapshot_download; snapshot_download('google/gemma-4-E2B-it', local_dir='models/gemma-4-E2B-it')"
python python/bin/label_lines.py models/gemma-4-E2B-it LINES OUT
```

`HF_HUB_DISABLE_XET=1` downloads the plain way: Hugging Face's newer
transfer stalled twice here. Its rate is per connection, so two
downloads at once go faster than one after the other.

`cmd/labelcheck` laid out a model's labels to be checked: from the
lines and the labels `label_lines.py` gave them, it drew 40 of each
kind the model gave, or all where there were fewer, mixed, and wrote a
page that showed each line with its label and asked whether it was
right, and if not, what the line was.

Two models were tried on the 214 judged test lines, with the prompt
fixed beforehand, and scored as the rules are: Qwen3.5 4B places 68%
of all the flagged lines rightly, 73% with D11, and Gemma 4 E2B 59%
and 64%, against the rules' 47% and 54% and the word-count
classifier's 48% and 53%. Qwen is better on every flag, though the
rules still place the header's lines best (72% against 63%). Its
weakest kind is the summary, 13 of 36 right. Qwen labelled D2's 1,000
lines, and 290 of them, 40 of each kind and all 10 desirable, were
judged: its summary, requirements, role and responsibilities pass, 36
to 39 of 40 right with D11, and so are kept to train on; its
boilerplate (33), benefits (28) and details (20) fail, and those kinds'
examples come from the rules' confident placements instead. Weighted
by how often it gave each kind, it places 79% of those lines rightly,
82% with D11, against the rules' 53% and 56%. On the 214 test lines,
which favour no model, Qwen3.5 4B is the best of five, 73% with D11,
against Gemma 4 E4B's 68%, Qwen3.5 2B's 67%, Gemma 4 E2B's 64% and the
4-bit Qwen3.5 9B's 63%. The desirable, which it gave too seldom to
check, takes the rules' examples too. Qwen3.5 4B at 4 bits under MLX
is 3 times as fast, 0.4 s a line, but places 71% with D11, and isn't
the model D2 checked, so the full model labels the training lines.

`cmd/trainset` gathered what the classifier learns from: up to 5,000 of
each kind of the lines the rules placed without a flag, drawn at random;
the flagged lines the model labelled, where the label was one of the
four kinds that passed; and the flagged lines judged by hand, with the
kind judged. No line of a held-back ad was taken, and a tenth of the
other ads, all of an ad's lines together, were kept aside to check the
classifier against as it trained. It wrote
`data/training/2026-0040/train.jsonl`.

`train_classifier.py` fine-tunes an encoder, such as
`BAAI/bge-small-en-v1.5` or `distilbert-base-uncased`, with a head for
the eight kinds, reading each line with its heading, as a pair. It
keeps the pass that places the most of the kept-aside lines rightly,
then places the test lines, writing labels as `label_lines.py` does, to
be scored the same way:

```
python python/bin/train_classifier.py BAAI/bge-small-en-v1.5 data/training/2026-0040/train.jsonl models/classifier-bge-small --test data/judgements/2026-0040-test-lines.jsonl
```

The training set, with Qwen's labels it was built from, is kept in the
private data store, `data/training/2026-0040/`, so that the model the
sieve uses can be trained again from it as it was.

Trained on 40,000 of the rules' lines, 19,305 of Qwen's labels and 286
judged, bge-small places 58% of the flagged test lines rightly, 65%
with D11, against the rules' 47% and 54%: it clears the bar.
DistilBERT, twice its size, places 56% and 62%, so bge-small is kept.
The gain is all on text under no known heading, 68% against the rules'
37%, as Qwen does; on the employer's, wording's and header's lines the
rules do as well or better. It calls too many lines the summary and too
few boilerplate, details or benefits, the kinds it saw only as the
rules' confident lines. On the CPU it places a line in 5.8 ms, so all
the flagged lines of the samples would take about 10 minutes, where the
chunker took 28 s: it ran on the lines the rules flagged, beside them,
not in their place. It ran only in Python at first. Trained on the
first 9,000 of the labels, it places 63% with D11, and on 29,000, 65%,
as on all of them: more of these labels don't pay.

The classifier runs from Go too
([roadmap 2026-0036](changes/2026-0036-the-models-tokenizer-in-go.md)),
with no Python: `python/bin/export_classifier.py` exports it to ONNX
(docs/SETUP.md has how), `internal/wordpiece` tokenizes a line and its
heading as bge-small's tokenizer does, the same as Python's token for
token on every one of the 55,978 pairs it would read, and
`internal/classifier` runs it with ONNX Runtime, giving Python's kinds
on every test line, the logits within 1.0e-5. The pairs run shortest
first, in batches of 8, so a batch is padded little: the 55,678 lines
the sieve leaves take 5 m 50 s on the CPU, against 15 m 30 s in
Python's order and batches, with bge-small; the sieve asks it of what
it leaves (2026-0040's step 7), MiniLM-L6 since roadmap 2026-0086.

## Improving it

Each program leaves tables in `data/` that say where its stage falls
short. Improving the pipeline is a loop over them:

1. **Measure:** `go run ./cmd/pipeline run claude/before`, every stage
   on the samples together (see [Before and after](#before-and-after)).
2. **Pick** the biggest gap: the table row with the most ads or text.
3. **Look** at it in the ads, in context, before deciding anything:
   `view/ads.md` has 20 of them, `cmd/heading-uses` every use of a
   heading, and `cmd/shape` one ad at every stage.
4. **Change one thing:** a phrase, a label, a rule, a threshold.
5. **Measure again,** as the run `claude/after`, and compare. Keep the
   change only if it helped and broke nothing. A change that fits one
   kind of job may harm another: to see a sample on its own, run the
   stage's program on it by hand.
6. **Pin it:** add a test case for what it settled, and update the
   figures in [What it measured](#what-it-measured).

### Questions, and where to look

All from the lab's folder, after a run (see
[Running it](#running-it)). The commands look at the run
`claude/before`, which these names choose; set them first, to the run
you want, and each command then runs as it stands:

```
r=data/runs/claude/before
ads=$r/ads.jsonl
```

**Which headings are worth working on?** The unmapped headings with the
most text under them:

```
sort -t$'\t' -k2,2nr $r/sections/unmapped.tsv | head -20
```

**What is this heading, really?** `cmd/heading-uses` shows every ad that
uses a heading: how it's spelt, what section comes before it, and the
first lines under it. Give it the heading's key (the third column of
`unmapped.tsv`), or the heading as written; this takes the biggest
from the table:

```
top=$(sort -t$'\t' -k2,2nr $r/sections/unmapped.tsv | head -1 | cut -f3)
go run ./cmd/heading-uses "$ads" "$top"
```

or one by name:

```
go run ./cmd/heading-uses "$ads" "please note"
```

**Which kind might an unmapped heading be?** `heading_suggest.py`
embeds every heading with `BAAI/bge-small-en-v1.5`, and has each
unmapped heading's ten nearest mapped ones vote for its kind, writing
the kind, its share of the votes and the three nearest to a file, in
`unmapped.tsv`'s order. Read it for phrases to add: about four in five
confident suggestions are right, but names of advertisers, slogans and
codes get a kind too
([roadmap 2026-0040](changes/2026-0040-sections-the-rules-cant-place-classified.md)):

```
python python/bin/heading_suggest.py $r suggested.tsv
awk -F'\t' 'NR == 1 || $3 >= 0.9' suggested.tsv | head -40
```

**Did a heading go to the wrong kind?** `disagree.tsv` lists headings
whose phrases point to more than one kind, with the kind that won:

```
head -20 $r/sections/disagree.tsv
```

**Is a plain line being taken for a heading?** `named.tsv` lists the
lines without cues that started a section because they're exactly a
phrase:

```
head -20 $r/sections/named.tsv
```

**Is something taken for a heading that isn't one?** Headings with
figures in are often times, steps or references:

```
awk -F'\t' 'NR > 1 && $2 ~ /[0-9]/' $r/headings/headings.tsv | head -20
```

**Is a field label missing?** Short unmapped headings ending in a colon
are candidates; `fields.tsv` has the labels already known, by use:

```
awk -F'\t' 'NR > 1 && $4 ~ /:$/ && split($3, w, " ") <= 2' $r/sections/unmapped.tsv | head -20
head -20 $r/headings/fields.tsv
```

**Why did an ad come out as it did?** Take its id (here the first from
`heading-uses`), and read it down the stages with `shape`: its HTML as
stored, its blocks with their cues, the role headings gave each part,
its sections and its chunks. The first stage where its shape goes wrong
is the one to change: a block split wrongly, say, or a heading judged
wrongly. `-stage` shows only the stages named:

```
id=$(go run ./cmd/heading-uses "$ads" "please note" | awk '$1 ~ /^[0-9]+$/ {print $1; exit}')
go run ./cmd/shape "$id"
go run ./cmd/shape -stage blocks,headings "$id"
```

It runs the code as it stands, so after a change it shows the change;
only the chunks' boilerplate comes from the run, as `chunk`'s does.

**Is a boilerplate verdict wrong?** Templates under three or more title
groups are worth a look, as footers filed under requirements end up
there:

```
awk -F'\t' '$5 == "template" && $1 >= 3' $r/boilerplate/repeated.tsv | cut -f1-4,6 | head -20
```

**Is boilerplate hiding in near-duplicates?** Texts that share their
opening but aren't word for word the same are variants of one text.
Compare how many openings and how many whole texts recur in five ads or
more; the difference is the near-duplicates:

```
jq -r '.sections[].parts[]? | select(.role == "text") | .text' $r/sections/ads.jsonl |
  awk 'NF >= 8' | cut -c1-50 | sort | uniq -c | sort -rn | awk '$1 >= 5' | head -20
```

### What to change

| What you found | What to change | Where |
|---|---|---|
| A heading whose words mean a kind | Add the phrase to that kind's rule; add the heading to `TestOf` | `internal/sections/headings.txt` |
| The wrong kind won | Move the winning kind's rule below the right one's, or make the phrase longer | `headings.txt` |
| A plain line wrongly taken by name | Make the phrase longer, or drop it | `headings.txt` |
| A field's label not known | Add it to `fieldLabels`; add a case to `TestRead` | `internal/headings/headings.go` |
| Text taken for a heading, or a heading missed | Change the rule (`headingShaped`, `MaxWords`, `MaxIntroWords`, `conjunctions`, `hasMoney`, `hasTimes`, `hasPattern`), or the grammars' rules they use (`clock`, `points`, `span`, `days`, `rota`, `shift`, `Figure`); add a case to `TestRead` | `internal/headings/headings.go`, `internal/grammars/grammars.go` |
| A wall split wrongly, or a heading run into one missed or taken wrongly | Change the rules (`abbreviations`, `phrased`, `opensSentence`, `opener`, `notInTitles`, `MinChars`); add a case to `TestSplit` or `TestRunIn`, with made-up text in the same shape | `internal/sentences/`, `internal/walls/walls.go` |
| A block split wrongly | Change the splitter; add a case to `TestSplit`, with made-up HTML in the same shape | `internal/blocks/blocks.go` |
| A boilerplate verdict wrong | Change a threshold (`MinWords`, `MinGroups`, `Widespread`), `footerWords`, or the rule; a job line taken for a footer may want an opening | `internal/boilerplate/boilerplate.go`, `internal/wording/openings.txt` |
| An advertiser's name as a heading | Nothing: it stays unmapped, and the guess places its text: as boilerplate, mostly | |
| A heading that introduces mixed things | Nothing: unmapped is its right place, and the guess places its text | |
| An unmapped section guessed wrongly | Map its heading, if a phrase will reach others; or change the guess's evidence | `headings.txt`, `internal/chunk/chunk.go` (`guess`) |

"Please note" is an example of the last: `heading-uses` shows it before
notices about applications, about sites and travel, and about working
hours, so no one kind fits it.

### Reading a round of chunks

Before each release the maintainer reads ads in their chunks (roadmap
[2026-0071](changes/2026-0071-a-review-loop-for-the-chunks.md)): the
pages `chunk -pages` builds, or `chunkd`'s, for the panel of 30 ads chosen to cover the shapes
ads come in and a few fresh ones, or the ads the work has met. A
finding says the ad, the line, where it is and where it should be. Each
is answered in the data store's `reviews/DATE/findings.jsonl`, one a
line: the round, the ad, the line, `is_in`, `should_be`, the fault, the
answer (`fix`, `idea`, or left), how, and the commit or id. The first
round, on 2026-12-04, had 14 findings, 11 fixed; the second, on
2026-12-08 and 9, 12, 11 fixed and one settled as 2026-0029's D1.

### Before and after

Keep a run from before a change:

```
go run ./cmd/pipeline run claude/before
```

Make the change, run again under another name, and compare:

```
go run ./cmd/pipeline run claude/after
go run ./cmd/pipeline compare claude/before claude/after
```

`compare` shows the summary lines whose figures moved, `-` before and
`+` after, and the headings the change mapped and those it unmapped,
with the most text first. If the two runs read different samples, as
when a new export has come in between, it says so first, as figures
then move for that too: run `claude/before` again. Newly unmapped headings
should be none, and newly mapped ones should all be right: a phrase can match more than was meant, as "the business" would
take "The business has a strong presence across:" to be company. Any
other table can be compared by hand, as in:

```
diff data/runs/claude/before/boilerplate/repeated.tsv data/runs/claude/after/boilerplate/repeated.tsv | head -20
```

and the views show the change in the ads themselves:

```
diff data/runs/claude/before/view/ads.md data/runs/claude/after/view/ads.md
```

Then run the tests (`test-all.sh`), and `go run ./cmd/pipeline run
latest`, so that `latest` shows where the pipeline now stands. For the
next change, run `claude/before` again.

## What it measured

On the three samples together, measured on 2026-10-27 with
`go run ./cmd/pipeline run latest`, and again on 2026-10-30, after
roadmap 2026-0024 kept the ads' layout and roadmap 2026-0005 split walls into
sentences, and on 2026-10-31, after roadmap 2026-0026 read italic as a cue,
where they moved a figure here:

| Sample | Ads | Leans towards |
|---|---:|---|
| `ads-20261024` | 2,000 | education: teaching, support staff |
| `ads-20261025` | 5,000 | vehicles: mobile technicians, mechanics |
| `ads-20261027` | 21,000 | not yet looked at by kind of job |
| together | 28,000 | 25,954 distinct |

The rules were tuned on the first sample, checked on the second
([record](changes/2026-0001-check-the-rules-on-a-second-sample.md)),
and hold on the third: how the text divides into sections moved by two
points at most from one sample to another, except for company.

A fourth sample, `ads-20261201`, of 1,597 ads, 357 of them in the other
three too and some of whose IDs are strings of letters, leans towards
management, care homes and office jobs. The rules hold on it, unchanged:
alone, headings of a known kind are 81% of heading uses, ads with every
heading known 64%, and text under unmapped headings 10%. The four
together, 29,597 ads, 27,094 distinct, move no figure below by more
than a point (boilerplate is 17.3%), so those stay the three samples'.

**Headings.** 88% of ads have at least one heading. Headings of a known
kind are 81% of heading uses; ads with every heading known, 61%; ads
with no section but the summary, 4%.

**Sections and boilerplate**, by share of all the ads' text:

| Section | Of the text | Of it, boilerplate |
|---|---:|---:|
| summary | 18% | 11% |
| role | 8% | 2% |
| responsibilities | 18% | 2% |
| requirements | 21% | 13% |
| desirable | 2% | 8% |
| benefits | 13% | 38% |
| company | 3% | 48% |
| apply | 3% | 58% |
| legal | 1% | 84% |
| details | 2% | 18% |
| unmapped | 10% | 25% |

Boilerplate is 17.4% of the text, and template for the job 3.5%, since
roadmap 2026-0050 kept an employer's own account of the role (17.8%
and 3.1% before); with
the company, apply and legal text that isn't boilerplate, about a fifth
of an ad probably needn't be embedded. That's a first answer to whether
retrieval can improve while embedding less. Word for word matching
alone found 15.8%: standard text with the ad's own title or place
written in, or a few words changed, is most of the rest
([record](changes/2026-0003-find-near-duplicate-boilerplate.md)).

**Chunks.** Over the same ads, by the chunker (`chunk.Of`, boilerplate
by the index), on 2026-10-27: 65.6% of an ad's tokens are embedded,
3.1% kept as metadata, 21.2% left out (benefits, company, apply, legal),
and 10.1% gathered in the boilerplate chunk, 2.8 points of it text under
unmapped headings the guess left out. On 2026-10-30, with each ad's
title a chunk and the company's text with the summary (`chunk.AdOf`,
boilerplate by the run's verdicts, as `chunk` reads them): 68.3%
embedded, 3.1% metadata, 17.8% left out (benefits, apply, legal), and
11.6% in the boilerplate chunk; company text is 3.3% of the tokens, and
half of it boilerplate. Of the unmapped text, 6.3 points
of an ad's tokens are placed by the guess, nearly all as the summary.
On 2026-12-04, over the four samples, the first review round's fixes
(roadmap 2026-0071) took the embedded share from 68.4% to 67.2%: a
heading that only names its chunk's kind, and a title written again,
no longer embedded. The benefits, embedded the same day (roadmap
2026-0072), took it to 80.8%.
By the sieve with the classifier (roadmap 2026-0079, 2026-0040), the
default since 2026-12-08 and the only way since the chunker was retired
(roadmap 2026-0111), on 2026-12-11: **81.3% of an ad's tokens
embedded, in 205,382 chunks**, with MiniLM-L6 as the classifier
(roadmap 2026-0086), and 82,491 facts listed, each once in its ad,
no sum that isn't the job's pay among them (roadmap 2026-0090, 2026-0108); 1,553
ads have no summary. On 2026-12-12 the facts read from the whole ad
came back (roadmap 2026-0119), every chunk's text unchanged, and the
wash-up after it listed each fact once by its values ("Full Time" and
"full-time" one): counted over that run, in all the chunks, 81,484
facts to 85,691, the checks 9,921 of them, remote 952 to 190, and a
salary said twice, plain and as basic, listed with its basis. (The
82,491 above was counted otherwise, and can't be repeated exactly.) On 2026-12-08 the sieve
took the embedded share from the chunker's 77.3% to 82.3%, as the
classifier places in the job's kinds most of the lines the sieve alone
left out. What each change since moved:

| Date | Change | Embedded | Chunks |
|---|---|---:|---:|
| 2026-12-08 | the sieve and classifier the default | 82.3% | 196,293 |
| 2026-12-08 | a heading only naming its chunk's kind left out | 81.4% | |
| 2026-12-08 | headings learned from the classifier's labels (2026-0081) | 81.3% | 196,315 |
| 2026-12-09 | pay described as a perk in the benefits (2026-0087) | 81.5% | |
| 2026-12-09 | a recruiter saying what it is, boilerplate | 81.4% | |
| 2026-12-09 | each heading in its lines' chunk (uncategorised 39% smaller) | 81.6% | |
| 2026-12-09 | every line of pay in the benefits (2026-0088) | 82.0% | 197,915 |
| 2026-12-09 | every field of pay there too | 82.5% | 200,569 |
| 2026-12-09 | prose past a heading's list no longer its heading's | 81.6% | 201,195 |
| 2026-12-09 | straplines split (2026-0089) | 81.5% | |
| 2026-12-09 | the role and requirements subheaded (2026-0080) | 81.4% | 201,635 |
| 2026-12-09 | codes and bold straplines no headings (2026-0042) | 81.5% | 202,117 |
| 2026-12-10 | MiniLM-L6 the classifier (2026-0086) | 81.5% | 202,081 |
| 2026-12-10 | the wash-up's fixes: a strapline's place, the desirable's verdicts | 81.5% | 202,073 |
| 2026-12-10 | the reading of the 2026-12-01 sample's run: closings, codes, cover, T&Cs boilerplate; facts once | 81.4% | 202,168 |
| 2026-12-10 | "Responsibilities" over a role that is only a list | 81.5% | 202,168 |
| 2026-12-10 | sums that aren't the job's pay out of the facts; hours and postcodes no longer pay (2026-0090) | | |
| 2026-12-10 | a heading that only names its kind left out (2026-0091) | 81.3% | 202,166 |
| 2026-12-10 | the role's prose found in the summary, and the summary in the role (2026-0098, 2026-0100) | 81.3% | 202,846 |
| 2026-12-10 | an employer's inclusion statement left out, a welcome of experience desirable (2026-0085) | 81.2% | 202,853 |
| 2026-12-10 | an agency's range of supply and permanent work left out, with its facts (2026-0101) | 81.1% | 202,741 |
| 2026-12-10 | roles and requirements opening with a list subheaded; repeats, headings naming only the advertiser, mottos and awards left out; training, what's required and benefits lists moved to their chunks (2026-0096, 2026-0103, 2026-0104, part of 2026-0099) | 80.8% | 203,702 |
| 2026-12-10 | lines introducing a list leave the summary with it; an empty summary takes the role's first prose; the maintainer's spot checks (2026-0099, 2026-0100) | 80.7% | 205,032 |
| 2026-12-10 | the wash-up: a line ending in a colon and its list move together or not at all; nothing tidied away vanishes | 80.7% | 205,055 |
| 2026-12-11 | what 2026-0097's samples turned up: who'd suit under an applying heading, the employer's setting, checks to pass, facts misread, other kinds under a benefits heading (2026-0105 to 2026-0109) | 81.3% | 205,360 |
| 2026-12-11 | the wash-up before v0.13.0: a fact's own place, checks offered or put to the candidate, a label after pay, "projects" narrowed, ranges of one period, offers told from duties under a benefits heading by the word after the first | 81.3% | 205,386 |
| 2026-12-11 | after v0.13.0: an agency working with an employer "to recruit a…" who's sought, not the pitch; facts still misread (2026-0110); the mini wash-up | 81.3% | 205,382 |
| 2026-12-16 | headings in plain text: found by how they stand in an ad with no markup, "&" read as "and", "+" and numbered lists (2026-0121) | 81.3% | 205,899 |

**How often the chunks are wrong**, judged blind by the maintainer on
2026-12-11 ([roadmap 2026-0097](changes/2026-0097-how-often-the-chunks-are-wrong.md)),
on random samples of the run at v0.12.0's code, each ad once, with 95%
intervals:

| Sample | Of | Wrong | 95% interval |
|---|---:|---:|---:|
| lines embedded that shouldn't be | 674,644 embedded | 10 of 99, 10% | 5.6% to 17.6% |
| the job's lines left out | 71,150 left out | 19 of 100, 19% | 12.5% to 27.8% |
| every line, either way, weighted | 745,794 | 10.9% | 5.5% to 16.4% |
| facts misread or not the job's | 82,506 facts | 5 of 100, 5% | 2.2% to 11.2% |

Of the lines rightly embedded, 15 of 99 more are in the wrong kind,
mostly the role taken for the summary, or the reverse, and lines of the
role or requirements under a benefits heading. What's left out wrongly
is mostly who'd suit the job under an applying heading, the employer's
setting under its "About" heading, and notices of what the candidate
must have or pass; what's embedded wrongly, mostly the employer's pitch
or a call to apply under a benefits heading. The Claude judge, judging
the same samples, finds the facts wrong in 16 of 100, 11 of its extra
misses wrong by the values read (a period after the figure not read, a
range read as one end): 5% is likely a floor. A reading round's finds
can be weighed against these: about 68,000 lines embedded that
shouldn't be, and about 13,500 of the job's lines left out. The
classifier, asked of the lines a known heading embedded, which it never
sees, calls 4,130 of 487,164 boilerplate with a probability of 0.6 or
more, but is right on only 26 of 100 of them, judged, so it doesn't
overrule a heading.

Measured again at v0.13.0, a fresh draw with a new seed (2026-12-11),
each line shown among the lines around it: 13% of the embedded lines
shouldn't be (7.8% to 21.0%), 18% of those left out are the job's
(11.7% to 26.7%), **13.5% of every line on the wrong side (7.4% to
19.5%)**, against v0.12.0's 10.9%. That's no measurable change: v0.13.0's
fixes moved about half a percent of lines, which samples of 100 can't
see. The facts: 6 of 100 wrong by the maintainer (2.8% to 12.5%); about
10 more are wrong by their line itself, checked, so about 16%, misreads
fixed since (roadmap 2026-0110). The maintainer and the Claude judge
differed on 41 of the 200 lines, and judging again with both verdicts
shown the maintainer kept his own on 24: on lines, the judge is a prompt
for a second look, not a measure, so the counts of 20 moved lines it
judged for 2026-0105 to 2026-0109, in their records, are its alone.

Boilerplate's thresholds are counts of title groups, which a larger
sample passes more easily, so boilerplate's share grows with the ads
read: 11.2% on a random 2,000 of them, 15.0% on 10,000, and 17.8% on
all three samples, before roadmap 2026-0050, about a point and a half
each time they double. What
more ads add is mostly boilerplate, found because more of each
advertiser's ads are seen, so the thresholds aren't scaled to the
number of ads
([record](changes/2026-0012-boilerplate-thresholds-scaled-to-the-ads-number.md)):
boilerplate figures compare only on the same ads, as `pipeline compare`
compares runs, and a batch added moves them.

## Decisions, and why

| Decision | Why |
|---|---|
| Rules before models | The lab's principle: the cheapest accurate technique first. Every stage so far is rules and data. |
| Go for the stages | Go is the lab's main language; Python is kept for what needs its machine-learning tools. |
| Evidence first, decisions later | Blocks record cues; headings decide. Each decision can be measured and changed alone. |
| The ad kept, its text cleaned, keys normalised | The ad as received is there to show and check against; the stages and search want text without symbols, structure in words; matching wants one form. |
| Phrases as data, canonical first | Synonyms are edited, not coded, in the format search engines use. |
| Legal's name isn't a phrase | In headings, "legal" is more often a job's field ("Legal Secretary") than a notice. |
| Rule order as ranking | Which kind wins is data too, changed by moving a line. |
| "Why" headings are benefits | They pitch the job to the reader, whatever words follow "why". |
| Unmapped and details sections | So what's left to map shows, and the job's terms are kept together for grammars. |
| Role apart from summary | What the job is, under "About the role", isn't the ad's opening or its introductions; both are embedded, but apart. |
| Title groups for advertisers | The ads don't say who placed them; different jobs is what makes text boilerplate. |
| Ties go to template | Keeping job text in an embedding is the safer mistake. |

## Known gaps

What the pipeline doesn't do yet. Each gap has an item in the
[roadmap](changes/ROADMAP.md), with a plan written to be picked up cold:
there, or, once work on it starts, in its
[change record](changes/README.md). When a gap is closed, its row here
and its item there go, in the same commit that finishes its record,
and the figures in [What it measured](#what-it-measured) are updated.

No gap is open now: 2026-0097's samples measured how often the chunks
are wrong, and what they turned up is fixed. A fresh draw, with a new
seed, will show the next.

## Words used here

| Word | Meaning |
|---|---|
| block | a paragraph, line or list, as a reader sees it |
| cue | what the markup says about text: heading tag, bold, italic, bold lead, a gap before it; and run in, from walls |
| part | a block or list item with its role |
| role | heading, field, repeat or text |
| wall | a paragraph or line over 400 characters, split into sentences |
| sentence | a wall's text up to a stop and a capital, as written |
| run-in heading | a heading run into the start of a sentence in a wall |
| key | the normalised form of text, for matching only |
| section | a heading and what follows it, up to the next |
| kind | what a section is: summary, requirements and the rest |
| phrase | a synonym in `headings.txt` |
| sample | one export's ads, as a `.jsonl` file in `data/ingestion/` |
| run | every stage on every sample together, kept in `data/runs/` under a name: `latest`, or one in `claude/` |
| title group | titles similar enough to be the same job |
| boilerplate | text repeated across different jobs, not about the job |
| template | text repeated across related jobs that does describe the job |
