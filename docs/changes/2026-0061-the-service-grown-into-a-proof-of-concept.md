# 2026-0061. The service grown into a proof of concept

**Status:** split, on 2026-12-12, into 2026-0113 to 2026-0116; this
record keeps the decisions behind them.

**Decisions:** D1 settled: a library and a service, the library's API
designed in the lab, then moved to its own repository. D2 settled:
images for amd64 and arm64, compose for the demo. D3 settled:
`POST /v1/parse`, ads in as a list, the caller naming the artefacts,
one version stamp, the text assembled by the service, vectors a
placeholder. D4 settled: the classifier and the embedder passed in.
D5 settled: each ad judged on its own. D6 settled: openings for
production built now, its machinery left to whoever deploys it. D7
settled: one image, the classifier optional. D8 settled: load shed,
deadlines passed through, a status for each ad, OpenTelemetry over
OTLP, flags that change output in the version stamp. D9 settled: the
library, a public HTTP handler package and a thin `sieved`, with a page
to try it behind `-try`; chunkd stays the local viewer. D10 settled:
moved to idea 2026-0112. D11 settled: split into 2026-0113 to
2026-0116, 2026-0111 first. D12 moved to 2026-0113.

**Origin:** roadmap 2026-0061

**Depends on:** nothing now

**Started:** not yet; the record was opened on 2026-12-11 to settle its
questions.

## Decisions

- [x] **D1.** Where does the work live, and how do callers take the
  lab's improvements? As a Go library as well as a service, on
  2026-12-11. A caller that wants the sieve in its own process, such as
  a worker in a Go pipeline, imports the library; anything else calls
  the service, which is HTTP and JSON over the same library, so the two
  can't drift. Callers must keep taking the lab's improvements, so
  copying the code out once was ruled out. The library starts as one
  public package in the lab over the packages in `internal/`, which no
  other module can import; its tests sit in a separate test package, so
  they reach only what a caller can, and chunkd uses it, as any caller
  would. Once its API has stood unchanged for a release or two, with no
  caller waiting on a change, the sieve moves to a repository of its
  own, like grammar and scalar: a version that says when its output
  changed, dependencies that are only its own, a boundary the compiler
  enforces, and the lab dogfooding it as a consumer. Moving first was
  weighed and put off while the rules still change daily (about 90 of
  the lab's 266 commits from 2026-11-11 to 2026-12-11 touched the
  sieve's packages).
- [x] **D2.** Which machines? Images for amd64 and arm64, on
  2026-12-11: laptops are commonly arm64, and servers amd64. ONNX Runtime needs cgo, so each architecture is built on its
  own. The demo is a compose file, which runs alike on macOS, Linux and
  Windows' subsystem for Linux.
- [x] **D3.** What's the contract? On 2026-12-11: `POST /v1/parse`,
  named for what the service does, not for one of its outputs, as what
  comes back may be a normalised text, chunks, or both.
  1. Ads go in as a list, always: a batch of one is still a batch, so
     there's one endpoint.
  2. The caller names the artefacts it wants, now `text`, `chunks` and
     `facts`, later `vectors` and taxonomy links, and gets only those.
     A new artefact is a new value, not a new version of the API.
  3. One version stamp covers everything that shaped the answer: the
     sieve's version, the learned headings and the classifier's model,
     and the embedder's model once there's one.
  4. `text` is always assembled by the service, so the rules for
     joining chunks live in one place, not in every caller; `chunks`
     are there for a caller that needs the pieces.
  5. `vectors` stays a placeholder in the contract: whether the service
     should return them is for its callers to settle, and a vector
     cached by the text embedded would serve every caller alike.
- [x] **D4.** How does the library stay plain Go? The classifier and the
  embedder are interfaces passed in when the library is built, on
  2026-12-11. Without a classifier, the sieve runs on rules alone (about
  2.2 ms an ad by chunkd's median, against 7.4 ms with it); with one,
  the caller needs ONNX Runtime and the model; a client for the service
  would do too. The embedder takes a batch of texts, so a backend that
  embeds many in one call does, and one that embeds a text a call fans
  out behind the interface.
- [x] **D5.** How is boilerplate judged on an ad never seen? As the
  sieve already judges it, each ad on its own, on 2026-12-11. The
  repeated texts the boilerplate stage finds across ads are read only
  by the old chunker, which is to be retired (idea 2026-0111); the
  sieve takes a `boilerplate` parameter it never uses. What the sieve
  learns from other ads is the learned headings (182, 6 KB) and the
  classifier, both supplied by the caller. So the error rates measured
  by 2026-0097 already describe the sieve on an ad by itself, unless
  the classifier was trained on ads the judged samples share, which is
  to be checked.
- [x] **D6.** What does the lab build for running beside other
  services? Only what's cheap now and costly to add later, on
  2026-12-11:
  - the version stamp on every answer, and a test that the output
    depends only on the input and the version, so it can be cached;
  - a cache interface, with one implementation in memory: vectors keyed
    by a hash of the text embedded with the embedder's model and
    dimensions, so ads that sieve to the same text share a vector, and
    a rules release re-embeds only the ads whose text changed; chunks
    and facts keyed by the input with the sieve's version;
  - a deadline through every call, so work a caller gave up on stops;
  - ONNX Runtime's threads as a setting, as by default it takes the
    machine's cores, not the container's share, which on a busy machine
    widens the tail (p95 48 ms with the classifier, 4.0 ms without).

  Which durable store, where the containers run, their limits, scaling
  and deployment are left to whoever deploys it, and nothing in the
  code decides them. Figures to have ready when they're decided: CPU
  and memory per ad, resting and at the largest batch; how often the
  classifier's verdicts repeat across ads; how many distinct texts the
  ads sieve to.
- [x] **D7.** One image or two? One, on 2026-12-11, slim Debian with
  ONNX Runtime, run as a non-root user, the classifier switched on when
  its model is mounted read-only. The model is 91 MB, so the image is
  about 100 MB with it mounted, 200 MB with it built in. A pure-Go image
  for rules alone would be about 20 MB, but two images are two things
  to keep right.
- [x] **D8.** Which operational pattern? On 2026-12-12, as common
  practice has it:
  - **Health:** `/health` answers 204 while the process lives;
    `/v1/ready` answers 200 once the artefacts are checked against a
    manifest of their checksums and the classifier is warmed up, and
    503 again from the shutdown signal, before the drain. The manifest
    gives the version stamp its ids (D3), so the stamp and the checks
    are one mechanism. There's no `/metrics`: metrics go out by OTLP.
  - **Load shed, not queued:** a cap on requests in progress, about the
    container's share of CPU; a short bounded wait for a slot, never
    past the request's deadline; then a fast 503 `busy` with
    `Retry-After`. Callers retry with backoff and jitter. On an
    overloaded machine a queue only turns overload into timeouts, which
    are slower and harder to see.
  - **Deadlines:** the work stops at the earlier of the caller's
    deadline and the server's cap, passed through every call by Go's
    `context`. Batches are limited in size rather than given a deadline
    that grows with them: one figure to reason about, and a bound on
    memory and payloads. A starting point, to be measured (D6): a cap
    of about 2 s and up to 50 ads a batch.
  - **A status for each ad** in a batch, as bulk APIs give one for each
    item: one bad ad, or a deadline reached partway, doesn't fail the
    others; ads not reached come back `deadline_exceeded`, and the
    caller retries only those.
  - **Requests checked:** body bytes, ads a batch and characters an ad
    are limited. Every failure carries a fixed code: 400
    `invalid_input`; 503 `busy` or `unavailable`; and, for an ad in a
    batch, `deadline_exceeded`. (These string codes gave way to
    2026-0113's `SIV` codes, its D1, on 2026-12-12.)
  - **Settings:** a flag each, with an environment variable of the same
    meaning, as `-threads` and `SIEVE_THREADS`: flags as the lab's
    commands have them, variables as container platforms set them.
  - **Shutdown:** on the signal, readiness off, the requests in
    progress drained, and the classifier's session freed only once its
    calls are done.
  - **Telemetry:** OpenTelemetry, as its guidance has it: the library
    uses only its API, which does nothing until a program installs the
    SDK, so any caller sees the sieve's stages in its own traces; the
    service installs the SDK with the OTLP exporter over HTTP (not
    gRPC, a far larger set of dependencies), configured by the standard
    `OTEL_*` variables, and is off when none is set. A caller's W3C
    `traceparent` header is followed, so the service's spans join the
    caller's trace. Logs are JSON, by `log/slog`. Spans, metrics and
    logs carry counts, sizes, timings, ids and the version stamp, never
    an ad's text or what the model made of it.
  - **Feature flags:** the library knows nothing of them; it takes
    plain options, and the service, or any caller, turns flags into
    options, from a feature-flag service if it has one. A flag that
    changes the output (the classifier on or off, a rule set, the
    artefacts given by default) goes into the version stamp, so that
    the cache and any comparison stay honest; one that only changes how
    the service runs (threads, deadlines, caps) doesn't.
- [x] **D9.** The service apart from chunkd? Yes, on 2026-12-12, in
  three pieces, as chunkd holds a run of ads that aren't the lab's to
  publish, and the service holds none, seeing only what each request
  sends:
  1. **The library** (D1), taking plain options, with no HTTP.
  2. **A public HTTP handler package,** giving an `http.Handler` built
     from the library and its options: `/v1/parse`, `/health` and
     `/v1/ready`, load shedding, deadlines, a status for each ad, the
     error codes and the request limits (D8). A deployer's own main
     program can mount it with its own telemetry and flags, without a
     fork. It moves with the sieve to its own repository.
  3. **A thin command, `sieved`:** flags and their environment
     variables, OpenTelemetry's SDK (its service name `sieved` by
     default), the artefacts loaded and checked, the warm-up, the
     handler served, and the shutdown. Started bare it listens on
     `127.0.0.1`; a container sets `SIEVE_LISTEN=0.0.0.0:8080`. A page
     to try it, pasting an ad to see its text, chunks and facts, is
     served only with `-try`, so the compose demo shows something on a
     machine without Go.

  chunkd stays the lab's viewer, on this machine only, reading a run's
  ads; its pages call the library directly, so it stays one process to
  start while still using the library as any caller would. Its
  `POST /api/chunk` is superseded by `/v1/parse`, and goes.

  Diagnostics: the sieve and `sieved` share one subsystem code, `SIV`,
  at the maintainer's wish (D12).
- [x] **D10.** What says go or no-go? Moved out of this item, to idea
  2026-0112, on 2026-12-12, at the maintainer's word. Whether the
  sieved text makes search better is best measured in a search engine,
  and doing it here would be heavy; the service's
  design doesn't depend on the answer, so this item ships as a working
  proof of concept, and the efficacy test follows it. The lab's own
  retrieval tests (2026-0010 titles, 2026-0034 filters) are too narrow
  to decide it, and a rerun of 2026-0010 with the sieved text, as a
  smoke test, was weighed and skipped.
- [x] **D11.** How is the item split? On 2026-12-12, into four, as the
  pieces came to about 17 points, not the L (5) it was sized at:
  - **2026-0113, the sieve as a library,** L (5): D1, D3 to D5, and
    D8's stamp, checks and telemetry API;
  - **2026-0114, `sieved`, the service,** L (5), after 2026-0113: D8's
    and D9's handler package and command;
  - **2026-0115, the image and the demo,** M (3), after 2026-0114: D2
    and D7;
  - **2026-0116, the cache, and the figures for deploying,** M (3),
    after 2026-0113: D6.

  2026-0111, the chunker retired, goes first, as 2026-0113 rewires the
  code it would change. Moving the sieve to a repository of its own is
  idea 2026-0117, once the API stands; the efficacy test, idea 2026-0112,
  waits on 2026-0114; batching the classifier across ads is measured
  under 2026-0116. Each piece's record links here for its decisions.
- [x] **D12.** What do the diagnostics' subsystem code, `SIV`, cover,
  and how are their codes formed? Moved to 2026-0113's record, as its
  D1, on 2026-12-12: it touches the library and the service alike, and
  is settled before 2026-0113 starts. That the sieve and `sieved` share
  `SIV` was settled here.

## The plan

None here: each piece's plan is in its own record, written when its
work starts.

## What happened

- **Outcome:** its questions settled and planned, as Done when asked,
  and the item split on 2026-12-12 (D11).
