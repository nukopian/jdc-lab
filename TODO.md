# To do

## Do roadmap 2026-0088: all pay in the embedded benefits

**From:** jdc-lab's session, 2026-12-09 (jdc-lab b3e46fe71742f5d90b417f3f206c791b463a011e, v0.10.0)
**Waiting on:** nothing

**What:** every line of pay goes into the sieve's embedded benefits
chunk, bare figures too ("£50k - £65k base salary"), its figures still
facts in the details' metadata. The maintainer decided it on 2026-12-09,
reading ad 225682393, revising 2026-0087's D1, which embedded only pay
described as a perk. The decision is in ROADMAP.md's idea 2026-0088: no
question is open, so it needs no record of its own beyond a short one.

**What's known:**

- `internal/sieve/kinds.go`, `placeByWhatItSays`: the case
  `l.Kind == sections.Details && hasPay(l.Facts) && grammars.Holds(grammars.CueDescribedPay, withoutTitleWords(l.Text, title))`
  moves a terms line to the benefits (`ByDescribedPay`). For 2026-0088,
  drop the cue condition, or keep the cue for the rule's name and add a
  `ByPay` case for the rest. Facts stay on the line (`l.Facts`), and
  `chunksOf` gathers every line's facts into the details, whatever its
  kind, so the metadata keeps the pay.
- `internal/chunk/normalised.go`, `payLines`: the normalised
  description opens its benefits with the details' pay lines. Once pay
  lines are in the benefits chunk, they'd appear only once: check the
  part isn't doubled, and that pay still comes first.
- Lines of pay the sieve leaves in the details now, over every ad:
  8,881 (kind details, `by` containing "pay", in `cmd/lines -sieve
  -classify=false`), the lines 2026-0088 would move.
- `docs/KINDS.md` has a row "Pay alone (…) | details": it must change
  with this, as must PIPELINE.md's sieve step 3 (the described-pay
  sentence) and the CHANGELOG.

**Steps:**

1. A failing test in `internal/sieve/sieve_test.go`
   (`TestDescribedPayIsABenefit` says a bare figure stays the details:
   change it to the benefits, its pay fact still in the details).
2. The change, then `go test ./...`.
3. Measure, as MAINTAINING.md's Before and after says, and as
   2026-0087's record did: lines moved (`cmd/lines -sieve
   -classify=false` before and after, compared line by line), the
   embedded share (`chunk -json` over every ad, with the classifier,
   about 5 minutes), and the test lines (see the memory note on scoring
   the sieve).
4. Docs in the same commit: KINDS.md's row, PIPELINE.md's step 3 and its
   embedded share, the README's Where it stands share, the CHANGELOG
   line, the idea out of ROADMAP.md, and a line in 2026-0087's record
   saying D1 was revised.
5. Rebuild Mark's run (the standing rule) and show the maintainer the
   store's changes before committing them.

**Check:** the test passes; `cmd/chunk -json 225682393` has "£50k -
£65k base salary" in its benefits chunk and its pay in the details'
facts; the test lines hold at 80%.
