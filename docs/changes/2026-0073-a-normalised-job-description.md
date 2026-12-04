# 2026-0073. A normalised job description behind the ad as written

**Status:** in progress

**Decisions:** D1 settled: the title, then summary, role,
responsibilities, requirements and benefits. D2 settled: made once, in
Go. D3 settled: a tab behind the ad as written.

**Origin:** roadmap 2026-0073

**Started:** 2026-12-04

## Decisions

- [x] **D1.** What's in it? Settled on 2026-12-04: the ad's title, then
  its summary, role, responsibilities, requirements (the essential and
  desirable as sub-lists) and benefits, in that order, each under its
  kind's name: the job description the lab means to embed. Boilerplate
  and details aren't in it.
- [x] **D2.** Where is it made? Settled on 2026-12-04: once, in
  `internal/chunk`, and given in the chunks' JSON and the chunking
  service's API, so that every page shows the same: the lab's pages
  (and so a review round's), the service's page, and the pages built
  from a run's chunks in the data store.
- [x] **D3.** How is it shown? Settled on 2026-12-04: as a second tab,
  "Normalised", behind the ad "As written", which is shown first, with
  the chunks beside them as now.

## The plan

**Serves:** structure

**What:** beside the ad as written, the same ad as a normalised job
description: its title, then summary, role, responsibilities,
requirements and benefits, in that order, from its chunks.

**Why:** the lab means each ad to be represented by that description;
reading it whole, as one text, shows what an ad becomes, and what's
missing or out of place, better than chunk by chunk. Asked for by the
maintainer while reading 2026-0071's first round.

**What's known:** `chunk.AdOf` gives an ad's chunks, one for each kind,
summary, role, responsibilities and requirements first; `internal/page`
writes an ad's page, posted beside its chunks; `internal/service`
answers with `chunk -json`'s form and serves a page of its own.

**Steps:**

1. A failing test: an ad's normalised description, its parts in order,
   under their kinds' names, without boilerplate or details.
2. `chunk.Ad` gains it, in its JSON.
3. The pages and the service's page show it in a tab behind the ad as
   written.
4. Rebuild the first round's pages, and say how to show it in the pages
   the data store builds itself.
5. PIPELINE.md, the README and the CHANGELOG.

**Done when** every page that shows an ad as written can show it
normalised, from the one place that makes it.

## What happened

Nothing yet.
