# 2026-0067. A sentence whose opening words are bold isn't under a heading

**Status:** open

**Decisions:** D1 open: which lines. D2 open: openings of a known kind.
D3 open: where the line goes. D4 open: how it's checked.

**Origin:** roadmap 2026-0067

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

- [ ] **D1.** Which lines? Recommended: those whose bold opening is of no
  known kind, and whose rest goes on in lower case, or after a comma or
  semicolon: a sentence whose first words happen to be bold. Not one
  that goes on with a capital, mostly a question or a phrase run into its
  answer, a heading; nor one with a bracket after it, mostly a title.
- [ ] **D2.** An opening of a known kind ("**Apply now** with your CV")?
  Recommended: left as it is. It starts a section of the right kind for
  its sentence, which as text would join whatever came before, often the
  requirements or benefits, and an apply line would be embedded with
  them.
- [ ] **D3.** Where does the line go? Recommended: whole, as text, in the
  section it's in, where its opening was; an ad's first line in the
  summary.
- [ ] **D4.** How is it checked? Recommended, as roadmap 2026-0028's was:
  half the ads, by a hash of their IDs, held back from tuning; from them,
  40 lines read whole, drawn by ad, judged, at least 34 rightly a
  sentence of the section they join; and 20 left as headings with no mark
  of no known kind, at least 15 rightly.

## The plan

Written when work starts.

## What happened

Nothing yet.
