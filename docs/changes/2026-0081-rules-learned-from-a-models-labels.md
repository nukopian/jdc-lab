# 2026-0081. Rules learned from a model's labels

**Status:** open

**Decisions:** D1 open: headings first, phrases later. D2 open: the bar
a heading must clear. D3 open: where the learned headings live. D4 open:
how they're reviewed. D5 open: how the result is measured.

**Origin:** roadmap 2026-0081, an idea added on 2026-12-08, promoted to
Next the same day when the maintainer asked whether the sieve could
place what the classifier does; taken up on 2026-12-08 to cut the
classifier's runtime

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

- [ ] **D1.** What's learned first? (a) Headings: a heading's lines all
  take the kind the classifier gives them; (b) phrases too, a line's
  opening words, as `internal/wording` has them; (c) a decision list over
  cheap features (a heading's words, position, prose or list, facts).
  Recommended: (a) now, as it's the simplest and the review is of a
  short list; (b) and (c) only if (a) leaves too much, each as an item
  of its own.
- [ ] **D2.** The bar a heading must clear to be proposed. Recommended:
  in 3 or more ads, over 5 or more lines, one kind at least 90% of them;
  283 headings, 6,895 lines. Fewer ads learn one advertiser's quirks;
  more leave too little to be worth it.
- [ ] **D3.** Where do the kept headings live? (a) In `headings.txt`, as
  phrases of their kind, for the sieve and the chunker alike, moving the
  sections stage's figures; (b) in a list of the sieve's own,
  `internal/sieve/learned.txt`, a heading's key and its kind, matched
  whole, read in the sieve's headings step, leaving the taxonomy and
  the chunker alone. Recommended: (b), as many are one advertiser's
  and the taxonomy should stay general; a heading that's a general
  phrase can be moved to `headings.txt` by hand.
- [ ] **D4.** How are they reviewed? Recommended: a page, as the judging
  pages are, a heading a row, with its proposed kind, its lines and ads,
  its share, and three of its lines; the maintainer keeps it, gives it
  another kind, or drops it, and the page downloads the answers. In the
  order of lines, so the first rows count most; any not reviewed aren't
  kept.
- [ ] **D5.** How is the result measured? Recommended: the judged test
  lines in six kinds no worse than 81%; the lines left for the classifier
  counted, and the time of `chunk` over every ad, before and after; and
  the lines whose kind changes from the classifier's, which should be
  few, as the rules copy its labels, but for the headings given another
  kind in review.
