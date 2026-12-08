# To do

## Roadmap 2026-0040, step 7: the classifier from Go

**From:** jdc-lab's session, 2026-12-08 (jdc-lab c47eceb040cf7194d6970e3343cd9ff55e81a775, the roadmap moved with this task)
**Waiting on:** nothing

**What:** 2026-0036 shipped the export (`python/bin/export_classifier.py`), the tokenizer (`internal/wordpiece`) and the classifier from Go (`internal/classifier`, Python's kinds on the test lines, 5 m 50 s for the run's 55,678 leftover lines): put it in the sieve, on the lines it leaves; then the sieve with it as the default, the chunker's placement retired (2026-0079).

**Also, as the maintainer added on 2026-12-08** (the record's last note):

- The classifier reads the sieve's "Job" lines (a fact, no kind) as well as the uncategorised ones, so no line ships as "job"; their facts still keep them from boilerplate.
- 2026-0079's D17, settled with the maintainer's addition that any mention of visa sponsorship is looked at closer (a need a requirement, an offer the benefits): a sentence that says the candidate must hold the right to work, or that sponsorship isn't offered, is a requirement wherever it is (a rightToWork cue), and a fact is the job's only if its whole sentence is about the job, so the "permanent" of "permanent, unrestricted UK working rights" (ad 225669248) gives no work pattern; "contract" tested the same way ("eligible young people on the contract"). 40 of the moved lines judged before it's kept.

**Done when** `chunk` places every ad by the sieve and the classifier, in Go, the test lines scoring as in Python (82% in six kinds), and the record says what it costs in time.
