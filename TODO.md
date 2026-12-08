# To do

## Roadmap 2026-0079, step 6 before 5: who a line is about, then the headings again

**From:** jdc-lab's session, 2026-12-08 (jdc-lab c034494e6d13774b361b3b1c72549b3314d51324, step 5 committed with this task)
**Waiting on:** nothing

**What:** D12's subject step, before the headings step, as D12 settled
(after the facts, before the kinds): a line that's the recruiter's or
the employer's, applying, legal and privacy notices, an agency's notice
of itself, the employer's pitch, is left for the leftover (D8), not
given its heading's kind. And under a summary heading, a list item the
chunker reads as a task by its wording is the role. See step 5 in the
[record](docs/changes/2026-0079-a-sieve-beside-the-chunker.md).

**What's known:** `internal/wording` reads an item's opening;
`chunk.AgencyNotice` and the cues in `internal/chunk` (`outOfBenefits`,
`speaksAsEmployer`, `speaksForAdvertiser`) find the recruiter's and the
employer's text; the 200 judged lines of step 5 are in the data store's
`runs/claude/2026-0079/headings-*`.

**Steps:** a subject step in `internal/sieve` before the headings;
the wording rule for a summary heading's items; the same 200 lines
scored again against the judge; lines counted on every ad.

**Done when** the 200 lines are scored again, the sieve's share right
beside the chunker's, and the record says what moved.
