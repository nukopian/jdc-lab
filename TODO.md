# To do

## Roadmap 2026-0079, step 3: facts mark the job's lines

**From:** jdc-lab's session, 2026-12-08 (jdc-lab 8f6993e6f7fcb133c6e3846f292b47f48762be46, step 2 committed with this task)
**Waiting on:** nothing

**What:** the sieve's first step: a line holding a fact of the job is
the job's, by D4's rule in the
[record](docs/changes/2026-0079-a-sieve-beside-the-chunker.md): pay,
hours, schedules and postcodes mark it, but for referral rewards
(2026-0063's cues); a work pattern does when its sentence names one
pattern and isn't the recruiter's about itself, a range of patterns
being the recruiter's; and near an ad's top, in its first three tenths
or before its first heading, a work pattern is the job's unless the
sentence is plainly the recruiter's.

**Steps:** read `internal/facts` and `internal/chunk`'s
`boilerplate_facts.go`, which already reads boilerplate's facts with
2026-0063's cues; give the sieve a step that takes such lines out of
the uncategorised, kind details for a line that's only facts, and
marked as the job's for the later steps otherwise; count them on every
ad; judge a sample of each rule's lines.

**Done when** the step's lines are counted by rule on every ad, a
sample of each judged, and the record says what each rule took.
