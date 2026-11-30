# 2026-0053. The setting kept from the company's text

**Status:** shipped, unreleased

**Decisions:** D1 settled: setting words, and no agency's or applying's
words, in text found mostly in company sections. D2 settled: in the
boilerplate stage. D3 settled: 40 texts that leave boilerplate judged,
30 of them about the job or mixed.

**Origin:** roadmap 2026-0053

**Started:** 2026-11-30, in 7d5d7852d4ce38a9cca84518353a8398a446a4db

**Finished:** 2026-11-30

## Decisions

- [x] **D1.** What tells an employer's account of its setting from
  self-promotion? Settled on 2026-11-30: a text found mostly in company
  sections that names a setting (a school, care home or nursery;
  pupils, learners, students, residents or patients; special education,
  SEN, SEMH, autism; children) and none of an agency's or applying's
  words (agency, recruit, candidate, safeguarding, employment business,
  apply, applicant) isn't boilerplate. Of roadmap 2026-0033's 450
  judged texts, 54 are found in company sections: 44 boilerplate, 5
  about the job, 5 mixed. The 4 that hold a setting are schools'
  ("specialist education for learners who need …"); setting words
  alone also find 4 agencies' texts, 15 times as many characters
  ("one of the UK's leading education recruitment agencies"); without
  an agency's words, they find the 4 and nothing else. That's a small
  base, so D3 checks it more than the sample can. Over the latest run,
  the rule matches 250 texts found as boilerplate in company sections,
  183,637 characters in embedded sections, 12% of that boilerplate's;
  25 read at random are mostly settings ("a specialist SEMH setting
  for young people aged 11-16", "a luxurious care home in Patchway"),
  with some self-promotion ("the largest and most accomplished
  organisation in our sector").
- [x] **D2.** In the boilerplate stage, or the chunker? Settled on
  2026-11-30: the boilerplate stage. The index counts the company
  sections a text is found in, and a setting found mostly there isn't
  boilerplate, so the view, `chunk`, `chunkd` and `boilerplate-check`
  agree, as roadmap 2026-0050's rules do. The chunker puts the
  company's text with the summary, so a setting kept is embedded there.
- [x] **D3.** How is it checked? Settled on 2026-11-30: 40 texts that
  leave boilerplate over the run, not in the judged sample, drawn at
  random, judged blind by roadmap 2026-0033's rules; accepted if at
  least 30 are about the job or mixed.

## The plan

**Serves:** structure

**What:** keep in the embeddings an employer's account of what it
provides, the kind of school, care or site the job is in, where
boilerplate's verdict takes it from the company's section.

**Why:** roadmap 2026-0033 found the setting ("specialist education for
learners who need …") among the text taken out of search, judged about
the job: a job seeker searching for a special school, or a care home,
searches for it
([record](2026-0033-boilerplates-verdict-checked.md)).
Telling a setting from self-promotion is the hard part.

**What's known:** see the Decisions.

**Steps:**

1. Save the run before: `go run ./cmd/pipeline run claude/before-0053`.
2. Failing tests, in made-up text: a school's and a care home's account
   of themselves, repeated in company sections across titles in
   different groups, are templates; an agency's account of its schools,
   and an employer's self-promotion, stay boilerplate; and setting words
   in text found mostly outside company sections change nothing.
3. D1 and D2 in `internal/boilerplate`.
4. Run again, `pipeline compare`, and `boilerplate-check` before and
   after: texts and characters that leave boilerplate.
5. The judged sample: which texts change verdict.
6. D3's 40 judged, kept in the private data store, shown to Iain first.
7. PIPELINE.md's Boilerplate, the README's figures, and the CHANGELOG.

**Done when** a rule tells a setting from self-promotion on roadmap
2026-0033's judged company texts, with tests; those judged about the
job stay embedded; D3's 40 pass; a run against the one before shows
what moved; and PIPELINE.md says how.

## What happened

- **Outcome:** partly met, shipped as Iain chose. A rule tells a
  setting from self-promotion, with tests, and passes a check off the
  sample. But it keeps none of roadmap 2026-0033's 4 judged settings,
  which the done-when asked for: they say what a place does ("we
  provide specialist education for learners who need …"), not what it
  is. That's left to roadmap 2026-0040, with the texts judged here as
  labelled data.
- **D1's rule failed D3:** built as settled, any text naming a setting
  without an agency's words, it freed 243 texts, 177,354 characters in
  embedded sections, company boilerplate going from 50% to 41%. Of 40
  drawn at random off the sample, 12 were about the job and 10 mixed,
  22 against the 30 needed: it kept a school's or care home's pitch as
  readily as its setting ("Our therapeutic, supportive and inclusive
  approach enables every pupil …", "Established in 1987, … a leading
  provider of residential care").
- **Narrowed, as Iain chose, and checked again:** drawn from those 40,
  a setting describes the place: what it is ("is a/an … school, care
  home, home, nursery, college, academy or setting", up to six words
  between), whom it serves by age ("for … pupils aged"), or its size
  ("28-bed", "2-form entry"). On the 40 it was drawn from, it keeps 12,
  all right, and misses 10. A pitch case joined the tests. Of 40 fresh
  texts it frees, drawn at random (seed 5353), not in either sample:
  28 about the job, 8 mixed, 4 boilerplate, 36, so it's accepted. Two
  of the 4 aren't settings by the rule but unrepeated sentences of a
  wall it keeps, which take the wall's verdict. Both checks, 80 texts,
  are kept in the private data store.
- **A bug found on the way:** the index's groups of texts alike didn't
  carry the new count of company sections, so 3 of the 4 judged
  settings, found by that key, stayed boilerplate with the broad rule
  too. `TestSettingAlikeInTheCompanysText` failed before the fix.
- **Measurements:** runs `claude/before-0053` and `claude/after-0053`:
  blocks, sections and view unchanged; boilerplate's share unchanged at
  the compare's precision (17.4%); company text found as boilerplate
  50% to 48%; ads over half boilerplate 2,026 to 1,995.
  `boilerplate-check` before and after: 85 texts leave boilerplate,
  37,116 characters, 36,605 embedded; none joins; none of the judged
  sample's texts changes verdict.
- **What's left:** a setting told by what a place does, roadmap
  2026-0040, and PIPELINE.md's Known gaps row says so.
