# 2026-0070. Prose under a details heading embedded

**Status:** open

**Decisions:** D1 open: which lines. D2 open: where they go. D3 open:
boilerplate. D4 open: how it's checked.

**Origin:** roadmap 2026-0070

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

- [ ] **D1.** Which lines leave the details? Recommended: a line of a
  details section that's a sentence: at least 8 words, not a line of
  facts or a field. Its facts are still listed in the details.
- [ ] **D2.** Where do they go? Recommended: where their wording places
  them (`openings.txt`, as for lines of other sections: "Apply now …" to
  apply, "You will …" to responsibilities), and otherwise with the
  summary, embedded, as a guessed section's text is.
- [ ] **D3.** Boilerplate? Recommended: such a line is asked, as any
  embedded line is, and goes to the boilerplate chunk if it's found
  there: an agency's text repeated across its ads.
- [ ] **D4.** How is it checked? Recommended, as 2026-0067's was, with
  where the line lands judged too: half the ads held back by a hash of
  their IDs; from them, 40 lines moved, drawn by ad, at least 34 rightly
  in the chunk they're put in, or at least rightly embedded where it's the
  summary; and 20 lines left in the details, at least 15 rightly
  metadata.

## The plan

Written when work starts.

## What happened

Nothing yet.
