# 2026-0036. The model's tokenizer in Go

**Status:** open

**Decisions:** D1 open: our own WordPiece in Go, or a library. D2 open:
what matching Python means. D3 open: where the tokenizer and the model
live. D4 open: the classifier's input in Go.

**Origin:** roadmap 2026-0036, added 2026-10-30, split from 2026-0011;
taken up on 2026-12-08 for roadmap 2026-0040's step 7, as the
maintainer chose that the sieve (2026-0079) becomes the default once the
classifier runs from Go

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

- [ ] **D1.** Our own WordPiece in Go, or a library? (a) Our own: BERT's
  basic tokenizer and WordPiece, a few hundred lines, reading
  `vocab.txt`, no new dependency but `golang.org/x/text` made direct;
  (b) `github.com/daulet/tokenizers`, Hugging Face's Rust tokenizers
  through cgo, matching by construction, but a Rust library to build and
  ship beside ONNX Runtime; (c) `github.com/sugarme/tokenizer`, a pure Go
  port, larger than we need, its upkeep unclear. Recommended: (a), held
  to Python token for token (D2); (b) only if a difference can't be
  closed.
- [ ] **D2.** What does matching Python mean? Recommended: the same
  input IDs, token types and attention mask as Python's tokenizer for
  every pair the classifier reads, every flagged line of the run with
  its heading and the test lines, checked by a test against a file
  Python writes; and the classifier's kinds from Go the same as from
  Python on the test lines, its logits within 1e-4.
- [ ] **D3.** Where do they live? Recommended: the tokenizer in
  `internal/wordpiece`, reading a model's `vocab.txt`; running the
  classifier in `internal/classifier`, with ONNX Runtime as the demo
  does; the exported model in `models/` (git-ignored), written by
  `python/bin/export_classifier.py`, with its vocabulary and labels
  beside it.
- [ ] **D4.** The classifier's input in Go: the pair, cut to 128 tokens
  as Python cuts it, a line at a time, or in batches padded to the
  longest? Recommended: batches, padded, with the attention mask, as
  Python runs it, the batch's size a setting; a line's kind doesn't
  depend on the others in its batch, which a test checks.
