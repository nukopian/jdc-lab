# To do

## Roadmap 2026-0079, step 1: six kinds

**From:** jdc-lab's session, 2026-12-08 (jdc-lab 9bcf4fc6dc3eae2892214daade2adf15849726f8)
**Waiting on:** nothing

**What:** the sieve places lines in six kinds: the role takes in the
responsibilities, and the requirements the desirable, filled out in
the order their lines come (D1 of the
[record](docs/changes/2026-0079-a-sieve-beside-the-chunker.md)).

**Steps:** say so in `docs/KINDS.md`, beside the eight, which the
chunker keeps until 2026-0080 splits the pairs again; give the scoring
of 2026-0040's judged sets a mapping to six kinds, in code the lab
keeps (the scratch `score.py` in the data store's runs has a `MERGE=1`
switch that does it), not by judging again.

**Done when** the 214 test lines score in six kinds from the lab's own
code as measured in the record: rules 59%, word-count 62%, bge-small
74%, Qwen3.5 4B 79%.

## Roadmap 2026-0079, step 2: the switch

**From:** jdc-lab's session, 2026-12-08 (jdc-lab 9bcf4fc6dc3eae2892214daade2adf15849726f8)
**Waiting on:** step 1

**What:** a switch on `chunk`, `chunkd` and the pipeline that places an
ad's lines by the sieve instead of the chunker, sharing every stage
before placement: blocks, headings, facts and places (D2).

**Steps:** find where `internal/chunk` places lines once the shared
stages are done; give the sieve a package of its own taking that
output; a first sieve that places every line uncategorised, so the
switch, the run and `pipeline compare` work end to end before any
step is written; tests beside it.

**Done when** `chunk -sieve` runs on every ad, every line
uncategorised, the default unchanged byte for byte, and
`scripts/test-all.sh` passes.
