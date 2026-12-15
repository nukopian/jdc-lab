# 2026-0114. sieved, the service

**Status:** shipped, unreleased

**Decisions:** D1 settled: at a deadline, the classifier stops between
its batches. D2 settled: a caller gone is `SIV499I`, apart from a
deadline. D3 settled: the ad's totals in a `totals` object. D4
settled: `leave_out` on the wire. D5 settled: facts both in the chunks
and flat.

**Origin:** roadmap 2026-0114, split from 2026-0061, whose
[record](2026-0061-the-service-grown-into-a-proof-of-concept.md) keeps
the decisions behind it (D3, D8, D9); these questions came from
[2026-0113](2026-0113-the-sieve-as-a-library.md)'s wash-up, on
2026-12-14

**Depends on:** 2026-0113

**Started:** 2026-12-15

**Finished:** 2026-12-15

## Decisions

Each needed settling before callers depend on the wire format or the
service's behaviour under load, which is why they waited for `sieved`
rather than being fixed in the library's wash-up. Each was settled as
recommended; the options and the reasons are kept as they were put.

- [x] **D1.** What happens when the deadline comes while the classifier
  is running? Today `Rank` checks the deadline only when it starts, then
  runs to its end, so a batch can come back placed after its deadline,
  and the work done past it is spent when the service can least afford
  it. 2026-0061's D8 has the work stop at the deadline. The options:
  1. **Stop between the classifier's batches** of eight pairs, giving
     `internal/classifier` a method that takes the context, and mark
     the request's ads not reached.
  2. **Let it run, and have the handler answer at the deadline,**
     throwing the late result away: the caller is answered in time, but
     the work goes on.
  3. **Let it run, and keep the late result,** as now.

  **Settled on 2026-12-14, at the maintainer's word: the first.** A batch of eight takes a few milliseconds
  (about 16 ms an ad, measured in 0113's wash-up), so it bounds the
  overrun to that, and the work stops when the caller has stopped
  waiting. The second answers on time but keeps the cores busy for no
  one, which under load is what D8's shedding is meant to avoid; the
  third breaks D8.
- [x] **D2.** Is a caller that has gone told apart from a deadline
  reached? Both are `SIV504E` today, as the library sees only a context
  done. The options: keep one code, or give a cancelled context its
  own. **Settled on 2026-12-14, at the maintainer's word: its own,**
  `SIV499I`, information, as nothing is wrong
  with the sieve, and no HTTP status, as no one is left to answer (499
  is the status some proxies log for a client that closed its request,
  but it isn't a registered one). Why: a count of `SIV504E` is a
  measure of the sieve being too slow, the signal to scale on; callers
  giving up, as a client's own timeout or a user leaving a page, would
  muddy it.
- [x] **D3.** How are an ad's token totals told apart from zero? They're
  left out of the JSON when zero, so an ad that embeds nothing reads
  the same as one whose chunks weren't asked for. The options: never
  leave them out, which makes them appear as zero when not asked for,
  the same muddle the other way; or put them in an object of their
  own, `"totals": {"tokens": …, "embedded_tokens": …,
  "unmapped_tokens": …}`, there when the chunks are asked for, and its
  fields always written. **Settled on 2026-12-14, at the maintainer's
  word: the object.** Absent then means
  not asked for, and zero means zero, which is what a caller's code
  can rely on without reading the request again.
- [x] **D4.** Is a chunk's use `"leave out"` on the wire? It's the only
  value with a space: a status is `not_reached`, an artefact `chunks`.
  **Settled on 2026-12-14, at the maintainer's word: `leave_out`,**
  mapped at the library's edge, so the lab's
  runs and pages, which say "leave out", don't move. Why: a value with
  a space is awkward wherever a client turns the values into names,
  such as enums in generated code, and the wire format is the one place
  a change costs nothing now and something later.
- [x] **D5.** Are facts given both in the details chunk and flat? A
  caller asking for `chunks` and `facts` gets them twice. The options:
  keep both; drop them from the chunks; or drop the flat list.
  **Settled on 2026-12-14, at the maintainer's word: keep both.** A caller filtering by pay or hours asks for
  `facts` alone, without the chunks; a chunk carries its facts so that
  it explains itself, as chunkd's pages need; and a caller gets both
  only by asking for both. Neither alone serves both callers.

## The plan

**Serves:** deployment.

**What:** the service half of the module 2026-0113 starts, one version
with the library (2026-0113's D3): a public HTTP handler package and a
thin command, `sieved`, as 2026-0061's D3, D8 and D9 have them:
`/v1/parse`, `/health` and `/v1/ready`; load shed, deadlines passed
through, limits and fixed error codes; flags with environment
variables; a graceful shutdown; OpenTelemetry's SDK over OTLP, off when
unconfigured; a page to try it behind `-try`. chunkd's `POST /api/chunk`
goes.

**Why:** anything that isn't Go, and the demo, call the sieve over HTTP.

**What's known:** v0.15.0 released the library, `pkg/sieve` and
`pkg/sieve/onnx`. D1 to D5 above are settled, and 2026-0061's D3, D8
and D9 before them. The classifier places about 60 ads a second on
this machine, the same at 1 to 8 requests at once, as ONNX Runtime
already uses every core (2026-0113's wash-up).

Three steps, each committed when it passes:

1. **The library's changes the decisions ask for,** each with a
   failing test first:
   - D1: `internal/classifier` gains a method that takes a context and
     checks it between its batches of eight; `pkg/sieve/onnx`'s `Rank`
     calls it, so a deadline stops the work within a batch.
   - D2: an ad not reached because the context was cancelled, rather
     than its deadline reached, is `SIV499I`, registered with no HTTP
     status.
   - D3: an ad's totals move into a `totals` object, a pointer there
     only with the chunks, its fields always written.
   - D4: `Use`'s `LeaveOut` is `leave_out`, mapped from the lab's
     "leave out" at the library's edge, and back in chunkd's pages.
   - The classifier's threads as an option of `pkg/sieve/onnx`
     (2026-0061's D6), as ONNX Runtime otherwise takes the machine's
     cores rather than the container's share.

   chunkd's pages and answers are checked over the same 500 ads before
   and after, as 2026-0113's record describes, and must not move.
2. **The handler package, `pkg/sieve/server`,** an `http.Handler` built
   from a `*sieve.Sieve` and plain options, so a deployer's own program
   can mount it:
   - `POST /v1/parse`: a `sieve.Request` in, a `sieve.Result` out, 200
     with a status for each ad; a request that fails whole answers with
     `{"code", "message"}` and the code's status.
   - `GET /health`, 204 while the process lives; `GET /v1/ready`, 200
     once the server is marked ready, and 503 before that and from the
     shutdown signal.
   - Load shed: a cap on requests in progress, by default
     `runtime.GOMAXPROCS(0)`, which follows the container's CPU quota;
     a short wait for a slot, never past the request's deadline; then
     503 with `Retry-After`. New codes for being busy and not ready.
   - Deadlines: each request's context gets the server's cap (about 2 s
     by default); a caller that hangs up cancels it, which is D2's
     `SIV499I`.
   - Limits: the body's bytes (`SIV413E`), the ads in a batch (50 by
     default) and the characters in an ad, each refused with a code.
   - Telemetry through OpenTelemetry's API only: a span for each
     request, joining the caller's trace by its `traceparent`, and
     counts of requests, ads by status and requests shed. No ad's text.
   - Logs by `log/slog`, each with its `SIV` code.
   - The `-try` page, served when its option is set: paste a title and
     description, and see the text, chunks and facts `/v1/parse` gives.
3. **The command, `cmd/sieved`:** a flag for each setting, each with an
   environment variable of the same meaning (`-listen` and
   `SIEVE_LISTEN`, 127.0.0.1:8080 by default, and so on); the
   classifier and learned headings from `SIEVE_CLASSIFIER` and
   `SIEVE_LEARNED`, checked against their manifests; a warm-up through
   the sieve before ready; OpenTelemetry's SDK with the OTLP exporters
   over HTTP, installed only when an `OTEL_EXPORTER_OTLP_*` endpoint is
   set; JSON logs; and, on SIGINT or SIGTERM, ready off, the requests in
   progress drained, then the classifier closed. chunkd's
   `POST /api/chunk` goes, with its tests and its mentions.
   PIPELINE.md gets a section on `sieved`, SETUP.md how to run it, the
   README's Layout its rows, and the CHANGELOG its line.

**Done when** `sieved` answers `/v1/parse` for a batch with the same
chunks as chunkd gives, sheds load and stops cleanly under test, and
PIPELINE.md and SETUP.md say how to run it.

## What happened

- **Step 1, 2026-12-15:** moved to Now, and this plan written.
- **Step 2, 2026-12-15:** the library's changes, each with a failing
  test first. `internal/classifier` gained `RankedContext`, which checks
  the context before each batch of eight; `onnx.Classifier.Rank` calls
  it. An ad not reached is `SIV504E` when the context's cause is its
  deadline, and `SIV499I` otherwise, as when the caller hangs up, read
  by `context.Cause`, so a server's cap set by
  `context.WithTimeout` and a client gone are told apart. `AdResult`'s
  three totals moved into `Totals`, a pointer, there only with the
  chunks. `LeaveOut` is `leave_out`; the library maps the lab's "leave
  out" at its edge, and chunkd maps it back for its pages.
  `onnx.Threads(n)` and `$SIEVE_THREADS` set ONNX Runtime's threads
  for a session; a bad value is a new code, `SIV620T`, a setting that
  can't be read, which `sieved`'s flags will use too. Over the same 500
  random ads, chunkd's API answers and pages, and a pasted ad's, were
  the same, byte for byte, before and after.
- **Step 3, 2026-12-15:** `pkg/sieve/server` and `cmd/sieved`, as
  planned. New codes: `SIV001I` to `SIV004I` for starting, ready,
  stopping and stopped; `SIV010E`, not ready, 503; `SIV020T`, can't
  listen; `SIV021T`, the warm-up failed; `SIV030W`, the drain ran out;
  `SIV200I`, a batch answered; `SIV413E`, a body too large; `SIV503E`,
  busy; `SIV801W`, telemetry failed. A request's body is read strictly:
  an unknown field is `SIV400E`, so a misspelt `want` fails loudly
  rather than giving nothing. A caller gone gets no answer, as no one
  is left to read it, and is logged `SIV499I`. The handler extracts a
  caller's `traceparent` through OpenTelemetry's global propagator, so
  it needs no instrumentation library of its own. Its tests shed load,
  reach the deadline, lose a caller and follow a traceparent; the
  command's start it on a free port, stop it with a request in
  progress, and check the request is answered before the classifier is
  freed, and that the logs come in order: started, ready, stopping, the
  batch answered while draining, stopped. The OpenTelemetry SDK and
  its OTLP exporters over HTTP are new dependencies; govulncheck finds
  nothing.
- **The places, a change to the plan, at the maintainer's word:** over
  the same 500 random ads, in batches of 50, with the classifier and
  learned headings, `sieved`'s chunks matched chunkd's for 485. The 15
  others each had a lone line naming a place atop the ad, which chunkd
  read as the location, as it set the run's place names for the
  process (`chunk.UsePlaces`), and `sieved`, knowing only each ad's own
  locations, kept in the summary. The process-wide places also reached
  the library unseen, so its answers depended on something its version
  stamp didn't name. So the places became an option: `chunk.Places`,
  threaded through `internal/sieve`'s options (nil there keeps the
  lab's programs on the process-wide places, unchanged), and
  `Options.Places` in the library, a name a line, in the stamp, never
  the process-wide ones; `$SIEVE_PLACES` and `-places` in `sieved`; and
  `chunk -places`, which writes a run's. chunkd passes its run's places
  in. Given them, all 500 matched, every chunk and total, in about
  4.9 s, about 100 ads a second; chunkd's pages and answers were still
  the same, byte for byte.
- **gofmt:** step 2's commit failed CI, on a test file's imports out of
  order, as `test-all.sh` didn't run gofmt. It does now, over the files
  git would take.

- **The wash-up, 2026-12-15,** of everything since v0.15.0, each
  finding reproduced and given a failing test before its fix. Every
  ad's chunks, with the classifier, and every pipeline stage were the
  same before and after. Fixed, worst first:
  1. **A slow body held a slot past the deadline.** The deadline
     covered the work, not reading the body, so a caller sending its
     body slowly kept its slot until the server's read timeout, 30 s:
     with the default slots, as many as the CPUs, as many slow callers
     would have shed every other request for that long. The body is
     now read within the deadline, and a slow one answered 408,
     `SIV408E`. The read deadline stays on a body not read whole, so
     the answer goes out at once rather than wait on the rest; a test
     keeps a connection alive past the deadline, and it still serves.
  2. **A wrong path or method had no code:** ServeMux's plain-text 404
     and 405, where D8 has every failure carry one. They're `SIV404E`
     and `SIV405E` now, in JSON, a 405 with its `Allow`.
  3. **Two of `sieved`'s log lines had no code:** a flag that couldn't
     be read, and freeing the classifier failing. They're `SIV620T`
     and a new `SIV031W`.
  4. 0115's roadmap entry now names the places among what the image
     mounts.

**Outcome against Done when:** met. `sieved` answers `/v1/parse` for a
batch with the same chunks as chunkd gives, given the run's places; its
tests shed load and stop it cleanly with a request in progress; and
PIPELINE.md and SETUP.md say how to run it. Left for 2026-0115: the
image, and a readiness grace before the drain, if a load balancer in
the demo needs one, as the listener closes at the signal.
