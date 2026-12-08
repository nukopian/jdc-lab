# To do

## Roadmap 2026-0079, step 2: the switch

**From:** jdc-lab's session, 2026-12-08 (jdc-lab 9bcf4fc6dc3eae2892214daade2adf15849726f8)
**Waiting on:** nothing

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
