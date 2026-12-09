# 2026-0081. Rules learned from a model's labels

**Status:** shipped, unreleased

**Decisions:** D1 settled: headings first. D2 settled: 3 or more ads, 5
or more lines, one kind 90%. D3 settled: the sieve's own list, behind an
option. D4 settled: a page to review them. D5 settled: the test lines no
worse, the lines left and the time counted.

**Origin:** roadmap 2026-0081, an idea added on 2026-12-08, promoted to
Next the same day when the maintainer asked whether the sieve could
place what the classifier does; taken up on 2026-12-08 to cut the
classifier's runtime

**Started:** 2026-12-08, in the commit that settles D1 to D5

**Finished:** 2026-12-08

## Why

Since 2026-12-08 the sieve, with the six-kind classifier placing what
its rules leave, is the default (2026-0079, 2026-0040). It places the
hardest lines far better than the rules alone, 81% of the judged test
lines against 59%, but over every ad of the samples `chunk` takes
6 m 26 s, against the chunker's 28 s, about 5½ minutes of it the
classifier. The maintainer is wary of that. Faster ways to run the
model were measured first, on 10,000 of the lines the sieve leaves, and
none pays:

| Tried | Lines a second | Kinds changed |
|---|---|---|
| the default: one session, batches of 8 | 223 | |
| 2 to 8 sessions at once | 209 to 249 | 0 |
| Core ML (GPU, Neural Engine) | fails on this model, in every mode | |
| 8-bit quantization (2026-0083, dropped) | 414 | 6.6%; the test lines 75% against 79% |

What's left is to give it less to do. A rule costs nothing at run time
and can be read and corrected, where the model can't: a heading whose
lines the classifier places in one kind nearly always can be a rule of
the sieve's, its cost paid once, offline. The classifier stays for what
no rule settles. A smaller model is 2026-0086, if this isn't enough.

## What's known

- Of the 66,445 lines the classifier is asked in a run, 46,538 are
  under a heading. Of the headings over five or more of those lines
  whose lines it puts in one kind at least 90% of the time, there are
  1,029, over 13,335 lines; but 586 of them are in one ad only, and a
  rule learned from one ad won't fire again. In 3 or more ads: 283
  headings, 6,895 lines (about a tenth of what the classifier is
  asked); in 5 or more, 172 and 5,240; in 10 or more, 55 and 3,318.
- By kind, of the 1,029: the role 527, the requirements 274, the summary
  148, boilerplate 42, the benefits 29, the details 9.
- The labels have the classifier's mistakes. "Our Values", over 470
  lines in 84 ads, it puts in the summary 90% of the time, where the
  sieve's rules would call an employer's values its pitch, boilerplate;
  "About the School", 609 lines in 156 ads, the summary, though the
  headings list has it as the company's. A learned heading is only as
  good as its review.
- The headings list, `internal/sections/headings.txt`, is the lab's
  taxonomy of section headings: what it holds changes the sections
  stage, the chunker and every figure PIPELINE.md gives of headings
  known. Many learned headings are one advertiser's own ("A Different
  Kind of RAC Role:", "Opportunities in the East of England").
- How the classifier labels a run's lines is `lines -sieve`'s output:
  each line it placed has "the classifier (2026-0040)" in its rule.

## Decisions

- [x] **D1.** What's learned first? (a) Headings: a heading's lines all
  take the kind the classifier gives them; (b) phrases too, a line's
  opening words, as `internal/wording` has them; (c) a decision list over
  cheap features (a heading's words, position, prose or list, facts).
  Recommended: (a) now, as it's the simplest and the review is of a
  short list; (b) and (c) only if (a) leaves too much, each as an item
  of its own.
  **Settled:** As recommended, on 2026-12-08: headings first.
- [x] **D2.** The bar a heading must clear to be proposed. Recommended:
  in 3 or more ads, over 5 or more lines, one kind at least 90% of them;
  283 headings, 6,895 lines. Fewer ads learn one advertiser's quirks;
  more leave too little to be worth it.
  **Settled:** As recommended, on 2026-12-08.
- [x] **D3.** Where do the kept headings live? (a) In `headings.txt`, as
  phrases of their kind, for the sieve and the chunker alike, moving the
  sections stage's figures; (b) in a list of the sieve's own,
  `internal/sieve/learned.txt`, a heading's key and its kind, matched
  whole, read in the sieve's headings step, leaving the taxonomy and
  the chunker alone. Recommended: (b), as many are one advertiser's
  and the taxonomy should stay general; a heading that's a general
  phrase can be moved to `headings.txt` by hand.
  **Settled:** (b), as recommended, on 2026-12-08, with the
  maintainer's proviso that the lab can come back from it if it
  doesn't work out: the list is read only when `sieve.Options` asks
  for it, so that turning it off, or deleting the file, undoes the
  item, and nothing else (the taxonomy, the chunker) changes.
- [x] **D4.** How are they reviewed? Recommended: a page, as the judging
  pages are, a heading a row, with its proposed kind, its lines and ads,
  its share, and three of its lines; the maintainer keeps it, gives it
  another kind, or drops it, and the page downloads the answers. In the
  order of lines, so the first rows count most; any not reviewed aren't
  kept.
  **Settled:** As recommended, on 2026-12-08.
- [x] **D5.** How is the result measured? Recommended: the judged test
  lines in six kinds no worse than 81%; the lines left for the classifier
  counted, and the time of `chunk` over every ad, before and after; and
  the lines whose kind changes from the classifier's, which should be
  few, as the rules copy its labels, but for the headings given another
  kind in review.
  **Settled:** As recommended, on 2026-12-08; and if the measures
  don't hold, the option stays off and the record says why (D3's
  proviso).

## The plan

**Serves:** taxonomies

**What:** headings the classifier places one way, proposed from a run,
reviewed by the maintainer, and those kept read by the sieve as rules,
behind an option, so that the classifier is asked of fewer lines.

**Steps:**

1. `cmd/headingrules`: from `lines -sieve`'s output, the headings over
   the lines the classifier placed that clear D2's bar, each with its
   proposed kind, its counts and three of its lines, laid out to review
   on a page (`internal/judgepage`, as the judging pages are), in the
   order of lines; and, given the review's answers, the kept headings
   written to `internal/sieve/learned.txt`, a heading's key and its
   kind a line.
2. The maintainer reviews them.
3. `sieve.Options.Learned`: a line no step placed, or a job's line, under
   a heading of the list takes the heading's kind, before the
   classifier (a job's line never boilerplate, D4 of 2026-0079), with a
   rule of its own; `-learned` on the programs that place lines.
4. D5's measures, with the list and without; if they hold, the option
   on by default, its switch kept to come back from it.

**Done when** the headings are reviewed, the kept ones in the sieve
behind its option, D5's measures in this record, and the option on by
default or the record saying why not.

## What happened

- **Step 1, on 2026-12-08:** `cmd/headingrules` proposes the headings
  from `lines -sieve`'s output (`sieve.Propose`) and lays them out to
  review; with `-keep`, it writes those kept to
  `internal/sieve/learned.txt`, empty until the review.
  `sieve.Options.Learned`, and `-learned` on `chunk` and `lines`, place a
  line no step placed, or a job's line (never as boilerplate), under a
  learned heading before the classifier is asked; off by default. From
  the run with today's fixes: 283 headings over 6,896 lines proposed;
  the summary 87, the role 93, the requirements 54, boilerplate 33, the
  benefits 9, the details 7. Some are company headings in
  `headings.txt` ("About the School", 609 lines in 156 ads): the
  company's rule places the employer's own prose and its setting, and
  leaves the rest, such as "Students benefit from small class sizes…",
  to the classifier, which calls 514 of them the summary; a learned
  heading takes only those left.
- **Step 2, the review, on 2026-12-08.** The maintainer reviewed the
  first 180 of the 283, most lines first, which cover 6,193 of the
  6,896 lines, and stopped there, as it took long and the rest average
  about 10 lines each. He kept 177 and dropped 3, and gave 54 another
  kind than the classifier's: "Our Values" (470 lines) and "About the
  client" boilerplate, not the summary; "Service User Interests" (179)
  and "How Will You Make a Difference?" the summary, not the role;
  "IR35 status:" and "Phone:" boilerplate. The corrections grew with the
  smaller headings: 24 of the first 100, 17 of the next 50, 13 of the
  last 30. Unreviewed headings aren't kept (D4).
- **Steps 3 and 4, measured, on 2026-12-08** (D5), over every ad, the
  machine otherwise idle:

  | | without | with the 177 headings |
  |---|---|---|
  | lines the classifier is asked | 66,441 | 60,300 |
  | lines placed by a learned heading | | 6,141 |
  | of them, in another kind than the classifier's | | 1,664 |
  | `lines -sieve` | 5 m 17 s | 5 m 3 s |
  | `chunk` over every ad | | 5 m 7 s |
  | the test lines, six kinds | 81% | 80% |
  | embedded share | 81.4% | 81.3% |

  With the first 100 headings: 61,354 lines asked, 80%; with 150,
  60,626, 80%, and `lines -sieve` 5 m 8 s against 5 m 17 s.
  The 1,664 lines moved: 755 from the summary to boilerplate, 516 from
  the role to the summary, 118 from the role to boilerplate, and fewer
  others. On the test lines it's a line each way: "Strictly no
  agencies" under "Our Values", judged boilerplate, now right; "It's an
  opportunity to shape the lives of children…" under "Make a Lasting
  Difference", judged the role on the test set, now the summary, as the
  maintainer reviewed its heading. The unmapped lines weigh more, so
  81% becomes 80%.
- **Outcome:** against Done when, the headings are reviewed (180 of 283,
  90% of their lines), the kept ones are in the sieve, D5's measures are
  above, and the option is on by default, the maintainer's choice, for
  the corrections, not the speed: the runtime aim isn't met, as the
  classifier asked of 9% fewer lines runs only 4% quicker, since it runs
  each repeated line once already (2026-0040's record), and many of the
  learned headings' lines are repeats ("About the School" in 156 ads).
  The test lines hold within a line. `-learned=false` on `chunk`,
  `lines`, `chunkd`, `view` and `pipeline run` turns the list off, and
  deleting `internal/sieve/learned.txt`'s lines undoes the item (D3's
  proviso). The runtime is left to 2026-0086, a smaller model.
- **Moved to the private data store, on 2026-12-09.** The wash-up found
  the kept list named two people and about a dozen advertisers, the
  headings ads used, in a public file. It's now
  `data/learned/headings.txt` in the store, read at run time
  (`sieve.LoadLearned`); a clone without the store places without it,
  saying so. `develop`'s history was rewritten to drop those headings
  from the file as it was. Proposing now refuses a run placed by learned
  headings, whose lines the classifier never sees, and `-keep` adds to
  the headings kept before rather than replacing them.
