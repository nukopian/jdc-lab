# 2026-0117. The sieve in a repository of its own

**Status:** in progress

**Decisions:** D1 settled: the repository is `chunk`. D2 settled: the
training tools go with it. D3 settled: so does `headingrules`. D4
settled: the gazetteer stays in the lab. D5 settled: every built
artefact is copied. D6 settled: no dependency on the lab. D7 settled:
the ads go too, gzipped. D8 settled: large files in Git LFS. D9
settled: the lab keeps its own sieve. D10 settled: the training set
is remade from a copy of the chunker's lines.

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
