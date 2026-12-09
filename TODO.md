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

## A wash-up, then v0.11.0

**From:** jdc-lab's session, 2026-12-09 (jdc-lab 4fb5f44, work uncommitted)
**Waiting on:** the task above, judging MiniLM-L6, at the maintainer's word

**What:** the practice's wash-up over everything since v0.10.0 (tag on
b3e46fe), then a release, at the maintainer's word, after the MiniLM-L6 task, so
that TODO.md is empty before the tag. Since the tag: 2026-0088, 0029, 0089, 0027, 0080 and 0042
shipped, a dozen fixes, 2026-0086 reopened, 19 items dropped.

**Steps:** as MAINTAINING.md's wash-ups and releases say: save the run
with `pipeline run claude/before`; audit the commits since the tag for
crashes, correctness, inconsistency, inefficiency and slop, with review
agents; reproduce each finding, a failing test before each fix, and show
with `pipeline compare` that nothing else moved; prune Ideas with the
maintainer; wash the rules (the lab's CLAUDE.md says how); check the
README's Where it stands and the roadmap. Then ask before tagging.

**Check:** the findings fixed or recorded, the CHANGELOG's Unreleased
ready to become v0.11.0, and the maintainer asked about the tag.
