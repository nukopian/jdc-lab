# 2026-0072. Benefits embedded

**Status:** open

**Decisions:** D1 settled: its lines of facts go to the details. D2
settled: its lines are asked of the boilerplate. D3 settled: figures,
and 40 lines judged.

**Origin:** roadmap 2026-0072

## Decisions

- [x] **D1.** What of the benefits' lines of facts ("£14.00 per hour",
  "Full-time, permanent position")? Settled on 2026-12-04: they go to
  the details, as they do from every embedded chunk.
- [x] **D2.** Boilerplate? Settled on 2026-12-04: the benefits' lines
  are asked whether they're boilerplate, as every embedded line is, so
  text repeated across ads, a referral scheme or "Click APPLY now!",
  goes to the boilerplate chunk.
- [x] **D3.** How is it checked? Settled on 2026-12-04: by how the share
  of an ad's tokens embedded moves, and what the boilerplate takes from
  the benefits; and 40 benefits lines judged, from ads held back by a
  hash of their IDs, at least 34 rightly embedded or rightly found as
  boilerplate.

## The plan

**Serves:** embeddings

**What:** embed the benefits chunk, now left out: what a job offers is
part of the job description a search is to find.

**Why:** the maintainer's decision, on 2026-12-04, while reading the
first round of 2026-0071: the job description to embed is the summary,
role, responsibilities, requirements and benefits, in that order.

**What's known:** `use` in `internal/chunk` says what's done with each
kind; only embedded chunks lose their lines of facts to the details and
are asked of the boilerplate. Finding 2 of 2026-0071's first round,
about 7,850 lines of applying, privacy and referral terms in 5,635 ads'
benefits, then reaches search unless the boilerplate takes it.

**Steps:** after 2026-0071's first round is read, with its fixes, so one
run before and after measures them all.

1. A failing test: a benefits section embedded, its line of facts in
   the details, a repeated line in the boilerplate.
2. Benefits embedded, the figures before and after, and the 40 lines
   judged.
3. PIPELINE.md, the README and the CHANGELOG.

**Done when** the benefits are embedded, the figures are in this record
and the CHANGELOG, and the judged lines pass, or what failed is said.

## What happened

Nothing yet.
