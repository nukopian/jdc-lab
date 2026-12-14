# TODO

## Start 2026-0114, sieved, where 2026-12-14 left off

**From:** jdc-lab's session, 2026-12-14 (jdc-lab b6a1e20b835fb8d47dd81886e9ea7cdf585c310e)
**Waiting on:** nothing

**What:** take up roadmap 2026-0114, `sieved`, the service half of
the module `pkg/sieve` began: a public HTTP handler package and a thin
command, as the roadmap's entry describes.

**Why:** it's first in Next, and every question on it is settled: its
[record](docs/changes/2026-0114-sieved-the-service.md)'s D1 to D5, and
2026-0061's D3, D8 and D9 before them.

**What's known:** v0.15.0 released the library (`pkg/sieve`,
`pkg/sieve/onnx`) and its wash-up; `develop` is `main`. The record's
decisions, as settled on 2026-12-14:

- D1: at a deadline, the classifier stops between its batches of
  eight; this needs a method in `internal/classifier` that takes the
  context.
- D2: a caller gone is `SIV499I`, apart from a deadline's `SIV504E`.
- D3: an ad's totals in a `totals` object, there when chunks are asked
  for.
- D4: a chunk's use is `leave_out` on the wire, mapped at the
  library's edge, so the lab's runs and pages don't move.
- D5: facts stay both in the chunks and flat.

2026-0113's record has what its wash-up left for the service, and its
measured figure: the classifier places about 60 ads a second here, the
same at 1 to 8 requests at once.

**Steps:**

1. Move 0114 to Now in ROADMAP.md (a paragraph, its Serves line and a
   link), and write its plan into the record, with a **Started:** line:
   the roadmap's What, Why and Done when, D1 to D5, and the steps
   below in more detail. Commit it as `docs:`.
2. The library's changes the decisions ask for (D1 to D4), each with a
   failing test first, and chunkd's 500 ads checked unchanged, as
   2026-0113's record describes.
3. The handler package and `sieved`: `/v1/parse`, `/health`,
   `/v1/ready`; load shed, deadlines, limits and `SIV` codes; flags
   with environment variables; a graceful shutdown; OpenTelemetry's SDK
   over OTLP, off when unconfigured; the `-try` page. chunkd's
   `POST /api/chunk` goes.
4. PIPELINE.md, SETUP.md, the README and the CHANGELOG, in the commits
   that change what they describe.

**Done when** the roadmap's Done when for 0114 is met, its record says
what happened, and this task goes.

## Reopen the day's log, and carry it on

**From:** jdc-lab's session, 2026-12-14 (jdc-lab b6a1e20b835fb8d47dd81886e9ea7cdf585c310e)
**Waiting on:** nothing; do it first, at the session's start

**What:** Iain keeps a log of the day's work outside the repository;
the memory note `sieving-out-chunks-doc` says where, and how to edit
it. It was closed on the evening of 2026-12-14, its wrap-up filled.
Reopen it: add a row to its log table, newest first, saying the
session has started and where the lab stands, then a row after each
piece of work, or hourly, with any figure that moved, until Iain says
stop. When he says to close it, fill a fresh wrap-up for the day.

**Done when** the log has its opening row for the day; this task goes
in the commit of the session's first piece of work.
