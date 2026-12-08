# To do

## Roadmap 2026-0079, step 5: lines under a known heading

**From:** jdc-lab's session, 2026-12-08 (jdc-lab ce195d35888db79f61002594297550f1830ea0c4, step 4 committed with this task)
**Waiting on:** nothing

**What:** the sieve's third step (D3 of the
[record](docs/changes/2026-0079-a-sieve-beside-the-chunker.md)): a line
under a heading of a known kind takes that kind, in six (D1): the
responsibilities the role's, the desirable the requirements'. That
includes the job's lines the facts step left without a kind (`job`),
and lines the chunker would call boilerplate for being repeated
across ads (D5: repetition never decides a kind). Headings of the
employer's, applying and legal kinds (company, apply, legal) are left
for the subject step (D12) and the leftover (D8).

**What's known:** `sections.Section.Kind` is the kind its heading gave,
before any guess; the record's Measured first found 27,889 boilerplate
lines under a heading of a job kind.

**Steps:** a step in `internal/sieve` after the header; counted on
every ad with `cmd/lines -sieve`, by kind; 40 lines of each kind
judged, as before; and the 214 test lines scored in six kinds with
`cmd/testscore`, now that the sieve gives kinds to compare.

**Done when** each kind's lines are counted, a sample judged, and the
record says what the step took.
