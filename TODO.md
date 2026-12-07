# To do

Work for a later session. Each task is removed in the commit that
completes it, and this file with the last.

## Score the maintainer's judgements of Qwen's labels (roadmap 2026-0040, D2)

**From:** jdc-lab's session, 2026-12-07 (jdc-lab 348b4a5bf740c918041795683a80f2aaf6472186, work uncommitted)
**Waiting on:** the maintainer's judgements, `2026-0040-d2.jsonl`, downloaded from the page

**What:** count, for each kind Qwen3.5 4B gave, how many of the lines
drawn the maintainer judged right, and say which kinds pass D2's bar,
34 of 40.

**Why:** D2 keeps a local model's labels for training only once a
sample of each kind is checked. The kinds that pass give the
classifier its labels; those that fail show where the model falls
short, and what the judged kinds say it should have been.

**What's known:**

- **The lines judged:** the data store's
  `judgements/2026-0040-d2-lines.jsonl`, 290: 40 of each kind and all
  10 desirable, each with its flag, the rules' kind and Qwen's label.
  The page is `judgements/2026-0040-d2.html`; how to judge, in
  `judgements/2026-0040-judging.md`.
- **The judgements** download as `2026-0040-d2.jsonl`, one a line: id,
  label, right (true or false), kind (the label when right, else the
  judged kind or `cant_tell`), note, date. Put the file in the store's
  `judgements/`, and show it before committing it.
- **D12 is open:** Qwen gave only 10 desirable of 1,000, so that kind
  can't meet 34 of 40 as written. Report its count, and ask the
  maintainer to settle D12.
- **D11** applies here too: a task under a role heading labelled role
  or responsibilities is ambiguous, not wrong. Count those apart.

**Files:** `docs/changes/2026-0040-sections-the-rules-cant-place-classified.md`,
`docs/PIPELINE.md`, `README.md`; in the data store, `judgements/`.

**Steps:**

1. Check the judgements' ids are the 290 drawn, and count per label:
   right, wrong, can't tell, and D11's ambiguous lines; with what the
   wrong ones were judged.
2. Record it in 2026-0040's What happened, and which kinds pass. Update
   PIPELINE.md, and the README's Where it stands if what the lab can do
   moves.
3. Commit the judgements to the store, and the lab's changes; push,
   and check CI.

**Done when:** the judgements are in the store, and the record says
which of Qwen's kinds pass D2's bar.
