# TODO

## A wash-up of the sieve as a library, before sieved

**From:** jdc-lab's session, 2026-12-14 (jdc-lab 008b2ec217ec3f55cd9bc8d32161355249b7618e)
**Waiting on:** nothing; do it before starting roadmap 2026-0114

**What:** a wash-up of roadmap 2026-0113's work, as the practice's
wash-ups have it, scoped to the library and what it touched: errors,
bad wiring, inefficiency, inconsistency and slop.

**Why:** `sieved` (0114) builds on the library's API, and 0113 went in
over one afternoon, in four steps. Faults in it are cheapest to fix
before a service and its callers depend on them.

**What's known:** the work is 8f45cd8 to 008b2ec on `develop`, about
1,330 lines of Go. The files:

- `pkg/sieve`: `doc.go`, `types.go`, `diagnostics.go` (the `SIV`
  registry), `manifest.go`, `sieve.go` (`New`, `Parse`), and their tests
  and `example_test.go`; `docs/DIAGNOSTICS.md`, generated from the
  registry by `go test ./pkg/sieve -update`.
- `pkg/sieve/onnx/onnx.go`: the classifier, its manifest check, and
  `OptionsFromEnv`.
- What it touched: `internal/service/service.go` (chunkd on the
  library, `chunksOf`), `internal/placing/placing.go` (`Library`),
  `cmd/chunkd/main.go`, and the docs: PIPELINE.md's "The sieve as a
  library", SETUP.md's manifest step, the README, the CHANGELOG, and
  [0113's record](docs/changes/2026-0113-the-sieve-as-a-library.md).

Places worth a hard look, noticed while building it:

- `Parse`'s fallback, which places each ad alone when the batch fails:
  is a classifier's error told apart from a bug, and does a deadline
  reached mid-batch give `SIV504E`, not `SIV422E`?
- `buildVersion`: what the stamp says in the lab, in a module that
  imports this one, and in a test binary.
- `Checked`: a manifest naming a file twice, paths with folders, and
  reading every artefact's bytes each time a classifier loads.
- `onnx.Classifier`'s lock, one call at a time: correct, but the cost
  for 0114's concurrent requests should be known, not guessed.
- `TestCodesUsed` counts names by regular expression: could a comment
  or a string make an unused code look used?
- The public types against `internal/chunk`'s: names, JSON tags,
  `omitempty`, and whether `Facts` both per chunk and flat is right.
- Docs: every link resolves, the figures match, and nothing public
  describes how anyone deploys it.

**Steps:**

1. Save the outputs first: `pipeline run claude/before`, and the 500
   ads' chunkd answers as the 0113 record describes, to show at the end
   that nothing else moved.
2. Audit the files above, with a fresh reviewer for an unanchored read,
   given the code, not these notes.
3. Reproduce each finding before reporting it, and rank them.
4. Write a failing test before each fix; fix the small ones in place.
5. Rerun the checks: `scripts/test-all.sh`, `GOWORK=off go test ./...`,
   `pipeline compare` against `claude/before`, and the 500 ads.

**The day's log:** Iain keeps a log of the day's work outside the
repository; the memory note `sieving-out-chunks-doc` says where, and
how to edit it. Add a row for the wash-up's results, findings and
fixes, with any figure that moved, and go on adding a row after each
piece of work, or hourly, until Iain says stop. Leave its wrap-up
section alone until he says to close it.

**Done when** each finding is fixed with its test, or recorded as left
and why, in 0113's record under What happened; the most egregious are
in the CHANGELOG's line for 0113, with what each would have broken;
the checks show nothing else moved; CI is green; and this task goes.
