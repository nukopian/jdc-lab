# 2026-0036. The model's tokenizer in Go

**Status:** shipped, unreleased

**Decisions:** D1 settled: our own WordPiece in Go. D2 settled: Python's
IDs, types and mask on every pair, and its kinds, logits within 1e-4.
D3 settled: `internal/wordpiece`, `internal/classifier`, the model in
`models/` from `export_classifier.py`. D4 settled: padded batches, a
line's kind independent of its batch.

**Origin:** roadmap 2026-0036, added 2026-10-30, split from 2026-0011;
taken up on 2026-12-08 for roadmap 2026-0040's step 7, as the
maintainer chose that the sieve (2026-0079) becomes the default once the
classifier runs from Go

**Started:** 2026-12-08, in the commit that settles D1 to D4

**Finished:** 2026-12-08

## Why

2026-0040's classifier, bge-small fine-tuned in the sieve's six kinds,
places with the sieve 82% of the judged test lines, against the rules'
59%, but only in Python. To run in the pipeline, which is Go, it needs
its input made in Go as Python makes it: the line and its heading,
tokenized as bge-small's tokenizer does, token for token. ONNX Runtime
from Go the lab has already (`internal/onnxdemo`,
`github.com/yalue/onnxruntime_go`); a classifier needs no pooling, so
2026-0037's other half isn't needed for it.

## What's known

- bge-small's tokenizer is BERT's, uncased (`tokenizer.json` beside the
  model): text cleaned of control characters and its whitespace made
  spaces; Chinese characters spaced apart; lower-cased and accents
  stripped (Unicode NFD, marks dropped); split on whitespace and
  punctuation; then WordPiece, the longest piece of the vocabulary from
  each word's start, "##" before the pieces after, a word of more than
  100 characters or with no match `[UNK]`. 30,522 pieces.
- The classifier reads a pair, `[CLS] heading [SEP] line [SEP]`, the
  heading's tokens of type 0 and the line's of type 1, cut to 128 tokens
  by taking a token at a time from the longer of the two
  (`train_classifier.py`, `max_length=128`, `truncation=True`).
- `golang.org/x/text`, for Unicode normalisation, is in the module
  already, indirectly.
- The ONNX export of the classifier, 2026-0040's step 6, isn't done;
  `torch.onnx.export` does it, with nothing to install.

## Decisions

- [x] **D1.** Our own WordPiece in Go, or a library? (a) Our own: BERT's
  basic tokenizer and WordPiece, a few hundred lines, reading
  `vocab.txt`, no new dependency but `golang.org/x/text` made direct;
  (b) `github.com/daulet/tokenizers`, Hugging Face's Rust tokenizers
  through cgo, matching by construction, but a Rust library to build and
  ship beside ONNX Runtime; (c) `github.com/sugarme/tokenizer`, a pure Go
  port, larger than we need, its upkeep unclear. Recommended: (a), held
  to Python token for token (D2); (b) only if a difference can't be
  closed.
  **Settled:** Our own, (a), on 2026-12-08, as recommended: BERT's
  tokenizer is small and fully specified, and a Rust library to build
  and ship beside ONNX Runtime costs more than the few hundred lines
  it saves. (b) stays the fallback if a difference can't be closed.
- [x] **D2.** What does matching Python mean? Recommended: the same
  input IDs, token types and attention mask as Python's tokenizer for
  every pair the classifier reads, every flagged line of the run with
  its heading and the test lines, checked by a test against a file
  Python writes; and the classifier's kinds from Go the same as from
  Python on the test lines, its logits within 1e-4.
  **Settled:** As recommended, on 2026-12-08: the same IDs, types and
  mask as Python's tokenizer on every pair, and the same kinds from Go
  as from Python on the test lines, the logits within 1e-4. It's the
  test that makes (a) safe.
- [x] **D3.** Where do they live? Recommended: the tokenizer in
  `internal/wordpiece`, reading a model's `vocab.txt`; running the
  classifier in `internal/classifier`, with ONNX Runtime as the demo
  does; the exported model in `models/` (git-ignored), written by
  `python/bin/export_classifier.py`, with its vocabulary and labels
  beside it.
  **Settled:** As recommended, on 2026-12-08. `tokenizer.json` holds
  the vocabulary rather than a `vocab.txt`, so the export writes
  `vocab.txt` from it, a piece a line in id order, as BERT's own files
  are.
- [x] **D4.** The classifier's input in Go: the pair, cut to 128 tokens
  as Python cuts it, a line at a time, or in batches padded to the
  longest? Recommended: batches, padded, with the attention mask, as
  Python runs it, the batch's size a setting; a line's kind doesn't
  depend on the others in its batch, which a test checks.
  **Settled:** As recommended, on 2026-12-08: batches padded to the
  longest, as Python runs them, so Go's logits can be held to
  Python's; and a test that a line's kind is the same alone as in a
  batch.

## The plan

**Serves:** deployment

**What:** bge-small's tokenizer in Go, and the six-kind classifier run
from Go with ONNX Runtime, both matching Python, for 2026-0040's step 7
to put in the pipeline.

**Steps:**

1. `python/bin/export_classifier.py MODEL`: writes `MODEL/model.onnx`
   (inputs `input_ids`, `attention_mask`, `token_type_ids`, int64, batch
   and length dynamic; output `logits`), `MODEL/vocab.txt` and
   `MODEL/labels.txt`, and checks ONNX Runtime's logits against
   PyTorch's on a few pairs. With `--pairs IN OUT`, it writes for each
   pair in IN Python's encoding and logits, for Go to be held to (D2).
2. `internal/wordpiece`: the normaliser, the pre-tokenizer, WordPiece,
   the pair cut to 128 tokens longest first, and batches padded to the
   longest. Its tests: Python's encodings of a committed set of made-up
   strings that reach each rule (accents, CJK, control characters,
   punctuation, words over 100 characters, a word with no match, long
   pairs of each shape), in `internal/wordpiece/testdata`.
3. Every pair the classifier would read (the 55,678 lines of the run the
   sieve leaves, with their headings, and the 214 test lines) tokenized
   by both, compared token for token by a check that reads Python's file
   from `models/`; any difference closed, or the record says why it
   can't be (D1's fallback).
4. `internal/classifier`: loads `model.onnx`, its vocabulary and labels,
   and places pairs in batches (D4), returning each pair's kind and
   logits. Its tests: the test lines' kinds the same as
   `test-labels.jsonl`, the logits within 1e-4 of Python's, a line's
   kind the same alone as in a batch; skipped, saying so, when the model
   or ONNX Runtime isn't there.
5. The time it takes for the lines the sieve leaves, in the record.

**Done when** Go encodes every pair as Python does, and places the test
lines as Python does, their logits within 1e-4; the record says how
long the run's leftover lines take; docs/SETUP.md and PIPELINE.md say
how to export and check the model.

## What happened

- **Outcome:** done as planned. Go encodes all 55,978 pairs, the run's
  55,678 lines the sieve leaves with their headings and the 300 test
  lines, as Python does, token for token, type for type and mask for
  mask, at the first try; and 28 made-up pairs that reach each rule
  (accents, CJK, control and unassigned characters, punctuation, long
  words, every shape of cut), committed in `internal/wordpiece/testdata`.
  Go encodes the 55,978 in 0.9 s. The classifier from Go gives
  Python's kinds on all 300 test lines, its logits within 1.0e-5 of
  PyTorch's, and a line's kind is the same alone as in a batch.
- **What Python's tokenizer does that the plan didn't say:** an empty
  line encoded alone is read as no line at all ([CLS] [SEP], not
  [CLS] [SEP] [SEP]), but in a batch, as train_classifier.py encodes,
  as an empty line; `export_classifier.py --pairs` encodes as a batch of
  one, to match training. Control characters dropped are those of
  Unicode's Cc, Cf, Co and Cs, but not unassigned ones (Cn), which the
  Rust library keeps; and "İ" loses its dot, as NFD comes before lower
  case.
- **The time,** on the M2, for the 55,678 lines the sieve leaves:
  15 m 30 s in batches of 128 in their order, as Python runs them;
  5 m 50 s sorted by length first, so a batch is padded little, in
  batches of 8, now the default. On 5,000 of the lines, sorted: 33 s in
  batches of 8, 37 s of 16, 38 s of 32, 42 s of 64, 49 s of 128;
  unsorted, 78 s of 32 and 89 s of 128. The kinds were the same each
  way. The sieve itself takes about 39 s over every ad, so the
  classifier is most of the time; ONNX Runtime's threads were left at
  its default, every core.
- **Changes from the plan:** the sorting, which the plan didn't foresee,
  and `internal/classifier` starting ONNX Runtime through
  `internal/onnxdemo`'s `Start`, rather than a copy of it.

