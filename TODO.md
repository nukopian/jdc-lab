# To do

## Roadmap 2026-0036: settle the tokenizer's decisions

**From:** jdc-lab's session, 2026-12-08 (jdc-lab c47eceb040cf7194d6970e3343cd9ff55e81a775, the roadmap moved with this task)
**Waiting on:** the maintainer, D1 to D4 in the [record](docs/changes/2026-0036-the-models-tokenizer-in-go.md)

**What:** settle D1 to D4, then write the plan in the record and start: bge-small's tokenizer in Go, held to Python's token for token, for 2026-0040's step 7.

## Roadmap 2026-0040, step 7: the classifier from Go

**From:** jdc-lab's session, 2026-12-08 (jdc-lab c47eceb040cf7194d6970e3343cd9ff55e81a775, the roadmap moved with this task)
**Waiting on:** 2026-0036's tokenizer

**What:** export bge-small in six kinds (`models/classifier-bge-small-six`) to ONNX (step 6's part left), run it from Go with ONNX Runtime on the lines the sieve leaves, its kinds the same as Python's on the test lines; then the sieve with it as the default, the chunker's placement retired (2026-0079).

**Also, as the maintainer added on 2026-12-08** (the record's last note):

- The classifier reads the sieve's "Job" lines (a fact, no kind) as well as the uncategorised ones, so no line ships as "job"; their facts still keep them from boilerplate.
- 2026-0079's D17, once settled: a sentence that says the candidate must hold the right to work, or that sponsorship isn't offered, is a requirement wherever it is (a rightToWork cue), and a fact is the job's only if its whole sentence is about the job, so the "permanent" of "permanent, unrestricted UK working rights" (ad 225669248) gives no work pattern; "contract" tested the same way ("eligible young people on the contract"). 40 of the moved lines judged before it's kept.

**Done when** `chunk` places every ad by the sieve and the classifier, in Go, the test lines scoring as in Python (82% in six kinds), and the record says what it costs in time.
