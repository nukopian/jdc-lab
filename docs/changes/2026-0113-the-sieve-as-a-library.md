# 2026-0113. The sieve as a library

**Status:** shipped in v0.15.0

**Decisions:** D1 settled: diagnostics coded `SIVnnnS`, numbered in
blocks, HTTP's number where the meaning agrees, IBM's severity letters.
D2 settled: each code's HTTP status in the registry, dependencies'
errors wrapped, the 700s banded by stage. D3 settled: one public
module, library and service together, one version; a deployer's
repository imports it.

**Origin:** roadmap 2026-0113, split from 2026-0061, whose
[record](2026-0061-the-service-grown-into-a-proof-of-concept.md) keeps
the decisions behind it (D1, D3 to D5, D8)

**Depends on:** 2026-0111

**Started:** 2026-12-14

## Decisions

- [x] **D1.** What do the diagnostics' subsystem code, `SIV`, cover,
  and how are their codes formed? On 2026-12-12, at the maintainer's
  wish, in the style of IBM's mainframe messages, whose rigour tells a
  reader whose a message is, which it is and how bad, before a word of
  it is read:
  - **Form:** `SIVnnnS`: `SIV`, a three-digit zero-padded number, and
    a severity letter, as `SIV413E`. Each number has one severity and
    one meaning, and is never used again.
  - **Severity:** `I` information, nothing wrong; `W` warning, done but
    with a caveat; `E` error, this request or ad failed and the service
    is fine; `S` severe, the service lost a function and carries on;
    `T` terminating, the process stops.
  - **Blocks,** using HTTP's number wherever the meaning agrees, for
    familiarity:

    | Block | For | Examples |
    | --- | --- | --- |
    | 000–099 | Starting, warming up, ready, draining, stopping | `SIV001I` starting, `SIV002I` ready, `SIV003I` draining |
    | 100–199 | Reserved, as HTTP's 1xx has nothing for us | |
    | 200–299 | Outcomes that succeeded | `SIV200I` a batch parsed; `SIV207W` a batch whose ads had mixed outcomes, as HTTP's 207 Multi-Status |
    | 300–399 | Reserved, as redirects don't apply | |
    | 400–499 | The caller's errors | `SIV400E` an invalid request, `SIV413E` a body too large, `SIV422E` an ad that can't be parsed |
    | 500–599 | The service's errors | `SIV500E` an internal error, `SIV503W` busy, shed (a warning: nothing is wrong, and the caller retries), `SIV504E` the deadline reached (the service didn't finish in time, as 504 has it, rather than 408's caller too slow to send) |
    | 600–699 | Artefacts and configuration | `SIV601T` a checksum that doesn't match, `SIV602T` an artefact missing, `SIV610W` no classifier mounted, rules alone |
    | 700–799 | The sieve's own processing | `SIV701W` an ad cut at its size limit |
    | 800–899 | Telemetry and flags | `SIV801W` the telemetry exporter failing, which fails open |
    | 900–999 | Defects | `SIV900S` a panic recovered, always a bug to report |

  - **HTTP:** a request that fails answers with the code's number as
    its status, `SIV413E` as 413; a code outside 400 to 599 never sets
    the status.
  - **Replacing 2026-0061's string codes** (its D8): a failure's body is
    `{"code": "SIV503W", "message": "Busy: retry after 1s"}`, and each
    ad's status in a batch carries its code. A message is a template
    whose inserts are ids, counts and sizes, never an ad's text.
  - **The library and `sieved` share them.** One registry, a Go file,
    lists every code with its severity, template, meaning and what to
    do; `docs/DIAGNOSTICS.md` is generated from it, as a manual of
    messages and codes; a test checks every code used is registered,
    and every code registered is used. A `Diagnostic` type implements
    `error`, so callers match codes with `errors.As`; logs and spans
    carry the code as an attribute, so a search for `SIV6` finds every
    artefact's trouble.
- [x] **D2.** Three refinements to D1, opened on 2026-12-12 after
  mapping which parts of the sieve emit which blocks, and settled as
  written the same day, at the maintainer's word. The blocks group
  messages by subject, not by the part that emits them: `SIV504E`, an
  ad the deadline wasn't reached for, may come from the library or the
  handler, and is one meaning either way. That stays, and these keep it
  honest:
  1. **Each code's HTTP status is a field of the registry,** defaulting
     to the code's number when that's a registered status, and set
     where it isn't. Under D1 as written, the number is the status, but
     distinct failures share a status: a body too large and a batch
     with too many ads are both 413, and an unknown artefact and
     malformed JSON are both 400. The second of each needs a number of
     its own, and `SIV431E` would answer HTTP 431, Request Header
     Fields Too Large. The registry's test checks that every status is
     a registered one, and that a code numbered as a registered status
     doesn't map to a different status.
  2. **The prefix names who reports, not what failed.** Errors from the
     sieve's dependencies (grammar, scalar, ONNX Runtime, the OTLP
     exporter) never surface as they are: each is wrapped in a `SIV`
     code that says what it means for the caller, with the original
     kept as its cause for `errors.Unwrap`. If grammar or scalar ever
     number their own messages, they take prefixes of their own, and
     the sieve still wraps them. `SIV` covers what ships in the sieve's
     repository (the library, the handler package and `sieved`), which
     move and are released together (idea 2026-0117); which package
     emitted a message is told by OpenTelemetry's instrumentation scope,
     not by the code.
  3. **The 700s, the sieve's own processing, are banded by stage,**
     as the block most likely to grow: a band for each stage, its width
     and order to be settled with the first codes there, so a code's
     number says which stage spoke, and a stage's codes don't scatter
     as they're added in turn.
- [x] **D3.** Is the library a module of its own, which the lab and the
  service each import, or is the service's own module the library? The
  service's, on 2026-12-14, at the maintainer's word: one public Go
  module is both, as deployed Go services often are, serving some
  callers over HTTP and others in their own process. It refines
  2026-0061's D1 and D9 without undoing them:
  1. **One module, laid out as a service that is also a library:** the
     sieve's core, built with plain options and its classifier and
     embedder passed in; the request and result types, shared by
     importers and HTTP callers alike; the HTTP handler package; a
     package that builds the classifier and options from the
     environment, as `internal/placing` does from flags; and the thin
     `sieved` command. The rules, grammars and stages stay internal.
  2. **One semantic version covers the library and the API.** A change
     an importer would notice, or an HTTP caller, is a major or minor
     release; a change to the output alone is in the version stamp.
  3. **Public, so the lab can import it.** A public module can't
     require a private one, so a private home would leave the lab a
     copy to drift. Nothing in it describes how anyone deploys it, and
     the classifier's model and the learned headings stay out, mounted
     read-only as 2026-0061's D7 has it.
  4. **A deployer keeps a thin repository of its own** that imports the
     module: its workers calling the sieve in process, its own
     telemetry behind OpenTelemetry's API, and its deployment. Nothing
     of that comes back into the module. The proof of concept is built
     with that shape in mind, not with a cluster's machinery.

  It's built in the lab first, as D1 has it, and moves to a repository
  of its own whole, the service with it (idea 2026-0117). No
  repository is made before then, the module's or a deployer's: its
  import path changes when it moves, so nothing should import it
  before 0117, which costs nothing while the rules still change daily.

## The plan

The library half of the module D3 describes, built in the lab under
`pkg/`, the folder for what other modules may import, so that the
module moves out whole at idea 2026-0117. Four steps, each committed
when it passes:

1. **Types and diagnostics,** in `pkg/sieve`: the request (a batch of
   ads, each an id, a title and its HTML, and the artefacts wanted:
   `text`, `chunks`, `facts`), the result (for each ad its status, a
   `SIV` code when it failed, and only the artefacts asked for), and the
   version stamp. The `SIV` registry, as D1 and D2 have it: one Go file,
   a `Diagnostic` type implementing `error`, `docs/DIAGNOSTICS.md`
   generated from it, and a test that every code used is registered and
   every code registered is used.
2. **The sieve,** `sieve.New(Options)` and `Parse(ctx, Request)`: plain
   options, the classifier and the embedder as interfaces passed in
   (2026-0061's D4), rules alone without a classifier; the batch placed
   together, as `internal/sieve`'s blocks are; the context's deadline
   honoured between ads, ads not reached `SIV504E`; the version stamp
   made from a manifest of the artefacts' checksums (the learned
   headings, the classifier's model), checked when the sieve is built;
   OpenTelemetry's API only, a span for each batch with counts and
   timings, never an ad's text. Its tests sit in `sieve_test`, and one
   checks the output depends only on the input and the version stamp.
3. **The classifier, public:** `pkg/sieve/onnx`, an adapter over
   `internal/classifier` that satisfies the classifier interface, so a
   caller outside the lab can have it, with ONNX Runtime; and a package
   that builds the options from the environment, as `internal/placing`
   does from flags, which `placing` then uses.
4. **chunkd on the library,** its pages and `/api` answers unchanged,
   checked over 500 ads before and after; the package's documentation
   and runnable examples say how to call it. PIPELINE.md gets a section
   on the library, the README's Layout a row for `pkg/`, and the
   CHANGELOG a line.

**Done when** chunkd runs on the library with its pages unchanged, and
the library's documentation and examples say how to call it.

## What happened

- **Steps 1 and 2, 2026-12-14,** in one commit, as the registry's test
  (every code registered is used) needs `Parse` to use the codes.
  `pkg/sieve` has the types, the `SIV` registry with seven codes, of
  which the two for artefacts, `SIV601T` and `SIV602T`, wait for step
  3, which first uses them, and `New` and `Parse`. A batch is placed
  together, so the classifier is asked of all its lines at once; if it
  fails, each ad is placed alone, so only a bad ad fails, a panic
  included (`SIV900S`). The deadline is checked before the batch and
  passed to the classifier: an ad not reached is `SIV504E`. The
  version stamp is the module's version, or `devel` and its commit in
  the lab, with a checksum of the learned headings and the classifier's
  id. A test checks the library's chunks are the lab's sieve's; another
  that two sieves built alike answer alike. OpenTelemetry's API, v1.48,
  is the one new dependency. The embedder stays out until the vectors
  artefact needs it, rather than an option nothing reads.
- **Step 3, 2026-12-14:** `pkg/sieve/onnx` gives the classifier to a
  caller outside the lab: it loads only once `model.onnx`, `vocab.txt`
  and `labels.txt` match their manifest, `SHA256SUMS`, as
  `sha256sum` writes it (`SIV601T` or `SIV602T` if not), and its id in
  the version stamp is its folder and the model's checksum. One call
  runs at a time. `OptionsFromEnv` reads `$SIEVE_CLASSIFIER` and
  `$SIEVE_LEARNED`. Changed from the plan: `internal/placing` doesn't
  use it, as it builds `internal/sieve`'s options, not the library's,
  for programs that still use `internal/sieve` directly; it goes when
  they move to the library. With the classifier, the library's chunks
  are tested to be the lab's sieve's, as on rules alone.
- **Step 4, 2026-12-14:** chunkd's pages read more than the library
  gave, so, at the maintainer's word, its `Chunk` gained what placed
  it, its fields and facts and its unmapped tokens, and its result the
  ad's totals, with the chunks. `internal/service` places an ad through
  the library and draws the pages from its types; `placing.Library`
  builds the library's sieve from chunkd's flags. Over 500 random ads,
  with the classifier, chunkd's API answers and pages were compared,
  byte for byte, with the build before: 9 differed at first, as the
  library's ad had one location and the lab's sieve reads two, the
  place as written and its canonical form, so `Ad` takes `Locations`;
  then none differed, pasted ads too. The service's test that a pasted
  ad's chunks equal `internal/sieve`'s, field for field, passes.

- **The wash-up, 2026-12-14,** before `sieved` builds on the API: an
  audit of the library and what it touched, with a reviewer given the
  code alone, each finding reproduced and given a failing test before
  its fix. Over 500 ads chunkd's pages and answers were the same, byte
  for byte, before and after, and every pipeline stage was unchanged.
  Fixed, worst first:
  1. **The version stamp didn't change with the code.** Under `go run`
     and in tests it was `sieve devel` whatever the code, and it named
     neither grammar's nor scalar's version, though an importer's build
     may choose newer ones, nor a replaced module's. A cache keyed on it
     (2026-0116) would have served stale answers. It now names all
     three modules, and the checksum of the program itself where any of
     them isn't a release.
  2. **The classifier's id named its model alone,** so labels in
     another order, which change every answer, kept the stamp. It now
     covers all three files' checksums.
  3. **A failing classifier was blamed on each ad,** as `SIV422E`,
     whose action says sending it again gives the same answer, after
     the classifier was asked again of every ad alone: 51 calls for 50
     ads. It now fails the batch once as `SIV500E`, the sieve's fault;
     only a panic places each ad alone. `SIV422E` stays, at the
     maintainer's word, for what it says: an ad with no text, neither a
     title nor a word in its description, which came back `ok` and
     empty, fails alone with it now.
  4. **An artefact asked for twice came back twice:** 14 chunks for 7.
  5. **The manifest refused binary mode** (`sha256sum -b`, `shasum
     -b`), whose `*` it meant to read; took the last of a file named
     twice, so a wrong first line passed; and read a file outside its
     folder. Each is refused or read now, blank lines and upper-case
     sums too.
  6. **A recovered panic lost its stack,** so "report it" had nothing to
     report: it's logged with the code now.
  7. **Bad learned headings were `SIV400E`,** the caller's error, at
     `New`, with "learned headings" said twice: `SIV602T` now.
  8. **`TestCodesUsed` counted comments,** so `PanicRecovered` passed
     with its one use deleted; it reads the code's identifiers now.
  9. `SIV504E`'s meaning said the ads before it were placed, but a batch
     is reached or not as one; the classifier checks the deadline once
     it has its turn, not before it waits; PIPELINE.md's link to the
     item's roadmap entry, gone since it shipped, points at this record.

  Left, and why (the first two and the wire format are open decisions
  in [2026-0114's record](2026-0114-sieved-the-service.md), D1 to D5):
  - **A classifier call, once started, runs to its end,** so a batch
    can come back placed after its deadline. Stopping between the
    classifier's batches means changing `internal/classifier`, which
    other programs use; `sieved` (2026-0114) owns the deadline, and
    decides whether a late answer is kept.
  - **A caller gone and a deadline reached are both `SIV504E`.** Only
    the service sees a caller go; 2026-0114 can give it a code.
  - **The classifier's lock, one call at a time, costs nothing
    measurable:** 64 ads took 1.0 s one after another, and 0.9 s with
    2, 4 or 8 at once, the same with a read lock in its place, as ONNX
    Runtime already uses every core. About 60 ads a second, with the
    classifier, on this machine. It stays, so that `Close` waits.
  - **Checking the manifest reads every artefact,** the model's 91 MB
    in about 0.3 s, once a process: kept. A file changed between its
    check and its load isn't caught; the artefacts are mounted
    read-only (2026-0061's D7).
  - **chunkd's `Chunk` ignores the request's context, and flattens the
    diagnostic to text:** chunkd is the lab's viewer; `sieved` is the
    pattern to copy.
  - **The wire format, for 2026-0114 to settle before callers use it:**
    an ad's token totals are left out when zero, so zero reads as not
    asked for; `Use`'s `"leave out"` has a space where `Status` has
    `not_reached`; and facts come both in the details chunk and flat,
    which suits chunkd's pages and a caller wanting facts alone.

**Outcome against Done when:** met. chunkd runs on the library with
its pages unchanged, and the package's documentation, its runnable
example and PIPELINE.md's section say how to call it. Left for later
items: the other programs still call `internal/sieve` directly, and
`internal/placing` builds both; the embedder comes with the vectors
artefact; `sieved` is 2026-0114.
