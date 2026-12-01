# 2026-0040. Sections the rules can't place, classified by their text

**Status:** open

**Decisions:** D1 open: what the model classifies. D2 open: where its
training labels come from. D3 open: the judged test set. D4 open: the
baselines it must beat. D5 open: whether boilerplate is in scope. D6
open: which base model. D7 open: run from Python or Go.

**Origin:** roadmap 2026-0040

## Decisions

- [ ] **D1.** What does the model classify? Each block, read with the
  block before it as a pair, so that a heading informs the text under
  it; the whole text of a section the rules can't place; or that
  section's heading alone. A block read with one neighbour loses the
  heading's scope, which the sections stage carries down to every block
  under it. Recommended: the text of sections the rules can't place,
  and the lines of a list with no heading, as the idea says, leaving
  the rules' structure as it is.
- [ ] **D2.** Where do its training labels come from? The rules'
  confident placements are plentiful but teach the rules' own mistakes,
  and only what the rules can already do; a language model's labels
  reach the rest but carry their own quirks. Recommended: both, with
  each kind's definition written down first, as
  [PIPELINE.md](../PIPELINE.md) gives it, and the language model's
  labels checked by sample before training. Labels that follow
  slightly different conventions do more harm than too few labels.
- [ ] **D3.** The judged test set: how many sections, chosen how, and
  judged by whom? It's never trained or tuned on. Recommended: one set
  of sections, a few hundred, shared with the cheaper ways in the
  roadmap's item (once idea 2026-0041), and chosen where those ways
  disagree most.
- [ ] **D4.** What must it beat? The guess, right for 39 to 43 in 50
  on text the rules couldn't place, and the word-count classifier of
  those cheaper ways, the cheapest model. Recommended: it's taken up
  only if it beats both on the judged set, as the lab prefers the
  cheapest accurate technique.
- [ ] **D5.** Is boilerplate in scope? The same model could judge
  whether repeated text is boilerplate or an employer's own account of
  the role, which the verdict takes too often. Recommended: not until
  2026-0050 and 2026-0051 have fixed what rules can, and then as an
  item of its own if it's needed, which keeps this one within L.
- [ ] **D6.** Which base model? DistilBERT (about 66M parameters) is
  the usual small choice for fine-tuning; `BAAI/bge-small-en-v1.5`
  (about 33M) is already in the lab, smaller, and uses the same kind of
  WordPiece tokenizer. Recommended: try both, and keep the smaller
  unless the larger wins on the judged set.
- [ ] **D7.** Run from Python, offline, or from Go? A classifier
  returns a score for each kind, with no pooling, so from Go it needs
  only 2026-0036's tokenizer and ONNX Runtime, not all of 2026-0037.
  Recommended: offline in Python until it earns its place, then Go.

## The plan

Not yet written: it's written here when work starts.

## What happened

Nothing yet.
