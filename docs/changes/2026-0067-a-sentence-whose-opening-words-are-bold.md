# 2026-0067. A sentence whose opening words are bold isn't under a heading

**Status:** shipped, unreleased

**Decisions:** D1 settled: no known kind, going on in lower case or after
a comma or semicolon. D2 settled: known kinds left. D3 settled: whole,
as text, where it is. D4 settled: judged off the tuning half.

**Origin:** roadmap 2026-0067

**Started:** 2026-12-01, in 1935347e81d68b41671de4ee02f1343168988e89

**Finished:** 2026-12-01

## Measured before the decisions

On 2026-12-01, over the four samples' 27,094 distinct ads. A line whose
bold opening has no mark after it, no colon, dash or bar, has its opening
read as a heading and the rest as its text 1,586 times, in 1,400 ads:

| Opening | Rest goes on | Times | Such as |
|---|---|---:|---|
| no known kind | in lower case | 697 | "**Build Recruitment** are working with an established …", "**Care Outlook** is an expanding care provider …" |
| no known kind | with "," or ";" | 36 | "**TeacherActive**, a trusted supply teaching agency, is looking for …" |
| no known kind | with a capital or a figure | 130 | "**Ready to join us?** Apply online today", "**Motivated** Driven to continuously improve" |
| no known kind | with a bracket or other mark | 42 | "**Full Stack Developer** (Python & React)" |
| a known kind | in lower case | 243 | "**Apply now** with your CV …" (165), "**Training will be provided** for the company's systems …" |
| a known kind | otherwise | 438 | "**Interested?** There's an easy route to apply …" |

The 733 of no known kind whose rest goes on in lower case, or after a
comma or semicolon, are in 694 ads; the rest's middle length is 24 words,
a sentence. 243 are an ad's first line, mostly an agency's name opening
its account of the job. Each now starts a section of no known kind,
guessed at alone, with the sentence as its only text.

## Decisions

- [x] **D1.** Which lines? Settled on 2026-12-01: those whose bold opening is of no
  known kind, and whose rest goes on in lower case, or after a comma or
  semicolon: a sentence whose first words happen to be bold. Not one
  that goes on with a capital, mostly a question or a phrase run into its
  answer, a heading; nor one with a bracket after it, mostly a title.
- [x] **D2.** An opening of a known kind ("**Apply now** with your CV")?
  Settled on 2026-12-01: left as it is. It starts a section of the right kind for
  its sentence, which as text would join whatever came before, often the
  requirements or benefits, and an apply line would be embedded with
  them.
- [x] **D3.** Where does the line go? Settled on 2026-12-01: whole, as text, in the
  section it's in, where its opening was; an ad's first line in the
  summary.
- [x] **D4.** How is it checked? Settled on 2026-12-01, as roadmap 2026-0028's was:
  half the ads, by a hash of their IDs, held back from tuning; from them,
  40 lines read whole, drawn by ad, judged, at least 34 rightly a
  sentence of the section they join; and 20 left as headings with no mark
  of no known kind, at least 15 rightly.

## The plan

**Serves:** structure

**What:** read a line whose bold opening, of no known kind, runs on into
its sentence, in lower case or after a comma or semicolon, as one line of
text in the section it's in, not a heading over the rest.

**Why:** 733 such openings, in 694 ads, each start a section of no known
kind, guessed at alone, with a sentence as its only text (see the
measurements above).

**What's known:** headings marks a heading split off a line's bold
opening (`lead`, from roadmap 2026-0028), and `sections.Joined` already
reads runs of them; it knows the kinds, which headings doesn't. So
`Joined` joins such an opening back to its rest, as text.

**Steps:**

1. Save a run before: `go run ./cmd/pipeline run claude/before-0067`.
2. Failing tests first, in made-up text: an agency's name opening its
   sentence, and an opening going on after a comma, are text in the
   section they're in, or the summary; an opening going on with a
   capital, with a bracket, or of a known kind, and a run of labels
   (2026-0028), stay as they are.
3. In `sections`, the joining.
4. Run again, `pipeline compare`, and chunk every ad: what moved.
5. D4's check, judged, kept in the private data store.
6. PIPELINE.md's Sections, the README, and the CHANGELOG.

**Done when** such lines are text in the section they're in, with tests
in made-up text; D4's checks pass; and a run against the one before
shows what moved.

## What happened

- **Outcome:** met. `sections.Joined` joins a heading split off a line's
  bold opening, of no known kind, back to the rest of its line where that
  goes on in lower case or after a comma or semicolon (`sentences`), as
  one line of text where it is. `TestDivideBoldOpenings` holds each shape
  in made-up text; written first, the three that change failed. One case
  of roadmap 2026-0028's test, two agency sentences with no mark after
  their names, now reads them as sentences, as this item means to.
- **D4, passed:** half the ads, by a hash of their IDs, were held back;
  the rule wasn't changed after it was written. Of 40 lines read whole,
  drawn by ad (seed 6701), 40 are rightly a sentence (34 needed); of 20
  openings left as headings (seed 6702), 17 rightly (15 needed). Judged by
  a judge that hadn't seen the rules. **The 3 missed:** "Please visit"
  and "To find out more take a look at our website" before a link, and an
  agency's name before "is acting as …", each going on with a capital or
  a bracket.
- **What the check didn't cover:** where a line lands, as D4 asked only
  whether it's a sentence. Of the 733 lines joined over every ad, by
  where their text sits in the chunks before and after: 406 embedded
  both times, 187 left out both times, 56 (751 words) left out before and
  embedded now, 30 (447 words) embedded before and left out now, mostly
  as boilerplate, an agency's opening; and 49 (1,293 words) embedded
  before, guessed as summary, and metadata now, as they join a details
  section ("Rate/Salary:", "Key Details", or a strapline read as one), and
  a details section's prose isn't embedded. That's older than this item,
  which only exposes these lines to it: idea 2026-0070, as Iain chose
  over keeping such openings as headings.
- **Measurements:** runs `claude/before-0067` and `claude/after-0067`:
  blocks unchanged; heading uses 95,476 to 94,657; ads with every heading
  known 16,729 to 17,127; 338 headings of no known kind are gone; ads
  over half boilerplate 2,047 to 2,043. Chunked, each with its own run's
  boilerplate index, 815 ads change: tokens under headings of no known
  kind 48,415 to 30,349, and embedded 307,766 to 305,012, as text guessed
  as summary joins benefits, details and apply.
- **Found on the way:** "NEED TO HAVE" and "NEED TO DO", seen by Iain in
  one ad, were headings of no known kind in 21 and 18 ads, and are now
  the requirements and the responsibilities (fixed apart, before this
  started).
- **What's left:** the 3 missed, and idea 2026-0070.
