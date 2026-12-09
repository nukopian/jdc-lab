# To do

## Judge MiniLM-L6 against bge-small where it matters (roadmap 2026-0086)

**From:** jdc-lab's session, 2026-12-09 (jdc-lab 2e012f4bf5df34ee4cfc4eb50cc5a1da0cf265ca, work uncommitted)
**Waiting on:** nothing

**What:** decide 2026-0086 by D3 in its record: on a blind sample of the
lines the two models place differently across embedded and left out,
is MiniLM-L6 (1.76 times faster) right about as often as bge-small?

**What's known:** the full runs of 2026-12-09 compared 759,167 lines;
3,437 cross between embedded (summary, role, requirements, benefits)
and left out (details, boilerplate, uncategorised). The runs were in
the session's scratch space and may be gone: rebuild them with
`go run ./cmd/lines -sieve OUT.jsonl` twice, once as it is and once
with `models/classifier-bge-small-six` swapped for a symlink to
`models/classifier-minilm-l6-six` (put it back after), then compare by
line id. Whether production embeds each chunk on its own or one vector
an ad decides whether the 5,800 lines moved between embedded kinds
matter too: ask the maintainer.

**Steps:**

1. Rebuild both runs, compare by id, and draw 100 of the crossing lines
   at random, each with its heading and ad title, shuffled, without
   saying which model placed it which way.
2. Have the `judge` agent rate each "embed" or "leave out" on a written
   rubric; bring the maintainer only what it can't settle.
3. Score each model on the sample; record it in 2026-0086's record.
4. If MiniLM-L6 holds, point `classifier.Dir` at it, update SETUP.md's
   commands and PIPELINE.md's timings, and ship the item; if not, drop
   it again with the figures.

**Check:** the record has both models' scores on the sample, and the
roadmap and CHANGELOG say what was decided.
