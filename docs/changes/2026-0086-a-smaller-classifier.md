# 2026-0086. A smaller model for the classifier

**Status:** in progress

**Decisions:** D1 settled: MiniLM-L6 first, then MiniLM-L3 if L6 holds.

**Origin:** roadmap 2026-0086

**Started:** 2026-12-09

## Decisions

- [x] **D1.** Which smaller encoder? sentence-transformers'
  all-MiniLM-L6-v2 first, six layers, 384 wide, as the roadmap
  suggests; if it holds the test lines' 80%, paraphrase-MiniLM-L3-v2
  too, three layers, to see how far depth can go. Settled by the
  maintainer on 2026-12-09. Both share bge-small's uncased BERT
  vocabulary, so the Go tokenizer (2026-0036) reads them unchanged.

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
