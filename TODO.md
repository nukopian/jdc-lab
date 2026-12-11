# TODO

## Finish the fresh judged draw at v0.13.0, and let the pitch rule keep the setting

**From:** jdc-lab's session, 2026-12-11 (jdc-lab 66c462836a4068460a658366801a19dd0cc73416)
**Waiting on:** nothing

**What:** the error rate measured again on the v0.13.0 run, as roadmap
2026-0097 measured it at v0.12.0 (10.9% of lines on the wrong side of
what's embedded; facts 5% wrong), so a reading round's finds can be
weighed against a current rate. One rule fix found while judging comes
with it.

**Why:** v0.13.0's fixes moved about 3,500 of 766,196 lines, too few for
samples of 100 to show; the draw says whether anything else moved, and
whether the maintainer and the Claude judge still agree. They differ on
41 of 200 lines now, against 27 this morning.

**What's known:**

- The run: `data/runs/claude/2026-wash` (`sieve-lines.jsonl`,
  `chunks.jsonl`), v0.13.0's code. Drawn with
  `go run ./cmd/errorrate -seed 2026121102 -name 2026-0097-v0130 …`.
- Lines: the maintainer has judged all 200
  (`data/judgements/2026-0097-v0130-lines-judged.jsonl`), and the Claude
  judge too (`data/runs/claude/2026-wash/judge-out-lines.jsonl`). The
  maintainer's figures before review: embedded wrongly 8 of 99, left out
  wrongly 23 of 100, 9.5% weighted (4.5% to 14.4%); the judge's, 19.8%.
  The 41 lines they differ on are on
  `data/judgements/2026-0097-v0130-review.html`, both verdicts shown.
- Facts: the Claude judge has judged them; the maintainer's page is
  `data/judgements/2026-0097-v0130-facts.html`.
- The rule fix: the sieve's pitch rule (`employersPitch`,
  `internal/sieve/subject.go`) leaves out a line on its pride, history
  or standing even when it also says what the employer is or does
  ("Founded nearly 70 years ago, this materials processing company are
  one of the largest…"). KINDS.md's tie-break ("When a line is two
  kinds") makes that the summary; only standing alone ("With over 125
  years of history and 12.5 million members…") is the pitch. The
  `itIsOrDoes` cue (roadmap 2026-0106) says what the employer is or does.

**Steps:**

1. The maintainer judges the 41 again on the review page, and the facts
   page, if not done; score both as `errorrate -review` and step 3 of
   2026-0097's record did, the maintainer's final verdicts the rates.
2. A failing test for the pitch rule keeping a line that also states the
   setting, then the fix; run over every ad against
   `data/runs/claude/2026-wash`; the Claude judge on 20 of the lines it
   moves, with their context.
3. The rates, with their intervals, into PIPELINE's What it measured,
   beside 2026-0097's, saying whether they moved and how far a sample of
   this size can tell; the CHANGELOG under Unreleased; 2026-0097's
   record gains a line under What happened pointing to them.

**Done when** the rates at v0.13.0 are in PIPELINE beside v0.12.0's, and
the pitch rule keeps a line that states the setting, judged on 20 lines.
Delete this file with the last step.
