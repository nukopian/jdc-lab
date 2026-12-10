# To do

## A wash-up, then v0.11.0

**From:** jdc-lab's session, 2026-12-09 (jdc-lab 4fb5f44, work uncommitted)
**Waiting on:** nothing (MiniLM-L6 judged and shipped, 2026-12-10)

**What:** the practice's wash-up over everything since v0.10.0 (tag on
b3e46fe), then a release, at the maintainer's word, so that TODO.md is empty before
the tag. Since the tag: 2026-0088, 0029, 0089, 0027, 0080, 0042 and 0086
shipped, a dozen fixes, 19 items dropped.

**Steps:** as MAINTAINING.md's wash-ups and releases say: save the run
with `pipeline run claude/before`; audit the commits since the tag for
crashes, correctness, inconsistency, inefficiency and slop, with review
agents; reproduce each finding, a failing test before each fix, and show
with `pipeline compare` that nothing else moved; prune Ideas with the
maintainer; wash the rules (the lab's CLAUDE.md says how); check the
README's Where it stands and the roadmap. Then ask before tagging.

**Check:** the findings fixed or recorded, the CHANGELOG's Unreleased
ready to become v0.11.0, and the maintainer asked about the tag.
