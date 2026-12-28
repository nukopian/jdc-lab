# To do

## Take up grammar v0.10.0, and its native matches

**From:** grammar's session, 2026-12-28 (grammar e0c17a5364275dd0240e8212c60f006e0ee69742)
**Waiting on:** nothing; v0.10.0 is out

**What:** require grammar v0.10.0, make the grammars' two code assertions
native, and read facts from native matches. A native match is plain Go
values, with no scalar data built for it, so it's quicker to get and read.

**What's known:** tried on grammar's checkout before the release. The
pipeline's output over 29,597 ads was the same in every file, with this
code as it was and with the assertions native, and so were all 120,439
facts. Reading the facts of 2,000 ads, medians of five runs on an Apple M2:

| | Time | Allocations |
|---|---|---|
| as it was | 526 ms | 2.01 million |
| the two assertions native | 467 ms | 1.40 million |
| the facts read natively too | 444 ms | 1.03 million |

- **The assertions are done, but uncommitted,** in the working copy's
  `internal/grammars/grammars.go`: `pay` and `implausible` use
  `grammar.AssertionNative`. They need v0.10.0, so they don't build with
  the v0.9.0 `go.mod` names. If the edit has gone, it's small: each reads
  the same captures with `m.Get("cur").Defined()` and `Text()`.
- **Reading facts natively was tried in a copy and not kept.** In
  `internal/facts/facts.go`, `all` would call `FindAllNative` and return
  `[]grammar.Match`, and `fact`, `payOf`, `amount`, `scheduleOf` and the
  rest would take a `grammar.Match`, reading `m.Get("num").Text()` for
  `m.At("num.~")`, and `m.All` for a capture that repeats.
- **`Actions` panics now** if it's given a map of the wrong type. Nothing
  here uses actions.

**Steps:**

1. Save a run with `pipeline run claude/before`.
2. Require v0.10.0 (`GOWORK=off go get github.com/nukopian/grammar@v0.10.0`),
   and commit it with the native assertions.
3. Read the facts natively, and measure with `BenchmarkFindSamples`. Keep
   it if it pays for the change.
4. Run `scripts/test-all.sh`, with `GOWORK=off` too, and show with
   `pipeline compare` that nothing moved.
5. Look at `MayHold`'s checks for a digit again, only if reading natively
   is kept: they stay because a search that finds nothing made an empty
   array, and `FindAllNative` may not.

**Done when** `go.mod` names v0.10.0, the assertions are committed, the
facts are read natively or the numbers say why not, and every fact and
stage's output is unchanged.
