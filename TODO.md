# To do

Work for a later session. Each task is removed in the commit that
completes it, and this file with the last.

## Try the local labelling models on D2's check (roadmap 2026-0040, step 4)

**From:** jdc-lab's session, 2026-12-04 (jdc-lab 46db4d407fb83a928aa551bb34b595b7a714a40c, work uncommitted)
**Waiting on:** nothing, once the two models are down

**What:** run Gemma 4 E2B, then Qwen3.5 4B, through
`python/bin/label_lines.py`: first once over the 214 test lines the
maintainer judged, as a first look, then over D2's sample of 1,000
flagged lines, and lay out 40 of each kind each model gives for the
maintainer to judge. D2 passes a model at 34 of 40 right for each
kind.

**Why:** D2 settled that the flagged lines' training labels come from a
local language model, checked by sample before anything trains on them.
No line goes to a hosted service (D8).

**What's known:**

- **The models:** being downloaded on Friday evening, both at once.
  Hugging Face's rate is per connection, so two downloads together go
  faster than one after the other.
  - `google/gemma-4-E2B-it` into `models/gemma-4-E2B-it`: 10.2 GB, 4.4 GB
    down at 22:30, expected around 00:20.
  - `Qwen/Qwen3.5-4B` into `models/Qwen3.5-4B`: 9.3 GB, 2.8 GB down at
    22:30, expected around 23:05.

  Check that each folder has its `.safetensors` files, and that
  `.cache/huggingface/download` inside it holds no `.incomplete` file.
  If one is missing, download it again (it starts from the beginning).
  Use `HF_HUB_DISABLE_XET=1`: the Xet transfer stalled twice.

  ```
  HF_HUB_DISABLE_XET=1 .venv/bin/python -I -c "from huggingface_hub import snapshot_download; snapshot_download('google/gemma-4-E2B-it', local_dir='models/gemma-4-E2B-it')"
  HF_HUB_DISABLE_XET=1 .venv/bin/python -I -c "from huggingface_hub import snapshot_download; snapshot_download('Qwen/Qwen3.5-4B', local_dir='models/Qwen3.5-4B')"
  ```

- **The labeller:** `python/bin/label_lines.py MODEL LINES OUT`, its
  logic in `python/lib/jdclab/labels.py`, tested. It has not yet been
  run against a real model. It loads with `AutoModelForCausalLM`, but
  Gemma 4 and Qwen3.5 are `…ForConditionalGeneration` models, so it may
  need `AutoModelForImageTextToText`, or the processor in place of the
  tokenizer: try one line first. Its prompt is fixed: don't tune it on
  the 214 test lines, which nothing is trained or tuned on (D3).
- **The test lines:** the data store's `judgements/2026-0040-test-lines.jsonl`
  (300 drawn), with the maintainer's 214 judgements in
  `judgements/2026-0040-test.jsonl`.
- **The rules' current kinds,** for scoring: write them with
  `go run ./cmd/lines data/runs/latest/lines.jsonl`. The scores so far,
  with the method, are in the record's What happened and in PIPELINE.md's
  "Lines for a classifier".
- **The scorer:** `data/runs/claude/2026-0040/score.py`, a scratch script,
  with `pop.txt`, the held-back lines of each flag. It weights each flag's
  judged lines back to all held-back lines, by whether the rules and the
  word-count classifier agreed when the line was drawn; `AMB=1` counts
  D11's ambiguous lines. Usage:
  `python3 score.py TEST-LINES JUDGEMENTS pop.txt [LINES-WITH-KINDS]`. To
  score a model, add its kinds as a third column beside the rules and the
  word-count classifier. If it's to be kept, make it a program with
  tests.
- **D2's sample:** `data/runs/claude/2026-0040/d2-sample.jsonl`, 1,000
  flagged lines of the ads not held back, drawn with seed 4002 (597
  unmapped, 173 employer, 154 wording, 76 header). It's git-ignored
  scratch. Show it to the maintainer before committing it to the store's
  `judgements/`.

**Files:** `python/bin/label_lines.py`, `python/lib/jdclab/labels.py`,
`python/tests/test_labels.py`, `docs/KINDS.md`,
`docs/changes/2026-0040-sections-the-rules-cant-place-classified.md`,
`docs/PIPELINE.md`; in the data store, `judgements/` and
`runs/claude/2026-0040/`.

**Steps:**

1. Check that both models are down (see above). Delete any leftover
   `.incomplete` files.
2. Run `label_lines.py` on one line with each model. Fix loading if
   needed, with a test, and time a line.
3. Label the 214 judged test lines with each model, and score them
   against the maintainer's judgements, per flag, weighted, with and
   without D11, beside the rules (54%) and the word-count classifier
   (53%).
4. Label D2's 1,000 lines with the better model (or both, if time
   allows). Draw 40 of each kind it gives, or all where there are fewer,
   and build a judging page like `cmd/testset`'s. This page asks whether
   each label is right, so the maintainer is shown the label.
5. Record the results in 2026-0040's What happened. Update PIPELINE.md,
   the CHANGELOG, and the README's Where it stands if a figure moves.
   Commit, push and check CI. Show the store's new files before
   committing them.

**Done when:** both models have been scored on the 214 lines, and D2's
page for the better model is in the store, ready for the maintainer to
judge.
