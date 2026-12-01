# 2026-0070. Prose under a details heading embedded

**Status:** shipped, unreleased

**Decisions:** D1 settled: sentences of 8 words or more, not facts or
fields. D2 settled: by their wording, else the summary. D3 settled: asked
of boilerplate. D4 settled: judged off the tuning half, where they land
too.

**Origin:** roadmap 2026-0070

**Started:** 2026-12-01, in 4628a1aba496b3bc9217feaf30ac7b2aa9ea2351

**Finished:** 2026-12-01

## Measured before the decisions

On 2026-12-01, over the latest run's 29,240 ads, chunked. A details
section's lines are metadata, so its prose is left out of the
embeddings. Lines of at least 12 words in details chunks, with three
lower-case words in a row, a rough mark of prose: 7,077 lines in 3,076
ads (10%), 172,138 words. By what made their section details: 5,313 a
heading ("Working Pattern", "Contract", "Key Details:", "Job Details",
"Hours & Flexibility:"), 328 a field over them, 158 a guess, and the
rest a line naming details exactly. By their words, roughly: 4,136 name
neither terms nor applying, mostly about the job ("Implement, test, and
debug software to ensure …", "The role will involve assisting on a marine
civil engineering project …"); 2,217 name terms of the job, hours, pay,
shifts or contract, some of them rightly details as sentences ("You will
work on a permanent rolling rota of three consecutive shifts …"); and
724 name applying ("If you are interested please telephone …").

Roadmap 2026-0067 moved 49 such lines there from the summary, which is
how this was found. Text in a details section isn't asked whether it's
boilerplate, as only embedded text is.

## Decisions

- [x] **D1.** Which lines leave the details? Settled on 2026-12-01: a line of a
  details section that's a sentence: at least 8 words, not a line of
  facts or a field. Its facts are still listed in the details.
- [x] **D2.** Where do they go? Settled on 2026-12-01: where their wording places
  them (`openings.txt`, as for lines of other sections: "Apply now …" to
  apply, "You will …" to responsibilities), and otherwise with the
  summary, embedded, as a guessed section's text is.
- [x] **D3.** Boilerplate? Settled on 2026-12-01: such a line is asked, as any
  embedded line is, and goes to the boilerplate chunk if it's found
  there: an agency's text repeated across its ads.
- [x] **D4.** How is it checked? Settled on 2026-12-01, as 2026-0067's was, with
  where the line lands judged too: half the ads held back by a hash of
  their IDs; from them, 40 lines moved, drawn by ad, at least 34 rightly
  in the chunk they're put in, or at least rightly embedded where it's the
  summary; and 20 lines left in the details, at least 15 rightly
  metadata.

## The plan

**Serves:** structure

**What:** take the sentences out of a details section, as the
chunker lists it, and embed them: where their wording places them, or
with the summary, unless they're found as boilerplate.

**Why:** 7,077 lines of prose in 3,076 ads, 172,138 words, are left out
of the embeddings as details, most of them about the job (see the
measurements above).

**What's known:** in `chunk.Of`, a details section's lines are kept in
its chunk, and its facts read from them; `takeWording` places a
summary's lines by `openings.txt`, and only embedded text is asked
whether it's boilerplate.

**Steps:**

1. Save a run before, and every ad chunked.
2. Failing tests first, in made-up text: in a details section, a
   sentence about the job goes to the summary, one worded as duties to
   the responsibilities, one about applying to apply, one found as
   boilerplate to the boilerplate; a field, a line of facts and a short
   line stay; and a moved sentence's facts are listed still.
3. In `internal/chunk`.
4. Chunk every ad again: lines moved, by where they land; tokens
   embedded; that nothing else moved.
5. D4's check, judged, kept in the private data store.
6. PIPELINE.md's Chunking, the README, and the CHANGELOG.

**Done when** such sentences are embedded or boilerplate, with tests in
made-up text; D4's checks pass; and what moved is counted.

## What happened

- **Outcome:** partly met, shipped as Iain chose: D4's check of the lines
  moved missed its bar, 31 right of 40 against 34; the lines left passed.
  In `chunk.Of`, a line of a details section that's a sentence (`prose`:
  `MinProseWords`, 8, or more, and not a line of facts) is asked whether
  it's boilerplate, then placed by its wording, as a summary's lines are,
  or else joins the summary, embedded; its facts are listed in the
  details still. `TestProseUnderDetails` holds each, in made-up text;
  written first, it failed on all but the facts.
- **D4:** half the ads, by a hash of their IDs, held back, and the rule
  not changed after; judged by a judge that hadn't seen the rules. Of 40
  lines moved, drawn by ad (seed 7001), 31 are right (34 needed); of 20
  left in the details (seed 7002), 20 rightly (15 needed).
- **The 9 wrong:** 4 about the job but in the wrong embedded chunk,
  mostly requirements with the summary ("a forklift licence", "would be
  beneficial"); 2 an agency's text with the summary, a notice and "send
  your CV to …", which are boilerplate; 2 terms of the job sent to the
  boilerplate, where it's commutable from and full-time or part-time,
  whose facts are listed still; and a list of search keywords with the
  summary. Before, all 9 were left out of search as details. None is
  fixed, to keep the sample a check.
- **Measurements:** over 29,240 ads, chunked before and after with the
  latest run's index, 3,050 change: 8,728 lines leave the details, 6,219
  to the summary, 1,705 to the boilerplate, 607 to the responsibilities,
  161 to the requirements and 36 to the benefits. Tokens embedded go from
  892,805 to 1,084,379 in those ads, and over every distinct ad from 67.2%
  to 68.4% of all tokens. No fact is lost or gained, by kind and value;
  in 266 ads a fact listed twice is listed once, or in the other of two
  spellings. Every pipeline stage is unchanged. Chunking takes under 1%
  longer.
- **What's left:** requirements placed by more of their wording, and an
  agency's text about applying found as boilerplate when it isn't
  repeated.
