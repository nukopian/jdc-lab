# Change records

How each planned change to the lab went: the plan as it was written,
then what happened. The [CHANGELOG](../../CHANGELOG.md) says what
changed, and links here; a record keeps the thinking behind it, for
anyone looking back, including whoever plans the next change. In the
lab, a change is often an experiment as much as a feature, and a
record suits both: what was measured, and what it showed, matter as
much as what shipped.

A change gets a record when it has a plan: a roadmap item that reaches
Now, or a task in `TODO.md` with steps. A planned change that's dropped
keeps its record, saying why, as dead ends are the history most worth
having. Small fixes don't need one.

## How a record is kept

- **It's opened when its item first has a question to settle, or when
  work starts.** When work starts, the plan moves here from the
  roadmap or `TODO.md`, and the roadmap's Now item shrinks to a
  paragraph and a link. `TODO.md` keeps only the next steps for a
  session.
- **The plan isn't edited once work starts.** What changed goes under
  What happened, so the record shows how the plan held up. A plan from
  the roadmap reads as the [roadmap](../../ROADMAP.md)'s opening says:
  its figures are from the first sample unless it says otherwise, and
  `RUN` stands for a run's name.
- **What happened is added as the work goes,** and finished when the
  change ships or is dropped, in the same commit. When it ships, the
  status says "shipped in v0.12.0", and the release names its version.
- **It's named for its id, then the change,** such as
  `2026-0002-stop-shift-times-passing-as-headings.md` for roadmap
  2026-0002. A roadmap item's id is its own, kept as its name in commits
  and the CHANGELOG; a `TODO.md` task with steps takes the next id from
  the roadmap's opening, in the same sequence, though it never appears
  there. Ids sort in the order items were added; the **Started:** line
  gives the date. Records opened before 2026-11-09 were named for the
  day work started and "r" and the item's number, and were renamed to
  their ids, a task's taking the next id in the order they were opened.
- **Its questions are settled before work starts,** numbered D1, D2
  and on under Decisions: unchecked while open, checked once settled,
  with the answer, the date and why, and summed up in a **Decisions:**
  line under the status.
- **It's public,** on `main` and in every release, like the rest of
  `docs/`, so nothing personal goes in it, and nothing from job ads
  beyond the figures and short phrases, such as headings, that
  [PIPELINE.md](../PIPELINE.md) gives.

## The template

```markdown
# 2026-0007. Title

**Status:** open | in progress | shipped in v0.12.0 | shipped in v0.3.4 | dropped

**Decisions:** D1 settled: the answer, in a few words. D2 open: the question, in a few words. | None.

**Origin:** roadmap 2026-0007 | a TODO task from grammar's session (grammar <commit>)

**Depends on:** 2026-0003, if anything

**Started:** 2026-10-26, in <commit>

**Finished:** 2026-10-27

## Decisions

- [x] **D1.** The question? The answer, on 2026-10-26, and why.
- [ ] **D2.** A question still open? The options, and the
  recommendation.

## The plan

The plan as it was when work started, word for word: Serves, What,
Why, What's known, Steps, Done when.

## What happened

- **Outcome:** against Done when.
- **Changes from the plan,** and why.
- **Measurements,** and how they were taken: the runs compared, and
  what moved.
- **Tried and reverted,** with the numbers.
- **What's left,** linked to its gap or roadmap item.
```

## Records

Newest first.

- [The sieve in a repository of its own](2026-0117-the-sieve-in-a-repository-of-its-own.md)
  (roadmap 2026-0117), in progress
- [Headings lost when an ad is pasted as plain text](2026-0121-headings-lost-in-plain-text.md)
  (a TODO task), shipped in v0.16.1
- [The cache, and the figures for deploying](2026-0116-the-cache-and-the-figures.md)
  (roadmap 2026-0116), shipped in v0.16.0
- [The image and the demo](2026-0115-the-image-and-the-demo.md)
  (roadmap 2026-0115), shipped in v0.16.0
- [sieved, the service](2026-0114-sieved-the-service.md)
  (roadmap 2026-0114), shipped in v0.16.0
- [The ad's own facts back in the sieve](2026-0119-the-ads-own-facts-back-in-the-sieve.md)
  (roadmap 2026-0119), shipped in v0.14.0
- [Facts as filters, on the sieve's facts](2026-0118-facts-as-filters-on-the-sieves-facts.md)
  (roadmap 2026-0118), shipped in v0.14.0
- [The sieve as a library](2026-0113-the-sieve-as-a-library.md)
  (roadmap 2026-0113), shipped in v0.15.0
- [The chunker retired](2026-0111-the-chunker-retired.md)
  (roadmap 2026-0111), shipped in v0.14.0
- [The service grown into a proof of concept](2026-0061-the-service-grown-into-a-proof-of-concept.md)
  (roadmap 2026-0061), split into 2026-0113 to 2026-0116
- [Lines of other kinds under a benefits heading](2026-0109-other-kinds-under-a-benefits-heading.md)
  (roadmap 2026-0109), shipped in v0.13.0
- [Facts the grammars misread](2026-0108-facts-the-grammars-misread.md)
  (roadmap 2026-0108), shipped in v0.13.0
- [Checks the candidate must pass, requirements](2026-0107-checks-the-candidate-must-pass.md)
  (roadmap 2026-0107), shipped in v0.13.0
- [The employer's setting kept under its "About" heading](2026-0106-the-employers-setting-under-its-about-heading.md)
  (roadmap 2026-0106), shipped in v0.13.0
- [Who'd suit the job, kept under an applying heading](2026-0105-whod-suit-under-an-applying-heading.md)
  (roadmap 2026-0105), shipped in v0.13.0
- [How often the chunks are wrong, measured](2026-0097-how-often-the-chunks-are-wrong.md)
  (roadmap 2026-0097), shipped in v0.13.0
- [Lines of other kinds stranded in the summary](2026-0099-lines-stranded-in-the-summary.md)
  (roadmap 2026-0099), shipped in v0.12.0
- [A sentence the ad says twice embedded once](2026-0096-a-sentence-the-ad-says-twice.md)
  (roadmap 2026-0096), shipped in v0.12.0
- [An agency's own lines in the requirements](2026-0103-an-agencys-own-lines.md)
  (roadmap 2026-0103), shipped in v0.12.0
- [Training the employer offers, in the role](2026-0104-training-the-employer-offers.md)
  (roadmap 2026-0104), shipped in v0.12.0
- [The agency and referral cues asked of every fact](2026-0101-the-agency-and-referral-cues-asked-of-every-fact.md)
  (roadmap 2026-0101), shipped in v0.12.0
- [An employer's inclusion statement, boilerplate](2026-0085-an-employers-inclusion-statement.md)
  (roadmap 2026-0085), shipped in v0.12.0
- [Pay that isn't the job's pay kept out of its facts](2026-0090-pay-that-isnt-the-jobs-pay.md)
  (roadmap 2026-0090), shipped in v0.12.0
- [The summary found in the role](2026-0100-the-summary-found-in-the-role.md)
  (roadmap 2026-0100), shipped in v0.12.0
- [The role's prose found in the summary](2026-0098-the-roles-prose-found-in-the-summary.md)
  (roadmap 2026-0098), shipped in v0.12.0
- [A heading that only names its kind replaced by the kind](2026-0091-a-heading-that-only-names-its-kind.md)
  (roadmap 2026-0091), shipped in v0.12.0
- [Codes and straplines aren't headings](2026-0042-codes-and-straplines-arent-headings.md)
  (roadmap 2026-0042), shipped in v0.11.0
- [Role and requirements split by their shape](2026-0080-role-and-requirements-subheaded.md)
  (roadmap 2026-0080), shipped in v0.11.0
- [Keep what label emoji mean, wherever they are](2026-0027-what-label-emoji-mean.md)
  (roadmap 2026-0027), shipped in v0.11.0
- [Straplines atop an ad split into their pieces](2026-0089-straplines-split-into-their-pieces.md)
  (roadmap 2026-0089), shipped in v0.11.0
- [A smaller model for the classifier](2026-0086-a-smaller-classifier.md)
  (roadmap 2026-0086), shipped in v0.11.0
- [Keywords and titles read as fields](2026-0029-keywords-and-titles-read-as-fields.md)
  (roadmap 2026-0029), shipped in v0.11.0
- [All pay in the benefits](2026-0088-all-pay-in-the-benefits.md)
  (roadmap 2026-0088), shipped in v0.11.0
- [Split inline lists into items](2026-0025-split-inline-lists-into-items.md)
  (roadmap 2026-0025), shipped in v0.10.0
- [Pay in the benefits](2026-0087-pay-in-the-benefits.md)
  (roadmap 2026-0087), shipped in v0.10.0
- [Rules learned from a model's labels](2026-0081-rules-learned-from-a-models-labels.md)
  (roadmap 2026-0081), shipped in v0.10.0
- [The model's tokenizer in Go](2026-0036-the-models-tokenizer-in-go.md)
  (roadmap 2026-0036), shipped in v0.10.0
- [A sieve beside the chunker](2026-0079-a-sieve-beside-the-chunker.md)
  (roadmap 2026-0079), shipped in v0.10.0
- [A normalised job description behind the ad as written](2026-0073-a-normalised-job-description.md)
  (roadmap 2026-0073), shipped in v0.10.0
- [Benefits embedded](2026-0072-benefits-embedded.md)
  (roadmap 2026-0072), shipped in v0.10.0
- [A review loop for the chunks](2026-0071-a-review-loop-for-the-chunks.md)
  (roadmap 2026-0071), shipped in v0.10.0
- [The setting kept from the company's text](2026-0053-the-setting-kept-from-the-companys-text.md)
  (roadmap 2026-0053), shipped in v0.9.0
- [Facts of this job read in boilerplate](2026-0052-facts-of-this-job-read-in-boilerplate.md)
  (roadmap 2026-0052), shipped in v0.9.0
- [Boilerplate judged sentence by sentence in mixed paragraphs](2026-0051-boilerplate-judged-sentence-by-sentence.md)
  (roadmap 2026-0051), dropped
- [A chunking service, and a page to try it](2026-0060-a-chunking-service-and-a-page-to-try-it.md)
  (roadmap 2026-0060), shipped in v0.9.0
- [An employer's own account of the role isn't boilerplate](2026-0050-an-employers-own-account-of-the-role.md)
  (roadmap 2026-0050), shipped in v0.9.0
- [Prose under a details heading embedded](2026-0070-prose-under-a-details-heading.md)
  (roadmap 2026-0070), shipped in v0.10.0
- [A sentence whose opening words are bold isn't under a heading](2026-0067-a-sentence-whose-opening-words-are-bold.md)
  (roadmap 2026-0067), shipped in v0.10.0
- [Base pay told from on-target earnings](2026-0066-base-pay-told-from-on-target-earnings.md)
  (roadmap 2026-0066), shipped in v0.9.1
- [Bold labels on benefit lines aren't headings](2026-0028-bold-labels-on-benefit-lines.md)
  (roadmap 2026-0028), shipped in v0.9.1
- [Remote read only where the job is worked from home](2026-0047-remote-read-only-where-its-from-home.md)
  (roadmap 2026-0047), shipped in v0.9.1
- [The checks a job requires, read as metadata](2026-0062-the-checks-a-job-requires.md)
  (roadmap 2026-0062), shipped in v0.9.1
- [A small local classifier as a second step](2026-0040-sections-the-rules-cant-place-classified.md)
  (roadmap 2026-0040), shipped in v0.10.0
- [Boilerplate's verdict checked](2026-0033-boilerplates-verdict-checked.md)
  (roadmap 2026-0033), shipped in v0.8.0
- [Metadata as filters in the retrieval test](2026-0034-metadata-as-filters-in-the-retrieval-test.md)
  (roadmap 2026-0034), shipped in v0.7.1
- [Boilerplate thresholds scaled to the ads' number](2026-0012-boilerplate-thresholds-scaled-to-the-ads-number.md)
  (roadmap 2026-0012), dropped
- [Boilerplate and view on several processors](2026-0045-boilerplate-and-view-on-several-processors.md)
  (roadmap 2026-0045), shipped in v0.7.1
- [A faster pipeline](2026-0059-a-faster-pipeline.md), shipped
  in v0.7.0
- [Checks in the fact grammars, with code assertions](2026-0058-checks-in-the-fact-grammars.md)
  (two TODO tasks), shipped in v0.6.4
- [Read facts only where they can be](2026-0043-read-facts-only-where-they-can-be.md)
  (roadmap 2026-0043), shipped in v0.6.1
- [Italic as a cue, like bold](2026-0026-italic-as-a-cue-like-bold.md)
  (roadmap 2026-0026), shipped in v0.6.1
- [Keep the layout an ad's text implies](2026-0024-keep-the-layout-an-ads-text-implies.md)
  (roadmap 2026-0024), shipped in v0.6.0
- [Split walls of text into sentences](2026-0005-split-walls-of-text-into-sentences.md)
  (roadmap 2026-0005), shipped in v0.6.0
- [Make boilerplate's verdict right](2026-0004-make-boilerplates-verdict-right.md)
  (roadmap 2026-0004), shipped in v0.5.2
- [Keep a list item's own blocks in the ad's order](2026-0017-a-list-items-own-blocks-in-order.md)
  (roadmap 2026-0017), shipped in v0.5.2
- [One set of grammars for facts and headings](2026-0022-one-set-of-grammars-for-facts-and-headings.md)
  (roadmap 2026-0022), shipped in v0.5.2
- [Map what's left](2026-0021-map-whats-left.md)
  (roadmap 2026-0021), shipped in v0.5.2
- [Check the paths read from grammar matches with CheckPath](2026-0057-check-match-paths-with-checkpath.md),
  shipped in v0.5.1
- [A chunker for any ad](2026-0018-a-chunker-for-any-ad.md)
  (roadmap 2026-0018), shipped in v0.5.0
- [Facts from the details, by grammar](2026-0007-facts-from-the-details.md)
  (roadmap 2026-0007), shipped in v0.5.0
- [Does it make search better? A first test](2026-0010-a-first-retrieval-test.md)
  (roadmap 2026-0010), shipped in v0.5.0
- [Find near-duplicate boilerplate](2026-0003-find-near-duplicate-boilerplate.md)
  (roadmap 2026-0003), shipped in v0.5.0
- [A readable view of chunked ads](2026-0016-a-readable-view-of-chunked-ads.md)
  (roadmap 2026-0016), shipped in v0.5.0
- [Try grammar's Overlap in sections.All, then take up grammar v0.3.2](2026-0056-try-overlap-and-take-up-grammar-v0.3.2.md),
  shipped in v0.3.5
- [Take up grammar v0.3.1, and read headings.txt with MapOnly](2026-0055-take-up-grammar-v0.3.1-and-read-headings-with-maponly.md),
  shipped in v0.3.5
- [Take up grammar v0.3.0 and scalar v0.6.0](2026-0054-take-up-grammar-v0.3.0-and-scalar-v0.6.0.md),
  shipped in v0.3.5
- [Check the rules on a second sample](2026-0001-check-the-rules-on-a-second-sample.md)
  (roadmap 2026-0001), shipped in v0.3.5
- [Stop shift times passing as headings](2026-0002-stop-shift-times-passing-as-headings.md)
  (roadmap 2026-0002), shipped in v0.4.0
