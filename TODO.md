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
- Lines, scored: the maintainer judged all 200, the Claude judge too;
  they differed on 41, which the maintainer judged again with both
  verdicts shown, 24 kept and 17 moved to the judge's
  (`data/judgements/2026-0097-v0130-review-judged.jsonl`). Final:
  embedded wrongly 13 of 100 (7.8% to 21.0%), left out wrongly 18 of 100
  (11.7% to 26.7%), 13.5% of every line weighted by pool (7.4% to
  19.5%), against v0.12.0's 10%, 19% and 10.9% (5.5% to 16.4%): no
  measurable change, as v0.13.0's fixes moved about half a percent of
  lines. Kind wrong among the rightly embedded: 27. Four lines carry
  the note "job dressed as perk": what the job is, set out under a
  benefits heading ("Long-term specialist SEND opportunity in [place]"
  under "What's in it for you?").
- Facts: the maintainer judged 6 of 100 wrong (2.8% to 12.5%), against
  2026-0097's 5%; the Claude judge 20. Of the 14 they differ on, about
  10 are wrong by the line itself, checked: so about 16%, the
  maintainer's 6% a floor again. Those misreads are idea 2026-0110. The
  judge was wrong on "£38,000 - £42,000", alone in its line; "£58.75 per
  sleep in" and opt-in overtime at £30 an hour are judgement calls.
- The rule fix: the sieve's pitch rule (`employersPitch`,
  `internal/sieve/subject.go`) leaves out a line on its pride, history
  or standing even when it also says what the employer is or does
  ("Founded nearly 70 years ago, this materials processing company are
  one of the largest…"). KINDS.md's tie-break ("When a line is two
  kinds") makes that the summary; only standing alone ("With over 125
  years of history and 12.5 million members…") is the pitch. The
  `itIsOrDoes` cue (roadmap 2026-0106) says what the employer is or does.

**Steps:**

1. A failing test for the pitch rule keeping a line that also states the
   setting, then the fix; run over every ad against
   `data/runs/claude/2026-wash`; the Claude judge on 20 of the lines it
   moves, with their context.
2. Idea 2026-0110, the facts still misread, promoted and done, at the
   maintainer's wish to have it soon: a failing test for each case, the
   fix in the fact grammars or the sieve's facts step, and the facts of
   every ad compared before and after.
3. The rates, with their intervals, into PIPELINE's What it measured,
   beside 2026-0097's, saying whether they moved and how far a sample of
   this size can tell, and that the maintainer and the Claude judge
   differed on 41 of 200 lines, the maintainer keeping his verdict on 24:
   so the 2026-0105 to 2026-0109 records' "N of 20 right", the judge's
   alone, say so where they're quoted; the CHANGELOG under Unreleased; 2026-0097's
   record gains a line under What happened pointing to them.

**Done when** the rates at v0.13.0 are in PIPELINE beside v0.12.0's, the
pitch rule keeps a line that states the setting, judged on 20 lines, and
2026-0110's cases read rightly.
Delete this file with the last step.
