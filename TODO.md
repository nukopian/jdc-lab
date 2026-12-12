# To do

Work for a later session, with enough to do it cold. Each task is
removed in the commit that completes it, and this file with the last
one; it never reaches `main`.

## Take up grammar v0.5.6: phrase needs and an anchored search

**From:** jdc-lab's session, 2026-12-12 (jdc-lab ede3f17ac506e771e8df7b8284b9e39706b8d1d5)
**Waiting on:** grammar v0.5.6, with grammar 2026-0026 and 2026-0032 (grammar's `TODO.md` has the task to release them)

**What:** grammar's next release has two changes the sieve's profile
asked for: phrase needs (grammar 2026-0026), so a search rejects a
line holding none of the words every match needs, as the sieve's cue
searches mostly do; and a search anchored at `^` tried only at the
start (grammar 2026-0032), as `wording.Of`'s is. Take it up, and drop
`MayHold`'s check by hand for the pattern grammar, which phrase needs
now beat.

**Measured already** (2026-12-12, through `go.work`, on grammar's
branches; each grammar record's What happened has every figure): the
sieve over 3,000 ads 5.79 s to 4.25 s (−27%), full serial runs 43.1 s
to 39.2 s wall and 81.5 s to 74.3 s CPU (−9%), every output the same,
byte for byte. `facts.BenchmarkFindSamples` with phrase needs: 606 ms
with `MayHold`'s checks, 571 ms without the pattern grammar's (−6%,
1.7% more allocations), 645 ms without the schedule grammar's too, so
that one stays: Schedule's "M - F" branch keeps its needs weak.

**Files:** `go.mod`, `go.sum`, `internal/grammars/grammars.go`
(`MayHold`, `patternStems`), `internal/facts/skip_test.go`,
`docs/PIPELINE.md` (the table of `facts.Find` by grammar version, and
the paragraph after it), the README's Where it stands if its figures
move, `CHANGELOG.md`.

**Steps:**

1. `git pull --ff-only`; `pipeline run -serial claude/before`.
2. `go get github.com/nukopian/grammar@v0.5.6 && go mod tidy`;
   `GOWORK=off go build ./... && GOWORK=off go test ./...`.
3. In `MayHold`, drop the `Pattern` case and `patternStems`, and say in
   its comment why the pattern grammar needs no check (phrase needs)
   and why the schedule grammar's stays; rework
   `TestSkipLinesChangeNothing` if its counts read `MayHold` for
   Pattern.
4. `BenchmarkFindSamples`, 8 runs each, interleaved, v0.5.5 against
   v0.5.6 without the check, for PIPELINE.md's table: a row for v0.5.6.
5. `pipeline run -serial claude/after`; `pipeline compare claude/before
   claude/after` shows nothing moved but the timings; put them in
   PIPELINE.md beside the table.
6. `scripts/test-all.sh`; commit (`feat:`, with a CHANGELOG line giving
   the figures), push, check CI.

**Done when** the lab is on v0.5.6, the pattern grammar's check is
gone, the figures are in PIPELINE.md, and every output is unchanged.
