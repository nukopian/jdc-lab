# 2026-0071. A review loop for the chunks

**Status:** shipped, unreleased

**Decisions:** D1 settled: a fixed panel of about 30 ads, and 10 fresh
each round. D2 settled: notes in a file first, marking on the page
later. D3 settled: a round before every release, and whenever asked.
D4 settled: the first round before the next release. D5 settled:
findings kept as labelled examples, whatever made the chunks.

**Origin:** roadmap 2026-0071

**Started:** 2026-12-04

**Finished:** 2026-12-09

## Decisions

- [x] **D1.** Which ads are read? Settled on 2026-12-04: a fixed panel
  of about 30, chosen to cover the shapes ads come in (walls of text, no
  headings, sections of no known kind, an agency's, each sample), so
  that one round can be compared with the last; and 10 fresh ads each
  round, drawn by a hash of their IDs and the round's date, so that the
  rules aren't tuned to the panel alone.
- [x] **D2.** How is what's seen written down? Settled on 2026-12-04: in
  a notes file in the private data store, as it quotes the ads: for each
  finding, the ad, the line, where it is and where it should be. A mark
  made on the chunking service's page, writing the same file, comes
  later, once the routine has proved itself.
- [x] **D3.** When? Settled on 2026-12-04: a round before every
  release, as part of its wash-up, so that a release ships chunks a
  person has read; and a round whenever the maintainer asks for one.
  Time-boxed: one session to read, one to answer.
- [x] **D4.** Is the first round before the next release? Settled on
  2026-12-04: yes, so the release ships chunks that have been read, and
  the round tries the routine on what 2026-0067 and 2026-0070 changed.
- [x] **D5.** Does it last past rules? Settled on 2026-12-04: models and
  training are likely to come (2026-0040), so each finding is kept as a
  labelled example as well as a note: the line, the chunk it's in, the
  chunk it should be in, and what became of it, in JSON Lines, as the
  judged samples are. The review reads the chunks, not how they were
  made, so a model's chunks are read the same way as the rules', and
  the findings become a set to train on, or to score a model and the
  rules alike, beside the judged samples.

## The plan

**Serves:** structure

**What:** a routine for reading the chunks by hand, saying what's
missed or in the wrong chunk, and answering each finding: fixed,
made an idea, or left, and why.

**Why:** each item's own check judges a sample of what it changed, but
nothing reads whole ads for what no item has looked at. A person reading
the chunks finds what the counts don't.

**What's known:** `chunk -pages` builds an ad's page, before and after
chunking, with why each chunk is where it is, and the data store's
`pages/` holds a dozen, listed with why in `pages/ads.tsv`. Judged
samples live in the store's `judgements/`, one verdict a line, with the
rules they were judged by beside them. `pipeline compare` shows what a
change moved between two runs.

**Steps:**

1. Choose the panel: about 30 ads across the shapes and samples, the
   dozen in `pages/` among them, each listed with why it's there.
2. Build the round's pages: the panel and 10 fresh ads, from the latest
   run, with an index that says which is which.
3. The maintainer reads them, and writes `reviews/DATE/notes.md` in the
   data store: for each finding, the ad, the line, where it is, and
   where it should be.
4. Answer each finding: reproduce it, count it across every ad, and
   write it to `reviews/DATE/findings.jsonl` as a labelled example
   (D5). A cheap, common fix is made at once, with a failing test first
   and a run before and after; anything bigger becomes an idea, with
   its count. What became of each, fixed in a commit, an idea's id, or
   left and why, goes in the same line.
5. Write the routine down: a step in docs/MAINTAINING.md's releases,
   beside the wash-up, and how to read a round in docs/PIPELINE.md.

**Done when** the first round has been read and every finding answered,
and the routine is written down, so that the next round needs no
planning.

## What happened

- **Steps 1 and 2, on 2026-12-04.** The panel is 30 ads: the dozen in
  the data store's `pages/`, all from the first sample, with what
  `pages/` said of each when it was chosen, as some of it is out of
  date; and 18 from the other three samples, one for each shape asked
  of each: no heading found, a wall of text, a section placed by the
  guess, text the guess left out, an agency's notice in the
  boilerplate, sentences taken out of a details section, lines placed
  by their wording, on-target pay, remote or hybrid work, the checks a
  job requires, and a typical ad, every heading known. Each is chosen
  from every ad of its sample with the shape, of 250 to 1,200 tokens,
  by the lowest hash of its ID, so the choice can be made again. The
  ten fresh ads are those with the lowest hash of their ID and the
  round's date, from every ad not in the panel. The round's 40 pages
  are built by `chunk -pages` from its list, with a notes file to fill
  in beside them.
- **Step 4, the first ad's findings, on 2026-12-04.** The maintainer
  read one ad, a welder's, wrote four findings, and asked for them to be
  fixed at once, to see how the fixes land on the other ads before
  reading them. Each was found across the samples, and fixed, with a
  failing test first and every ad chunked before and after:
  - "Temporary" read as a work pattern from "temporary fencing": 797
    ads read it only from a thing, 577 of them from one line,
    "In-depth repairs, not roadside temporary fixes". The pattern
    grammar skips "temporary" before such a thing.
  - "Click APPLY now!" and a line on GDPR among the benefits: lines
    about applying and notices have openings now, which move them out
    of the benefits, 1,713 lines, and out of the summary, 379.
  - The title again as the summary's first line: 9,022 ads.
  - "Requirements" as the requirements' first line: the maintainer chose
    to leave out of a chunk's text every heading that is wholly a
    phrase of `headings.txt`, keeping "Essential" and "Desirable", over
    the sub-lists; nine names of sections became phrases, among them
    "Key Responsibilities", the second commonest heading.

  An ad's embedded text went from 68.4% of its tokens to 67.2%, in
  25,957 ads; `pipeline compare` showed only the new phrases moving
  the sections: 541 more lines starting the section they name, and one
  more heading run into a wall.
- **Tried and reverted.** Asking the benefits whether they're
  boilerplate, as the embedded chunks are, which the finding's note
  ("should be considered boilerplate") suggested, would take 32,573
  lines from 8,170 ads' benefits, half of them list items, nearly all a
  large employer's real perks, repeated across its ads ("Generous
  holidays - 23 days plus bank holidays"); so openings place them
  instead. Counting the new openings in the guess placed 30 sections,
  1,802 tokens, as applying or notices, some of them wrongly ("Suited
  candidates previously hold roles such as:", "Start time:"), so the
  guess leaves them out.
- **For 2026-0072:** the same count says benefits embedded and asked of
  the boilerplate (its D2) would lose those perks too; its D2 is open
  again.
- **Step 4, two more ads' findings, on 2026-12-04,** after the benefits
  were embedded (2026-0072), with apply and legal text boilerplate:
  - 5: "Warrington", a place in bold over the ad's opening, a heading of
    no known kind, placed with the summary. A lone place's name atop the
    summary, or a heading that's only one, is now the job's location,
    places being those the run's ads give as their locations, less work
    patterns ("Hybrid"): 473 ads. Counted first as 1,385 ads with a lone
    place as the summary's first line; most of those weren't atop it.
  - 6: an employer's pitch under "Why Join Nurseplus …?", in 2 ads, so
    not boilerplate by repetition. The maintainer chose to make the
    employer's account of itself boilerplate: a company section's lines
    but for its setting (2026-0053), and prose under a "Why …" heading
    of the benefits speaking as the employer, but for a perk said so;
    15,059 and 3,525 lines. Of 12 such prose lines read, 2 describe the
    job ("you'll help develop innovative solutions …"), left as they
    are. Facts lost: an agency's patterns and 30 figures of referral
    rewards and turnover ("revenues of approximately £4bn"), rightly.
  - 7: the requirements repeat the driving licence in other words. A
    line repeated exactly, or the title again, is embedded once: 4,018
    lines in 2,108 ads. A repeat in other words ("licence" and "license",
    "(essential)") needs a measure of meaning, which embeddings give:
    an idea, and a fair first use of a model.

  The embedded share went from 79.6% to 76.8%; of the chunks' tokens,
  77.7% are embedded, 1.6% metadata and 20.7% boilerplate, and none is
  left out otherwise.
- **Step 4, three more ads, on 2026-12-04,** findings 8 to 14. Two were
  regressions of finding 6's (b), the employer's account of itself as
  boilerplate, which took more than it should: sentences that say what
  the job is, in company sections (770), and the sections' list items
  (2,119), mostly perks or the job's. The round caught them, as it's
  meant to. Fixed, with failing tests first, as were two findings:
  - 11: a sentence that says what the job is ("looking for", "to
    join", naming a word of the title) stays embedded, with the
    summary, in the company's text or repeated by an agency: 1,112 and
    2,885 lines back from the boilerplate (with 12's).
  - 12: a company section's list items stay, where their wording
    places them, or with the summary, as before (b); not with the
    benefits, as first proposed, as many are needs or duties.
  - 8: a list of three or more short items opening the ad, before its
    first sentence, is its terms, in the details, a place as its
    location: 295 lines in 155 ads.
  - 10: a referral scheme is boilerplate wherever it is, its reward no
    pay, as the maintainer read it: about 1,800 lines; the 831 pay
    facts lost are all referral rewards. A line naming other perks
    besides goes with it.

  Left: 9, lines in capitals over a list, as idea 2026-0076; 13, the
  advertiser's name atop the ad, in idea 2026-0075; and 14, an
  employer's account of what it does ("Nurseplus Care at Home provides
  high-quality, person-centred care …"), which (b) now takes, and which
  2026-0053's rules couldn't tell from a pitch: a classifier's job
  (2026-0040). The embedded share went from 76.8% to 77.3%.
- **The second round, on 2026-12-08 and 9,** the release's (D3), as the
  maintainer chose: his reading of ads 225669248, 225682840, 225680767
  and 225682659, and the sieve's diagram, rather than the panel. Twelve
  findings, in the store's `reviews/2026-12-09/findings.jsonl`: eleven
  fixed (the right to work as a requirement, a stray colon, a heading
  repeating its chunk's kind, the role named only after a summary, two
  headings, a recruiter's account of itself, job references, hours as
  "40 hour week", pay in the benefits, lists between bars), and one, a
  closing keyword string, settled as 2026-0029's D1.
- **Step 5, on 2026-12-09:** the routine is in MAINTAINING.md's
  releases, beside the wash-up, and how to read a round in PIPELINE.md.
- **Outcome:** against Done when, met: the first round read and every
  finding answered, and the routine written down. A second round,
  read the same way, found what the counts didn't, as the first had.
