# 2026-0086. A smaller model for the classifier

**Status:** open, reopened 2026-12-09

**Decisions:** D1 settled: MiniLM-L6 first, then MiniLM-L3 if L6 holds. D2 settled: if L6 falls short, distil it from bge-small. D3 settled: judge it by where its lines cross embedded and left out.

**Origin:** roadmap 2026-0086

**Started:** 2026-12-09

**Finished:** 2026-12-09

## Decisions

- [x] **D1.** Which smaller encoder? sentence-transformers'
  all-MiniLM-L6-v2 first, six layers, 384 wide, as the roadmap
  suggests; if it holds the test lines' 80%, paraphrase-MiniLM-L3-v2
  too, three layers, to see how far depth can go. Settled by the
  maintainer on 2026-12-09. Both share bge-small's uncased BERT
  vocabulary, so the Go tokenizer (2026-0036) reads them unchanged.

- [x] **D2.** If MiniLM-L6 falls short, can bge-small teach it? Yes, by
  distillation, settled with the maintainer on 2026-12-09, after the
  six-epoch run: first the lines bge-small places in a full run added to
  the training set with its labels, none from an ad of the val split or
  the judged test set (2026-0040's D3), each pair of heading and line
  once; then, if that comes close but short, MiniLM-L6 trained on
  bge-small's probabilities for each kind, which needs a change to
  `train_classifier.py`.

- [x] **D3.** Is the six-kind score on the 214 hardest lines the right
  test? Not alone, settled with the maintainer on 2026-12-09, after the
  drop: the lab's chunks serve the vector half of fused search, where
  what matters most is whether a line is embedded or left out. Over
  every ad, the two models place 9,210 of 759,167 lines differently,
  and only 3,437 cross between embedded and left out. So a blind sample
  of those is judged, embed or leave out, before the item is closed.

## The plan

**Serves:** deployment.

**What:** retrain the six-kind classifier on a smaller encoder, export
it to ONNX, and run it in the sieve in bge-small's place.

**Why:** the classifier takes about 5½ of the 6 minutes `chunk` spends
over every ad. Running several sessions at once, Core ML, 8-bit
quantization (2026-0083) and learned headings (2026-0081) were each
tried or measured first, and none is enough. A model half as deep
should be about twice as fast.

**What's known:** bge-small was trained with
`python/bin/train_classifier.py --kinds 6` on the training set in the
private data store (`data/training/2026-0040/train.jsonl`), in about
27 minutes on an M2, and exported with `python/bin/export_classifier.py`
to `models/classifier-bge-small-six`, which `internal/classifier` loads
(`classifier.Dir`).

**Steps:**

1. Train MiniLM-L6 as bge-small was, into
   `models/classifier-minilm-l6-six`, with the test lines labelled, and
   export it.
2. Score the test lines with it in the sieve, as 2026-0088 did (the
   sieve's lines with the classifier, scored by `cmd/testscore -kinds
   6`), and time `chunk -json` over every ad against bge-small, both on
   the same machine, one after the other.
3. If L6 holds 80%, the same for MiniLM-L3.
4. Keep the fastest that holds 80%: `classifier.Dir` names it, SETUP.md's
   commands train and export it, PIPELINE.md's figures are refreshed;
   or drop the item with its figures here.

**Done when** the smaller model is kept if the test lines score as well
as bge-small's 80% and a run is measurably faster, or dropped with its
figures in the record.

## What happened

- **MiniLM-L6, three epochs** (`models/classifier-minilm-l6-six`): 94.9%
  of the val lines right (92.9%, 94.3% and 94.9% by epoch, still
  rising), in 34 minutes beside other runs. Exported, ONNX Runtime
  within 3e-6 of PyTorch; 91 MB against bge-small's 134 MB. It runs in
  Go unchanged, the vocabulary the same.
- **Timed,** one run after the other with nothing beside them, `chunk
  -json` over all 29,597 ads: bge-small 378 s, MiniLM-L6 215 s, 1.76
  times faster.
- **The test lines,** the sieve's labels scored by `cmd/testscore -kinds
  6`: bge-small 80%, MiniLM-L6 76%, the loss mostly on the unmapped lines
  (82% to 75%); 16 of the 300 differ. The classifier alone: 75% and 72%.
  Short of Done when's 80%, so, by D1, MiniLM-L3 isn't tried.
- **Next, at the maintainer's say (2026-12-09):** MiniLM-L6 trained for
  six epochs, as its val was still rising, before the item is dropped;
  and the model kept in `models/`, unused, should later changes make it
  worth retrying.
- **MiniLM-L6, six epochs** (`models/classifier-minilm-l6-six-e6`): val
  95.1%, but the test lines, the classifier alone, 70%, against 72% for
  three epochs and 75% for bge-small: it fits the training lines better
  and the hard lines worse. Not run in the sieve; more epochs don't help.
- **Distilled,** as D2 says (`models/classifier-minilm-l6-six-distil`):
  MiniLM-L6, three epochs, on the training set and 34,226 lines
  bge-small placed in a full run, labelled by it, none from an ad of the
  val split or the judged test set, each pair of heading and line once:
  87,543 to train on. Val 94.9%; the test lines, the classifier alone,
  71%, against 72% without and 75% for bge-small. No closer, so, by D2,
  bge-small's probabilities aren't tried. The set was built in the
  session's scratch space and isn't kept.
- **Outcome:** against Done when, dropped: no smaller model holds the
  test lines' 80%. MiniLM-L6 is 1.76 times faster but 4 points worse in
  the sieve, and neither more epochs nor bge-small's labels help, as a
  colleague trying MiniLM-L6 for other classification also found. The
  three MiniLM-L6 models stay in `models/`, unused, should the lines left
  to the classifier change enough to retry one.
- **What's left:** the classifier's time, 378 s of a run, is cut by
  sending it fewer lines: 2026-0089 and the heading fixes settle more by
  rule.
- **Reopened** the same evening, at the maintainer's word, by D3. The
  full runs compared (`lines -sieve` with each model, the same code,
  2026-12-09): 60,706 lines placed by a classifier, 9,210 placed
  differently (1.2% of all lines), most between kinds embedded either
  way (role and summary 2,277, summary and requirements 1,604); 3,437
  cross between embedded and left out. **New Done when:** MiniLM-L6 is
  kept if, on a blind sample of 100 of the crossing lines, judged embed
  or leave out, it's right about as often as bge-small; otherwise the
  drop stands, with those figures.

