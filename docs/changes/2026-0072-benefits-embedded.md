# 2026-0072. Benefits embedded

**Status:** open

**Decisions:** D1 settled: its lines of facts go to the details. D2
settled: its lines aren't asked of the boilerplate. D3 settled: figures,
and 40 lines judged.

**Origin:** roadmap 2026-0072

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

Nothing yet.
