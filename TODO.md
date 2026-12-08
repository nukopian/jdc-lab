# To do

## Roadmap 2026-0079: score the maintainer's judgements of where the sieve and the chunker differ

**From:** jdc-lab's session, 2026-12-08 (jdc-lab 484d916902b459a0cfa336d903005262f42544af, step 8 committed with this task)
**Waiting on:** the maintainer's judgements, downloaded from `data/judgements/2026-0079-check.html` as `2026-0079-check.jsonl`

**What:** score his verdicts, in six kinds (`score.Six`), against the sieve's and the chunker's kinds in `data/judgements/2026-0079-check-lines.jsonl`, by difference, weighted by each difference's size over every ad; and against the Claude judge's on the 50 lines it judged. Show him the page, lines and judgements before committing them to the data store.

**Done when** the record says how the sieve and the chunker fare by his judgement, and how far the Claude judge agrees with him.

## Roadmap 2026-0079, step 10: the pages in tabs

**From:** jdc-lab's session, 2026-12-08 (jdc-lab 484d916902b459a0cfa336d903005262f42544af, step 8 committed with this task)
**Waiting on:** nothing

**What:** D11: every page that shows an ad beside its chunks, `chunk -pages` and `chunkd`'s, shows the sieve's chunks and the chunker's in tabs, the sieve's first, the normalised job description following the tab chosen (`internal/page`, whose left panel already has tabs).

**Done when** both pages show both, the sieve's first, and the page tests say so.

## Roadmap 2026-0079, step 11: the comparison

**From:** jdc-lab's session, 2026-12-08 (jdc-lab 484d916902b459a0cfa336d903005262f42544af, step 8 committed with this task)
**Waiting on:** the maintainer's judgements, above

**What:** D9: the sieve and the chunker side by side on every ad, the lines they place differently counted by kind and judged, the judged sets in six kinds, the review panel of 2026-0071, the time, the embedded share; a check of a sample where they agree; and the header's lines, the sieve's weak spot (66% to the rules' 72%), the chunker's terms handling borrowed if it pays. Then whether the sieve is the chunker's default, with the chunker's placement retired.

**Done when** the record says which is the default, and why.
