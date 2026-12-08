# To do

## Roadmap 2026-0079: the client's half of who a line is about

**From:** jdc-lab's session, 2026-12-08 (jdc-lab 3f5fc56d0ef4de8bcc0657e6fadeb5dfdf41e736, the recruiter's half committed with this task)
**Waiting on:** nothing

**What:** D12's other half: the employer's account of itself, its pitch
("We're proud to have been recognised as Employer of the Year", "We
have a history going back as far as 1830"), under a benefits or
requirements heading as often as the company's, is the client's, not
the job's; its setting, what it is and whom it serves, stays the
summary (KINDS.md, 2026-0053). And the recruiter's cues' over-claims
("Committed to safeguarding and inclusive education" among the
requirements, "Applications are welcome from…"), narrowed. See step 6
in the [record](docs/changes/2026-0079-a-sieve-beside-the-chunker.md).

**What's known:** `internal/chunk`'s `employerPitch` and
`speaksAsEmployer`, and 2026-0050's and 2026-0053's rules for the
employer's own account of the role and its setting; the 400 judged
lines of steps 5 and 6, in the data store's `runs/claude/2026-0079/`.

**Steps:** the client's half in `internal/sieve/subject.go`; a fresh
200 where the sieve and the chunker differ, judged blind; lines counted
on every ad.

**Done when** the fresh 200 are scored, and the record says what moved.
