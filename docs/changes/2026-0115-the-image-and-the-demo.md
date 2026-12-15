# 2026-0115. The image and the demo

**Status:** shipped, unreleased

**Decisions:** D1 settled: CI builds and starts the image on both
architectures, and publishes nothing. D2 settled: a readiness grace in
`sieved`, off by default.

**Origin:** roadmap 2026-0115, split from 2026-0061, whose
[record](2026-0061-the-service-grown-into-a-proof-of-concept.md) keeps
the decisions behind it (D2, D7)

**Depends on:** 2026-0114

**Started:** 2026-12-15

**Finished:** 2026-12-15

## Decisions

2026-0061's D2 and D7 settled the image itself: one, for amd64 and
arm64, slim Debian with ONNX Runtime, a non-root user, the classifier
switched on when its model is mounted read-only, and a compose file for
the demo. Two questions were left, settled at the start as recommended.

- [x] **D1.** What does CI do with the image? The options: build it and
  start it on each architecture, or that and publish a multi-arch image
  to a registry at each release. **Settled on 2026-12-15, at the
  maintainer's word: build and start it, and publish nothing.** Why:
  2026-0061's D6 leaves deployment to whoever deploys it, and a
  published image is a thing to keep right, with settings on GitHub,
  before anyone has asked for one.
- [x] **D2.** Does `sieved` keep serving for a while after a signal,
  answering `/v1/ready` with 503, so a load balancer stops sending it
  requests before it drains? Today the listener closes at the signal.
  **Settled on 2026-12-15, at the maintainer's word: yes, as `-grace`
  (`SIEVE_GRACE`), off by default,** so a laptop stops at once. Why: it's
  cheap now and the kind of opening for production D6 asks for; the
  alternative, a sleep before the stop in the orchestrator, works too,
  but each deployment has to know to add it.

## The plan

1. **The grace.** `-grace D` in `cmd/sieved`: on a signal, mark it not
   ready, keep serving for D, then drain as now. Logged with its code;
   tested beside `TestStopsCleanly`.
2. **The image.** A `Dockerfile` at the root, in two stages. The first
   builds `sieved` with cgo on the Go `go.mod` names, `GOWORK=off`, so
   against the published grammar and scalar. The second is Debian's
   slim image with ONNX Runtime 1.31.0 from its release, the archive
   for the build's architecture checked against its SHA-256, and
   `ONNXRUNTIME_LIB` pointing at it; it runs as a non-root user,
   listening on `0.0.0.0:8080`. A `.dockerignore` keeps `data/`,
   `models/` and the rest out of the build.
3. **The demo.** A `compose.yaml` that builds the image and mounts the
   classifier, the learned headings and the places read-only, from
   paths that default to the lab's own and can be changed, publishing
   the port on `127.0.0.1` with the page to try it on. One command
   starts it: `docker compose up`.
4. **CI.** A job on `ubuntu-24.04` and `ubuntu-24.04-arm` builds the
   image, starts it by rules alone, and checks that it says it's ready
   and parses an ad.
5. **Documents.** SETUP.md says how to run the demo, MAINTAINING.md
   that a new ONNX Runtime changes the Dockerfile's version and
   checksums too, PIPELINE.md's `sieved` section has the image and the
   grace, and the README and the CHANGELOG say so.

**Done when** a fresh clone, with the models, headings and places
supplied, starts the demo with one command on arm64 and amd64, as
SETUP.md says.

## What happened

**The grace.** Done as planned, but it needed one change in the
handler: `SetReady(false, …)` refused `/v1/parse` as well as
`/v1/ready`, so a stopping server would have turned away the very work
the grace is for. `Server.Stopping` now marks it stopping, so that
`/v1/ready` answers 503 while `/v1/parse` still takes work, and `sieved`
calls it at the signal; `SetReady(false, …)` still refuses both. The
test for `-grace` failed on that before the fix. A second signal now
stops `sieved` at once, as the first restores the default.

**The image.** Debian 13's slim image, about 48 MB to download and
150 MB unpacked, against D7's guess of about 100 MB with the model
mounted. ONNX Runtime is fetched in a stage of its own, with curl, and
checked with `sha256sum`, so the final image holds only its library and
licences. Two things were tried and reverted: an `ADD` of both
architectures' archives, which left 21 MB of them in the image's
layers; and `ADD --checksum`, which BuildKit refused with a digest
mismatch on an archive whose SHA-256 matched. A first build on arm64
took about four and a half minutes, most of it compiling.

**The demo.** `docker compose up` starts it with the classifier, the
learned headings and the places mounted read-only, the root file
system read-only, and every capability dropped. In the image, under
Colima on arm64, its chunks and totals matched chunkd's over the same
500 random ads as 2026-0114's check, every one, in about 11 s: about 45
ads a second, against 100 for `sieved` run natively, as Colima's
machine has six of the eight cores and runs in a VM. The models'
folder is mounted whole, not the classifier's alone: the version stamp
names the classifier by its folder, and mounted under another name, it
said `classifier classifier sha256:…`, where `sieved` run here says
`classifier-minilm-l6-six`.

**amd64.** Built here under emulation, in about six and a half
minutes, and run with the same artefacts, its chunks and totals matched
chunkd's over the same 500 ads, every one, in about 107 s, ten times
slower than arm64. At the default deadline of 2 s, every batch of 50
ran out of time, so it ran with a deadline of 120 s. Under emulation
the image also needs a writable `/tmp`, for Rosetta's own files, which
`compose.yaml` gives it and a bare `docker run --read-only` doesn't.

**CI.** A job on `ubuntu-24.04` and `ubuntu-24.04-arm` builds the
image, checks that ONNX Runtime's library finds everything it links
to, and starts the image by rules alone, read-only, with no
capabilities: ready, an ad parsed, and a clean stop on SIGTERM. The
same steps passed here on arm64 first. Rules alone don't load ONNX
Runtime, so the `ldd` check stands in for it: CI has no model.

**Fresh clone.** A clone of this commit, given the models' folder, the
learned headings and the places by `SIEVE_MODELS_DIR`,
`SIEVE_LEARNED_FILE` and `SIEVE_PLACES_FILE`, built the image and
started the demo with `docker compose up`, as SETUP.md says.

**Outcome against Done when:** met, with amd64 checked under emulation
on this machine rather than on an amd64 one, and CI's amd64 runner
building and starting it by rules alone.
