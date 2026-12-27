# To do

## Decide whether to drop MayHold's checks for a digit

**From:** grammar's session, 2026-12-27 (grammar a3e7bd8ef91b6d3efe14fc2cd134f3622acacf02)
**Waiting on:** the next grammar release, after v0.6.1

**What:** in `internal/grammars/grammars.go`, `MayHold` checks for a digit
before running `Pay`, `Hours`, `Postcode` and `Figure`. grammar rejects
such a line itself, and from that release it does so without allocating,
except for the empty array `Items` reads. Dropping the check is less to
keep in step with the grammars.

**What's known:** `BenchmarkFindSamples` over 2,000 ads, five runs each,
on an Apple M2, with grammar's checkout: 559 ms and 2.03 million
allocations with the checks, 571 ms and 2.21 million without. The
difference in time is within the noise (p=0.095). `find` in
`internal/facts/facts.go` could ask for `Length` before `Items`, which
may save the rest. `Schedule`'s check should stay: grammar's own needs
can't be as sharp.

**Steps:**

1. Take up the grammar release, and run the tests.
2. Try `Length` before `Items` in `find`, and measure again with the
   check and without.
3. If it's as quick without, drop the four from `MayHold`, and rework
   `TestSkipLinesChangeNothing`'s count of lines skipped by every
   grammar, which reads `MayHold` for `Pay`.

**Done when** the checks are gone, or kept with the new numbers in
`MayHold`'s comment, and the facts read from the samples are unchanged.

The same release ends lines where Raku does, so `\n` and `$$` know
`\r\n`: jdc-lab's tests pass with it.
