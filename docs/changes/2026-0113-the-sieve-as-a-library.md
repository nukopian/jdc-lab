# 2026-0113. The sieve as a library

**Status:** open

**Decisions:** D1 settled: diagnostics coded `SIVnnnS`, numbered in
blocks, HTTP's number where the meaning agrees, IBM's severity letters.
D2 settled: each code's HTTP status in the registry, dependencies'
errors wrapped, the 700s banded by stage.

**Origin:** roadmap 2026-0113, split from 2026-0061, whose
[record](2026-0061-the-service-grown-into-a-proof-of-concept.md) keeps
the decisions behind it (D1, D3 to D5, D8)

**Depends on:** 2026-0111

**Started:** not yet; its questions are settled.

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

## The plan

To be written when work starts.

## What happened

Nothing yet.
