# To do

## Roadmap 2026-0040, step 7: the classifier from Go

**From:** jdc-lab's session, 2026-12-08 (jdc-lab c47eceb040cf7194d6970e3343cd9ff55e81a775, the roadmap moved with this task)
**Waiting on:** nothing

**What:** done so far (2026-0040's record, "Step 7 begun"): `sieve.Options.Classify` and `-classify` on `cmd/lines` and `chunk` place the lines the sieve leaves and its "Job" lines with the Go classifier; 2026-0079's D17 built and judged. Left:

1. Gather the leftover lines across ads before classifying, sorted, as `classifier.Logits` does within a call: `lines -sieve -classify` takes 9 m 43 s an ad at a time, against 5 m 50 s for all of them at once. Needs the sieve's lines placed first and classified after, so likely a function in `internal/sieve` taking many ads' lines.
2. Make the sieve with the classifier the default of `chunk`, `chunkd`, `view` and `pipeline run`, the chunker's placement retired (2026-0079 ships), with a way to run without the model (CI has none), and the docs and README's Where it stands with it.

**Done when** `chunk` places every ad by the sieve and the classifier, in Go, the test lines scoring as in Python (81% in six kinds), and the record says what it costs in time.
