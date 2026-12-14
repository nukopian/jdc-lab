# TODO

## The sieve as a library (roadmap 2026-0113)

**From:** jdc-lab's session, 2026-12-14 (jdc-lab 94028ae, work uncommitted)
**Waiting on:** nothing

**What:** the four steps of the plan in
[2026-0113's record](docs/changes/2026-0113-the-sieve-as-a-library.md#the-plan):
types and diagnostics in `pkg/sieve`; `sieve.New` and `Parse`; the
classifier public in `pkg/sieve/onnx`, with options from the
environment; chunkd on the library, with docs.

**Why:** the library half of the one public module, library and
service, that 0113's D3 settled; `sieved` (0114) builds on it.

**Open, for step 4:** chunkd's pages read more than the library gives
(each chunk's `placed_by`, fields and facts, the token totals, the
normalised parts). Proposed: the library's `Chunk` gains `PlacedBy`,
`Fields` and its own `Facts`, and `AdResult` the token totals, and the
pages are drawn from the library's types, their output unchanged.
Waiting on Iain's word.

**What's known:** the decisions are in 0113's record (D1 to D3) and
2026-0061's (D3 to D8: the contract, the classifier passed in, the
version stamp, deadlines, a status for each ad, OpenTelemetry's API
only). The sieve today: `internal/sieve`'s `Options` (`Classify`,
`Learned`, `Sentences`) and `ManyAds`; `internal/placing` wires the
classifier and learned headings from flags; `internal/service` is
chunkd; `chunk.Ad` has the chunks and `Normalised`, the text. The
artefacts: `models/classifier-minilm-l6-six/model.onnx` and
`data/learned/headings.txt`.

**Steps:** one commit each, ticking the record's What happened as you
go. Steps 1 to 3 are done (b9035b2, 64c593d). Left: 4, chunkd on it, checked over 500 ads
before and after, with PIPELINE.md, the README's Layout, CLAUDE.md's
and CLAUDE.layout.md's layouts (`pkg/`) and the CHANGELOG.

**Done when** the record's Done when holds, the item moves out of Now
in the commit that adds its CHANGELOG line, and this task goes.
