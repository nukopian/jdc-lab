# 2026-0051. Boilerplate judged sentence by sentence in mixed paragraphs

**Status:** dropped

**Decisions:** D1 settled: dropped, as measured; the checks a job
requires go to roadmap 2026-0062, its facts stay with 2026-0052.

**Origin:** roadmap 2026-0051

**Started:** 2026-11-30

**Finished:** 2026-11-30

## Decisions

- [x] **D1.** Does judging a mixed paragraph sentence by sentence keep
  its job's sentences out of boilerplate? Settled on 2026-11-30: no, as
  measured below, so the item is dropped. The checks the mixed texts
  hold become roadmap 2026-0062, read as metadata by grammar; their
  facts stay with roadmap 2026-0052.

## The plan

**Serves:** structure

**What:** judge a repeated paragraph that mixes standard text with the
job's own terms sentence by sentence, as walls over 400 characters
already are, so the job's sentences keep their own verdict.

**Why:** roadmap 2026-0033 found an agency's standard paragraph with the
job's terms in it ("All pay rates quoted will be inclusive of … holiday
pay. This advert is for a temporary position.") judged whole, and taken
out of search whole: mixed texts were about one in ten of those judged
([record](2026-0033-boilerplates-verdict-checked.md)).

**Done when** a paragraph's sentences are judged on their own where
they're repeated less than the paragraph, with tests in made-up text;
roadmap 2026-0033's mixed texts lose their job sentences from
boilerplate; a run against the one before shows what else moved; and
PIPELINE.md says how.

## What happened

- **The mixed texts:** 39 of 2026-0033's 40 judged mixed texts are
  under `walls.MinChars` (400), so they're judged whole, never split.
  By characters, what's of the job in them is mostly checks every job
  of its kind requires (an enhanced DBS check, the right to work, being
  over 18), and then facts (a temporary or permanent position, pay
  quoted inclusive of holiday pay).
- **Simulated, not built:** the latest run's index built again with
  every paragraph of two sentences or more counted as a wall is, each
  sentence a text of its own beside the paragraph, and each sentence
  of a paragraph judged boilerplate asked its own verdict. Of those
  paragraphs' 4,333,033 characters, 17,008 would leave boilerplate
  (0.4%), 56 distinct sentences, many of them boilerplate too: a
  safeguarding statement, an equal opportunities line, "We have
  obtained authority from the client to advertise this position."
- **Why:** an agency's standard paragraph is repeated whole, so each of
  its sentences is repeated as often, by the same agency, in the same
  sections, and is judged as the paragraph is: "All candidates must
  undertake or have undertaken a valid enhanced Disclosure and Barring
  Service check" is under 78 groups of titles, found mostly elsewhere,
  as its paragraph is. A sentence repeated less, such as "This advert
  is for a temporary position.", isn't repeated enough to be judged on
  its own, and takes its paragraph's verdict, as a wall's sentences do.
  Either way the job's sentences stay boilerplate. What makes them
  worth keeping isn't how often they're repeated, but what they say.
- **So:** facts in them are roadmap 2026-0052's, read from sentences
  found as boilerplate into the details; and the checks a job requires
  are roadmap 2026-0062's, read by grammar as metadata, from all of an
  ad's text, boilerplate or not, since they're the same for every job
  of their kind and serve better as a filter than embedded.
