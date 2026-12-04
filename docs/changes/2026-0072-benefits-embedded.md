# 2026-0072. Benefits embedded

**Status:** shipped, unreleased

**Decisions:** D1 settled: its lines of facts go to the details. D2
settled: its lines aren't asked of the boilerplate. D3 settled: figures,
and 40 lines judged.

**Origin:** roadmap 2026-0072

**Started:** 2026-12-04, after 4d7acab6d77e737bae0cb5086bc0c3a467523e65

**Finished:** 2026-12-04

## Decisions

- [x] **D1.** What of the benefits' lines of facts ("£14.00 per hour",
  "Full-time, permanent position")? Settled on 2026-12-04: they go to
  the details, as they do from every embedded chunk.
- [x] **D2.** Boilerplate? Settled on 2026-12-04 as yes, the benefits'
  lines asked whether they're boilerplate, as every embedded line is;
  open again the same day, as 2026-0071's first round measured it:
  asked, the benefits would lose 32,573 lines in 8,170 ads, half of them
  list items, nearly all a large employer's real perks, repeated across
  its ads, and so in its index ("Generous holidays - 23 days plus bank
  holidays"). "Click APPLY now!" and the like go by their openings since
  that round, so needn't be asked. The options: (a) not asked, so
  every benefit is embedded, a referral scheme repeated across an
  agency's ads too; (b) asked of prose lines only, not list items;
  (c) asked, as settled first. Recommended: (a), as a job's perks are
  its own however often its employer repeats them, as an employer's
  account of the role is (2026-0050). Settled again on 2026-12-04, as
  (a): the benefits' lines aren't asked of the boilerplate, and every
  benefit is embedded, for that reason.
- [x] **D3.** How is it checked? Settled on 2026-12-04: by how the share
  of an ad's tokens embedded moves, and what the boilerplate takes from
  the benefits; and 40 benefits lines judged, from ads held back by a
  hash of their IDs, at least 34 rightly embedded or rightly found as
  boilerplate. With D2 as (a), nothing is found as boilerplate there,
  so the 40 are judged rightly embedded, part of what the job offers.

## The plan

**Serves:** embeddings

**What:** embed the benefits chunk, now left out: what a job offers is
part of the job description a search is to find.

**Why:** the maintainer's decision, on 2026-12-04, while reading the
first round of 2026-0071: the job description to embed is the summary,
role, responsibilities, requirements and benefits, in that order.

**What's known:** `use` in `internal/chunk` says what's done with each
kind; only embedded chunks lose their lines of facts to the details and
are asked of the boilerplate, which the benefits, embedded, mustn't be
(D2). Since 2026-0071's first round, lines about applying and notices
leave the benefits by their openings, so they won't reach search.

**Steps:** after 2026-0071's first round is read, with its fixes, so one
run before and after measures them all.

1. A failing test: a benefits section embedded, its line of facts in
   the details, a repeated line kept.
2. Benefits embedded, the figures before and after, and the 40 lines
   judged.
3. PIPELINE.md, the README and the CHANGELOG.

**Done when** the benefits are embedded, the figures are in this record
and the CHANGELOG, and the judged lines pass, or what failed is said.

## What happened

- **Started** at the maintainer's ask, before the rest of 2026-0071's
  first round was read, as the normalised job description, which
  includes the benefits, is likely what gets embedded.
- **Outcome:** the benefits are embedded; `TestBenefitsEmbedded` holds
  D1 and D2, written first. Over 29,597 ads, chunked before and after
  with the latest run's index, 16,942 change: the embedded share of an
  ad's tokens goes from 67.2% to 80.8%; 7,526 benefits lines, lines of
  facts, go to the details; nothing is taken as boilerplate.
- **Found on the way:** a field whose label names the job's title
  ("Position: Permanent") left an embedded chunk before its facts were
  listed. Benefits were left out, so it hadn't shown there; embedding
  them lost 11 facts, which found it. Fixed for every embedded chunk,
  with `TestTitleFieldFacts` first: 130 facts gained in 119 ads (100
  work patterns, 16 schedules, 11 pay, 3 hours), and none lost by kind
  and value; 39 are listed in another spelling.
- **D3:** of 40 lines, from the held-back ads (the first byte of the
  SHA-1 of the ID even), drawn by ad with seed 7201, judged by Claude,
  26 are rightly embedded, short of the 34 asked for. The 14 wrong:
  5 terms of the job the details list already ("Hours: 8:30am - 5pm,
  Monday to Friday", "Temporary contract based in Hailsham"); 4
  applying, an agency's notice or its referral scheme, which no
  opening finds ("Call James … to discuss the role and apply"); 3
  headings of no known phrase ("Why This Role Stands Out", "The
  Rewards"); a reference code; and a duty. All were in the benefits
  before, left out; none is fixed here, to keep the sample a check.
  Shipped short of the check by the maintainer's ask. The judgements
  are in the data store, `judgements/2026-0072-*`.
- **What's left:** the terms of the job in the benefits' prose, more
  openings for applying and an agency's referral schemes, and those
  headings, as phrases or as no more than labels.
