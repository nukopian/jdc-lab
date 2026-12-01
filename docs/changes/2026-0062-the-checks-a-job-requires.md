# 2026-0062. The checks a job requires, read as metadata

**Status:** in progress

**Decisions:** D1 settled: eight checks. D2 settled: any mention, unless
its sentence says otherwise. D3 settled: held isn't told from willing to
get. D4 settled: no sponsorship is a value. D5 settled: all text. D6
settled: 40 ads by ad, the 20 commonest sentences, and 20 missed.

**Origin:** roadmap 2026-0062

**Started:** 2026-12-01, in 3db0edf21dba517d59736d9cb2f20884029ba9e4

## Measured before the decisions

On 2026-12-01, over the four samples' 27,094 distinct ads, chunked, by
the words each check is named by, a mention and not yet a requirement:

| Check | Ads | Of those, none in embedded text |
|---|---:|---:|
| DBS, or its kin (PVG, AccessNI) | 4,681 (17.3%) | 2,612 |
| right to work, or sponsorship | 2,777 (10.2%) | 1,292 |
| references | 1,515 (5.6%) | 973 |
| the safeguarding guidance for schools | 764 (2.8%) | 696 |
| online search | 666 (2.5%) | 633 |
| security clearance | 659 (2.4%) | 133 |
| criminal record, pre-employment checks | 523 (1.9%) | 318 |
| age | 360 (1.3%) | 124 |
| health | 333 (1.2%) | 192 |
| barred list | 232 (0.9%) | 192 |
| drug and alcohol test | 145 (0.5%) | 69 |
| overseas police check | 130 (0.5%) | 88 |
| credit check | 33 (0.1%) | 7 |

7,438 ads (27%) mention at least one. Read by eye, the mentions that
aren't requirements are the job's own work ("assist with credit
checks", "manage pre-employment screening"), a benefit ("health
checks"), knowledge asked for ("good understanding" of the guidance),
pupils' ages and "over 25 years of experience" read as an age, and a
heading over a notice, such as one that names DBS in 472 ads. Others are
conditional: "may involve an enhanced DBS check … depending on the
role", in 394 ads, and "overseas police clearances (if applicable)", in
67. A few sentences are repeated in hundreds of ads.

## Decisions

- [x] **D1.** Which checks are read? Settled on 2026-12-01: DBS (with its level,
  basic, standard or enhanced, and PVG and AccessNI beside it), barred
  list, right to work, references, security clearance (with its level),
  minimum age, overseas police check, and drug and alcohol test. Not
  the safeguarding guidance or online searches, which are notices of how
  an employer recruits, nor health or credit checks, whose mentions are
  nearly all something else, nor criminal records, which a DBS check
  mostly restates.
- [x] **D2.** What makes a mention a requirement? Settled on 2026-12-01: any
  mention, unless its sentence makes it the job's work (carrying out or
  managing checks), a benefit, knowledge, or conditional ("may",
  "depending on the role", "if applicable"). Most mentions are
  requirements, so turning down the rest takes fewer rules than finding
  each way of asking.
- [x] **D3.** Is a check already held told from one the candidate must
  be willing to get ("hold, or be willing to obtain")? Settled on 2026-12-01: no.
  The job requires it either way; it's a value to add if search wants it.
- [x] **D4.** Is sponsorship a value of its own? "No sponsorship
  available" says more than right to work does, and is what some job
  seekers would filter by. Settled on 2026-12-01: yes, "sponsorship: no" where an
  ad says it isn't offered, beside right to work.
- [x] **D5.** Which text is read? Settled on 2026-12-01: all of it, boilerplate,
  legal and applying too, where other facts aren't read, as half the
  mentions are only there, and a check an agency's notice asks of every
  candidate is asked of this job's.
- [x] **D6.** How is it checked? Roadmap 2026-0052's check drew
  distinct sentences, so one wrong sentence repeated in 506 ads didn't
  show. Settled on 2026-12-01, judged blind: 40 ads drawn at random from those with
  a check read, by ad, so a repeated sentence weighs as it does in
  search, with at least 34 whose every check is right; the 20 sentences
  read in most ads, each judged, with none wrong; and, for what's missed,
  20 ads that mention a check and have none read, with at least 15
  rightly so.

## The plan

**Serves:** metadata

**What:** read the checks an ad says its job requires, as values in its
details, from all of its text.

**Why:** they're most of what's of the job in the paragraphs roadmap
2026-0033 judged mixed, which boilerplate's verdict takes out of search
whole, and a check is the same for every job of its kind, so it serves
search better as a filter than embedded.

**What's known:** the measurements above. In `facts.Find`, a check would
make "Enhanced DBS required" a line of facts, and move it out of the
embedded requirements; so checks are read apart, and only add facts to
the details: no chunk's text, kind or tokens may change.

**Steps:**

1. Save the run before, and every ad chunked by `chunk -json`.
2. A grammar, `Check`, in `internal/grammars`, for what names each
   check, and `facts.Checks` to read a sentence's, with the cues that
   turn one down (D2): the job's work, a benefit, knowledge, a condition,
   something only desirable, or a negation. Failing tests first, in
   made-up text, for each check and each cue.
3. `internal/chunk` reads the checks of every section's text, sentence
   by sentence, and lists each once in the details, a DBS check with no
   level giving way to one with.
4. Chunk every ad again: the checks read, by kind; that nothing else
   moved; and the time it takes.
5. D6's samples, drawn before any is looked at, judged blind, and kept
   in the private data store.
6. PIPELINE.md's Facts and Known gaps, the README, and the CHANGELOG.

**Done when** the checks are read as values, with tests in made-up text;
D6's samples pass; the ads each check is read in are counted; and
PIPELINE.md's Facts says how.

## What happened

Nothing yet.
