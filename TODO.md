# To do

## Roadmap 2026-0079: the sieve's cues as grammars

**From:** jdc-lab's session, 2026-12-08 (jdc-lab df92fa0b6324d94d9c03a2e14148c6853b035cdd, step 7 committed with this task)
**Waiting on:** nothing

**What:** the sieve's own cues, Go patterns in `internal/sieve` today
(applying, notices, policy, the pitch, who's sought, offered, who'd
suit, interested, the recruiter's flexibility, a company's address, a
time to reply, permanence later, "contract" said of the job), as
grammars: phrases as data in a file, read by the grammar package as
`internal/wording` reads `openings.txt`, and small grammars for the few
that turn on structure (a line's opening, a phrase near another). The
maintainer asked for it on 2026-12-08: the cue list grows, as the known
headings will, and is better kept as data.

**What's known:** `internal/wording` (a word list, `FoldCase`,
`WholeWords`, `MapOnly`, found at a line's start) and
`internal/grammars` (the facts' grammars, found anywhere); the sieve's
lines over every ad, as now, to hold the conversion to byte for byte
(`cmd/lines -sieve`); its time, 24 s for `sieve.Lines` and 32 s for
`chunk -sieve`. Raise grammar friction only where it blocks or clearly
costs.

**Steps:** a phrases file and a word-list grammar for the cues that are
phrases found anywhere; small grammars for the rest; the gates
(`mentions`) dropped where a grammar makes them needless; the sieve's
lines compared byte for byte, and its time.

**Done when** the cues are grammars, the sieve's lines over every ad
are the same byte for byte, and its time is no worse.

## Roadmap 2026-0079, step 8: the classifier on what the sieve leaves

**From:** jdc-lab's session, 2026-12-08 (jdc-lab df92fa0b6324d94d9c03a2e14148c6853b035cdd, step 7 committed with this task)
**Waiting on:** the cues as grammars, above

**What:** D10: bge-small retrained in six kinds, on the sieve's lines
as training data's source where they're sure, and run on the 6.7% of
lines the sieve leaves, in Python for now. Scored on the 214 test lines
in six kinds, where the sieve with the eight-kind bge-small already
gives 79%.

**Steps:** the training set in six kinds (`cmd/trainset`), retrained;
the sieve's unplaced lines written out (`cmd/lines -sieve`) and placed;
the test lines scored.

**Done when** the retrained classifier's lines are scored, beside the
eight-kind model's 79%.
