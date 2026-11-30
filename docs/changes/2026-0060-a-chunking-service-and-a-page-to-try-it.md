# 2026-0060. A chunking service, and a page to try it

**Status:** shipped, unreleased

**Decisions:** D1 settled: one Go service, its JSON API used by its own
pages. D2 settled: boilerplate by the run's repeated texts. D3 settled:
it listens on this machine only. D4 settled: before 2026-0051.

**Origin:** roadmap 2026-0060

**Started:** 2026-11-30, in 51ab15418ae23214752570b3234d7f571e21d1bd

**Finished:** 2026-11-30

## Decisions

- [x] **D1.** A page to try the chunker, or a service with a page on it?
  Settled on 2026-11-30: a service. One Go program serves a JSON API,
  to find ads, chunk one by its ID, and chunk an ad given as a title and
  description, and plain HTML pages that use the same code, showing an
  ad beside its chunks as `internal/page` does. A service is where
  roadmap 2026-0061 goes on from; built now, what's behind it can change
  (rules now, perhaps a model later) while what calls it doesn't.
- [x] **D2.** How is an ad given as text judged for boilerplate? It's
  found by repetition over all the ads, which a single ad can't show.
  Settled on 2026-11-30: as `cmd/chunk` judges it, by the run's
  `boilerplate/repeated.tsv`, the texts the boilerplate stage found
  repeated, by their own key. It starts in a second or two; reading
  every ad to build the full index would take about 20 s and 1 GB. It
  misses near-copies and standard text with the ad's own title or place
  written in, so an ad's chunks can gather less boilerplate than its
  page from the view; the page says so.
- [x] **D3.** Who can reach it? Settled on 2026-11-30: only this
  machine. It listens on 127.0.0.1, as the ads it serves aren't the
  lab's to publish.
- [x] **D4.** Before or after roadmap 2026-0051? Settled on 2026-11-30:
  before, so that 2026-0051's changes show in it at once.

## The plan

**Serves:** deployment

**What:** a Go program, `chunkd`, that serves the chunker over HTTP on
this machine: a JSON API, and pages to find an ingested ad, or paste a
title and description, and see the ad beside its chunks.

**Why:** the chunker can be tried on any ad only from the command line,
and on a fixed set of pages (`cmd/chunk -pages`). A page to find any ad,
or paste a new one, and see its chunks at once gives quick feedback, to
show the work and to check it. And if the lab's representation of an ad
is to be called by something else, a service is the shape it takes, so
it starts as one.

**What's known:** `cmd/chunk` already chunks one ad, ingested or given
as HTML, from the run's `ads.jsonl` and `boilerplate/repeated.tsv`, in
milliseconds; `internal/page` draws the ad beside its chunks. The run's
ads are 92 MB, 28,000 lines, 25,954 distinct ads: small enough to hold
in memory and search by title.

**Steps:**

1. `internal/page`: a page whose link back can be set, as the service's
   pages link to its search, not to `index.html`.
2. `internal/service`: load a run's ads (first of each ID) and repeated
   texts; find ads by ID, or by the words of their title and place;
   chunk an ad by ID, or a title and description given as HTML or as
   plain text, a paragraph a line; and an `http.Handler` with
   - `GET /api/ads?q=…`: the ads found, ID, title and place;
   - `GET /api/ads/{id}`: the ad and its chunks, as JSON;
   - `POST /api/chunk`: the same for a title, description and place
     given as JSON;
   - `GET /`: a search form and its results, and a form to paste an ad;
   - `GET /ads/{id}` and `POST /paste`: the ad's page.
   Tests with `net/http/httptest` on made-up ads.
3. `cmd/chunkd`: thin, `-run` and `-addr` (127.0.0.1:8060 by default).
4. PIPELINE.md says how to run it, the README's Layout lists it, and
   SETUP.md if anything is needed to run it.

**Done when** `chunkd` serves, on this machine, a page to find any ad of
the run by its title, place or ID, and to paste a title and
description, each shown beside its chunks as `cmd/chunk -pages` shows
them, and the same as JSON from its API; a pasted ad's chunks match
`cmd/chunk`'s for the same HTML; tests cover each route; and PIPELINE.md
and the README say how to use it.

## What happened

- **Outcome:** met. `go run ./cmd/chunkd` serves, on 127.0.0.1:8060,
  a page to find any ad of the run by the words of its title and place,
  or its ID, and to paste a title, place and description, as HTML or as
  plain text, a paragraph a line; each is shown beside its chunks by
  `internal/page`, as `chunk -pages` shows them, and the same comes as
  JSON from `GET /api/ads`, `GET /api/ads/{id}` and `POST /api/chunk`.
  Tests with `net/http/httptest` cover each route on made-up ads, and
  `cmd/chunkd`'s test that it won't listen beyond this machine.
  PIPELINE.md's "A service, and a page to try it" and the README say
  how to use it.
- **Pasted against `chunk`:** five ads of the run, their HTML posted to
  `/api/chunk` and given to `chunk -json -title`, chunked the same, but
  for the ID.
- **Measurements:** it loads the latest run, 28,000 ads and the
  repeated texts, in 455 ms, and chunks an ad in about 2 ms.
- **Changes from the plan:** `chunk.OfAd` chunks a whole ad from its
  HTML, through every stage, which `cmd/chunk` wrote out by hand; both
  use it now, and its test holds it to the stages run one after
  another. `internal/page`'s `Ad` gained `Home`, where its page links
  back to. "What's known" says the run has 25,954 distinct ads: that
  counts them by their text, as some were posted more than once, but
  every one of the 28,000 has an ID of its own, and the service holds
  them all.
- **Found in trying it:** a search's links were encoded twice
  ("hgv%2bdriver"), so an ad's page linked back to a search for
  "hgv+driver", which finds nothing; a test with a search of two words
  caught it before the fix, and holds it.
- **After it shipped,** from Iain trying it, on the same day: a search
  for an employer ("Barchester") found nothing, as the ads have no
  employer's field and the search read only titles and places. It
  reads their text too now, after titles and places, in about 10 ms
  over every ad; loading the run takes about a second. And the service
  holds its code and run as they were at its start, so `watchexec`
  (Homebrew, 2.8.0) starts it again on any change to the code, the word
  lists, the templates or the run's `repeated.tsv`; tried with each,
  and the program `go run` started is stopped each time, so the port is
  free.
- **What's left:** roadmap 2026-0061, the service grown into a proof of
  concept.
