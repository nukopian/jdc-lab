# 2026-0117. The sieve in a repository of its own

**Status:** unreleased

**Decisions:** D1 settled: the repository is `chunk`. D2 settled: the
training tools go with it. D3 settled: so does `headingrules`. D4
settled: the gazetteer stays in the lab. D5 settled: every built
artefact is copied. D6 settled: no dependency on the lab. D7 settled:
the ads go too, gzipped. D8 settled: large files in Git LFS. D9
settled: the lab keeps its own sieve. D10 settled: the training set is
remade from a copy of the chunker's lines. D11 settled: `chunk` tracks
changes its own way, with a CLAUDE.md of its own. D12 settled: `main`,
with branches and pull requests.

**Origin:** roadmap 2026-0117, from 2026-0061's D1

**Depends on:** 2026-0113

**Started:** 2026-12-16

## Decisions

- [x] **D1.** Where does the sieve go, and under what name? A private
  repository, `chunk`, on 2026-12-16. The roadmap first said a public
  one, as grammar and scalar are; it will be worked on and deployed
  from a private one instead.
- [x] **D2.** Does the classifier's training come with it, or only the
  model? The training comes: `label_lines.py`, `train_classifier.py`,
  `export_classifier.py`, the `jdclab` modules they use and their
  tests, on 2026-12-16. Whoever retrains the classifier later may not
  be the lab, and a model that can't be rebuilt can't be changed.
- [x] **D3.** And the heading rules' tools? `cmd/headingrules`, with
  `internal/judgepage` and `cmd/lines`, which it and the judging use,
  on 2026-12-16, for the same reason.
- [x] **D4.** The gazetteer? It stays in the lab, on 2026-12-16:
  `cmd/osm-gazetteer`, `cmd/place-match` and `internal/gazetteer`
  served the isochrone exercise, and nothing the sieve uses imports
  them. The places the sieve reads are made by `chunk -places`, from
  the ads' own locations.
- [x] **D5.** Which built artefacts go? Every one, on 2026-12-16: the
  classifier's folder with its `SHA256SUMS` and test check, the learned
  headings, the places, the training set, the judged test lines and
  `headingrules`' review files. Nothing the sieve knows should have to
  be relearned on the first day.
- [x] **D6.** May it depend on the lab? No, on 2026-12-16: not on its
  code, its data store or its models. Published open-source modules,
  grammar and scalar among them, are fine. Where a tool the sieve's
  artefacts were made with has been retired from the lab, as the
  training set's generator `cmd/trainset` was in 2026-0111
  (1bf66d46e6c72ce26894c13f3809a8aa097201bc), it's recovered from the
  history and goes too.
- [x] **D7.** Where do its ads come from, to retrain, relearn the
  headings and remake the places? A copy of the run's ads, gzipped
  (93 MB as JSON lines, 25 MB gzipped), as the snapshot the artefacts
  were built from, on 2026-12-16. Rebuilding then needs only a clone.
  A way to load fresh ads can follow when it's wanted.
- [x] **D8.** How are the large files kept? In Git LFS, on 2026-12-16:
  the model's two weights files are about 91 MB each, near GitHub's
  limit of 100 MB, and each retraining would add as much again to
  plain history. A clone still gets everything.
- [x] **D9.** What happens to the lab's own sieve? The lab keeps it as
  it is, on 2026-12-16. A public repository can't import a private
  one, so the two diverge from the fork, and a change crosses only by
  hand.
- [x] **D10.** `cmd/trainset` remakes the training set only from the
  chunker's lines, as `cmd/lines` wrote them before 2026-0111 retired
  the chunker, and they need twelve of the lab's packages as they
  were then. Does the fork bring that chain, or the lines? The lines,
  on 2026-12-16: a copy of them, as the snapshot the training set was
  drawn from, as D7 keeps the ads (206 MB as JSON lines, 31 MB
  gzipped), with `cmd/trainset` alone recovered. An old copy of
  packages the sieve already has in a newer form would be a second
  chunker to keep. A training set drawn from the sieve's own lines
  would be new work, when it's wanted.
- [x] **D11.** How does `chunk` keep track of what changes, and does it
  take the practice whole? Its own way, on 2026-12-16: a CHANGELOG
  for callers and deployers, versioned by the API; the golden sets
  rewritten by any change meant to move answers, with how many ads
  moved in its commit and CHANGELOG line; each changed artefact's
  checksum and stamp in the same commit; `TODO.md`, and change records
  with ids of its own, written "chunk 2026-0001"; no roadmap until
  there's more planned than those hold. Its CLAUDE.md is committed and
  stands alone, as its other maintainers won't have the practice's
  repositories; the practice is imported only from a git-ignored
  CLAUDE.local.md.
- [x] **D12.** Which branches? `main` alone, on 2026-12-16, with work
  on short-lived branches off it into `main` by pull request, rebased
  for a linear history, and releases as signed tags on `main`, chosen
  for those who will maintain it after the lab. `develop` was renamed
  to `main`.

## The plan

**Serves:** deployment.

**What.** Move the sieve, its library and service, into a private
repository of its own, `chunk`, standalone and with everything it
needs: its built artefacts, the ads they were built from, and the tools
to rebuild each of them.

**Why.** The sieve is to be worked on and deployed apart from the lab,
by people who may not use the lab at all. A copy that starts without
its model, or that can be changed only by going back to the lab, would
not stand on its own.

**What's known.**

- The library's API, `pkg/sieve`, has stood since 2026-0113, and
  `sieved` serves it, in an image, since 2026-0114.
- `sieved`'s chunks match chunkd's for the run's first 500 ads. The
  fork has no chunkd; a golden set taken at the fork takes that check's
  place.
- `git filter-repo` keeps the history of the paths that go, so each
  file's past comes with it.
- What goes, by D2 to D7: `pkg/sieve`, `cmd/sieved`, `cmd/chunk`,
  `cmd/lines`, `cmd/headingrules`, `cmd/sieve-figures` and the
  `internal/` packages they import; the Python training tools and their
  tests; the classifier's folder, the learned headings, the places, the
  training set, the judged test lines, `headingrules`' reviews and the
  ads; the image's Dockerfile, the try page, and the documents that
  describe these, rewritten for the new home.
- What stays, by D4: the gazetteer, and every stage and tool the sieve
  doesn't use.

**Steps.**

1. Recover `cmd/trainset` from the history, and check it remakes the
   training set the classifier was trained on.
2. Filter a clone of the lab down to the paths that go, rename the
   module, and push it to `chunk`.
3. Add the artefacts and ads under Git LFS, with a checksum for each,
   and the commands that rebuild each one.
4. Take a golden set from the lab's build at the fork: every ad's chunks
   as the lab's `sieved` gives them, kept in the new repository with a
   test that compares.
5. Write the new repository's README, SETUP and MAINTAINING for its own
   readers, saying how to run it, test it, and rebuild each artefact.
6. Check from a fresh clone, on a machine with neither the lab nor its
   data store.

**Done when** a fresh clone, on a machine with neither the lab nor its
data store:

1. starts `sieved` with its artefacts;
2. gives the golden set's chunks for every ad in it;
3. retrains and re-exports the classifier, and the export passes its
   test check;
4. relearns the headings and remakes the places, each matching the
   copy it came with.

## What happened

**Step 1, 2026-12-16.** `cmd/trainset` remakes the training set byte
for byte. The training set was written at 08:45 on 2026-12-08, by
`trainset` as of 8da4f08cf300dd259c6797e2ca7fbc1ab406a24a, from the
lines `cmd/lines` wrote then. Rerun at that commit, on the same four
samples, unchanged since 2026-12-01, the pipeline and `cmd/lines` give
758,299 lines of 29,240 ads, 101,223 of them flagged; `trainset` over
those lines, the judgements of D2 (`2026-0040-d2.jsonl`) and the four
files of Qwen's labels takes the same 59,591 examples (40,000 from the
rules, 19,305 from the model, 286 judged; 6,274 in val), and its
output has the kept copy's SHA-256, `996968af…0722`.

`cmd/trainset` and its test are unchanged from 8da4f08 to the commit
that retired them, and taken back from that commit's parent onto
`develop` as it stands (c6ef3f7), they build, pass `go test` and
`go vet`, and remake the same file. So the fork recovers them as they
were, by D10, and the chunker's lines go with the artefacts in step 3.

Two inputs D5 didn't name go too: the chunker's lines, by D10, and the
judgements of D2, which `trainset` reads, beside the judged test lines.

**Step 2, 2026-12-16.** `git filter-repo` kept 266 of the lab's
commits, those that touch the paths that go, with each file's history:
`go.mod` and `go.sum`; `cmd/chunk`, `headingrules`, `lines`,
`sieve-figures`, `sieved` and `trainset`; the 22 `internal/` packages
they import, `onnxdemo` among them, as the classifier uses it to load
ONNX Runtime, and with it the Python demo that makes its test's model;
`pkg/sieve`; `label_lines.py`, `train_classifier.py` and
`export_classifier.py` with `jdclab`'s `labels` and `classify` and
their tests; the image's files, CI, `test-all.sh`, DIAGNOSTICS.md and
KINDS.md. The README, SETUP, MAINTAINING and the CHANGELOG were left
out, to be written afresh in step 5, and the lab's tags and `main` with
them. Two commits followed: `cmd/trainset` taken back, as step 1 found
it, and the module renamed to `chunk`'s, with the version stamp's name
for it, and the image `chunk/sieved`. The rewritten history isn't
signed, as filter-repo drops signatures; the two new commits are.

The tree builds, and passes `go vet`, `go test`, gofmt, and the Python
tests and ruff, with the tests that need the model or the ads skipped,
as they have neither until step 3; gitleaks finds nothing in the
history. It's pushed to `chunk`'s `develop`, where CI passes: the tests,
govulncheck, and the image on both architectures.

Left for step 5, with the documents: `.envrc`, `test-all.sh` and
`.gitignore` still set up the lab's Perl and its paths, and
`requirements.txt` is the lab's whole venv, notebooks and all.


**Step 3, 2026-12-16.** The artefacts are in `chunk`, where the code
and its documents already look for them: the classifier's folder, all
eleven files; the learned headings and the places; the training set
and Qwen's labels; the judged test lines, the judgements of D2 and the
headings' review, each with its page; and the ads and the chunker's
lines, gzipped with `gzip -9n`, 25 MB and 31 MB. Eleven files, 288 MB,
are in Git LFS. One `SHA256SUMS` at the root covers the 33 committed
files, and `scripts/unpack.sh` checks them before unpacking the two
snapshots; both unpack to the lab's copies byte for byte.

Rebuilt there, the places and the training set match their copies byte
for byte. The learned headings match, all 177, but for the file's
opening comment, which `headingrules` has reworded since the file was
written; the copy keeps its own, as the version stamp hashes the whole
file and changing it would change every answer's stamp. Retraining
the classifier is left for step 6, from the fresh clone. Qwen's labels
are kept, not remade: a language model's labels don't come out the
same twice, and they took a night to make.

`pairs-check.jsonl`, the classifier's encodings of every pair in a
run, turned out to have been made from a scratch file of the lab's,
the lines the sieve left on 2026-12-08, so that went too, and the test
that reads it passes against it. With the artefacts there, every Go
test runs but the ONNX demo's three, which wait for its model, and the
pairs check, which runs when asked.

CI checks out without LFS, and the pointers it gets fail
`pkg/sieve/onnx`'s checksum before it would skip for want of ONNX
Runtime, as a clone made without LFS showed. CI now fetches the model
and the ads from LFS, cached by their pointers, and passes, the sample
tests over every ad included. gitleaks took the headings' review
page's storage key for an API key; its fingerprint is ignored, saying
why. `chunk`'s `data/README.md` says what each file is and how it's
rebuilt.

**Step 4, 2026-12-16.** `chunk` keeps two golden sets, each the whole
answer of the lab's `sieved` for every ad of the snapshot, 29,240 of
them: the text, chunks, facts and totals. One is by rules alone, with
the learned headings and the places; the other has the classifier too.
They were taken from the lab's `sieved` as built at 3babd9e, whose code
is 80dccde's, 50 ads to a request, and are 29 MB each, gzipped, in Git
LFS. A test there builds the sieve as `sieved` does, without its
cache, sends every ad through the server's handler, and compares each
answer byte for byte: all 29,240 match in both sets, in about five
minutes on an M2. Taking the places away makes 1,333 of them differ,
so the test does catch a change.

CI has no ONNX Runtime, so it checks the rules set alone. Under the
race detector that set passed `go test`'s ten minutes in CI, against
44 s without it locally, so the test skips under `-race` and CI runs
it in a step of its own, where it passes in 77 s.

Two clean-ups came with it: `go.mod` tidied of the gazetteer's
modules, which stayed in the lab by D4, and Perl taken out of
`.envrc`, `test-all.sh`, `.gitignore` and the ONNX demo's comments, as
none of the lab's Perl went. Perl stays in the lab.

**Step 5, 2026-12-16.** `chunk` has documents of its own, for readers
who may never use the lab: a README saying what the sieve is and where
it stands, SETUP from a clone with Git LFS to a running `sieved`,
MAINTAINING with D11's tracking and D12's branches, a CHANGELOG whose
first entry is the move, a template for its change records, and a
CLAUDE.md that stands alone. Its `requirements.txt` went from the
lab's 140 pins to the 50 the training tools need, each at the version
the classifier was trained with; the first install, unconstrained,
took newer versions of the indirect ones, so it was redone with the
lab's pins as constraints. Usage notes that said to run from the lab's
folder, and the learned headings' warning and comments, which pointed
at the data store, now speak of `chunk`'s own; references to the
lab's roadmap ids stay, as true history, and the README says where
their records are. It went in by pull request, as D12 has it, with
`test-all.sh` passing, both golden sets included; nothing in it moves
an answer.

**Step 6, 2026-12-17.** Every Done when holds, from fresh clones on two
machines that had never held the lab or its data store's link: an M2
MacBook Air, in a clone outside the lab's folder with a bare
environment, and an Intel laptop (Core i5-1235U, 12 threads) under
Ubuntu 22.04, set up from nothing by a second Claude Code session.
`chunk`'s new `scripts/fresh-check.sh` runs the checks and times each
by the clock, so the two could be compared; both runs' logs are kept
in `chunk`'s `docs/fresh-checks/`:

| Step | M2 (s) | i5-1235U (s) |
|---|---|---|
| clone, 356 MB | 21 | 45 |
| unpack and check every file | under 1 | 2 |
| `sieved` ready with its artefacts | 1 | 1 |
| both golden sets, 29,240 ads each | 315 | 367 |
| places, headings, training set remade | 3 | 3 |
| every other test | 9 | 17 |
| retrain the classifier | 925 | 5,015 |
| export it, and hold Go to the export | 17 | 25 |

Both golden sets matched for every ad on both machines, so the sieve
gives the same answers on Linux and x86 as on the Mac. The places and
the training set were remade byte for byte, and the headings but for
their opening comment, as step 3 found. On a quiet machine,
`sieve-figures` gave 78.5 ads a second on the M2 and 77.1 on the
laptop, one ad at a time with the classifier: level, though an ad
costs the laptop about 2.5 times the CPU, 129 ms to 51, spread over
more threads.

Retraining is where the two parted. On the M2, with the same seed and
data, it gave the same model: every classified golden answer was
unchanged, and the logits on the judged test lines moved by at most
3e-05. On the laptop's CPU it took 84 minutes and gave a different
one: 4,038 of the golden answers moved (13.8 percent), and 23 of the
300 test lines changed kind, though about as many were judged right,
by a rough score. The laptop's session pointed out that the M2 had
trained on its GPU, through PyTorch's MPS, which `train_classifier.py`
takes where it can, so the two runs differed in device as well as
architecture. Retrained on the M2's CPU, in 47 minutes, the model came
out as the laptop's had: the same 4,038 answers moved, the same 23
lines, the same worst logit difference, 2.54, and the same scores by
epoch. So it's the device: MPS and the CPU differ in their random
numbers and in the order of their sums, and three epochs magnify it.
A retraining meant to change nothing is done on MPS; one on any CPU is
a new model, judged by its scores. A model trained on a CPU would be
one that any machine rebuilds exactly. `chunk`'s data/README.md says
so.

What the checks found was fixed in `chunk`:

- **The classified golden set skipped when the model didn't match its
  manifest,** so a changed model passed unseen. It now fails, and skips
  only without ONNX Runtime.
- **`.envrc` gave gvm's default Go,** not `go.mod`'s, where the two
  differ, as on the laptop, so Go downloaded its own instead.
- **ty failed off Apple silicon,** on imports of mlx, which installs
  only there; and `label_lines.py --mlx` died with a bare import error.
- **Retraining fetched its base model from Hugging Face,** so a clone
  couldn't retrain offline. The base model is now in the repository,
  in Git LFS with its licence, and retraining from it with Hugging Face
  offline gives every golden answer unchanged.
- **SETUP was for macOS alone.** It now has a section for Linux: apt's
  Git LFS and direnv are too old (direnv before 2.26 can't read `.env`,
  so ONNX Runtime went unfound), ONNX Runtime comes from its release,
  and torch's CPU build must come first, or pip fetches several GB of
  CUDA.
- **data/README.md's manifest command** took in a model the tests make,
  which isn't committed; it now lists files through git.

