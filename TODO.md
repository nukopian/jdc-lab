# To do

## Roadmap 2026-0079, step 8: the classifier on what the sieve leaves

**From:** jdc-lab's session, 2026-12-08 (jdc-lab df92fa0b6324d94d9c03a2e14148c6853b035cdd, step 7 committed with this task)
**Waiting on:** nothing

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
