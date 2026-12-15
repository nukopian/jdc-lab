# 2026-0115. The image and the demo

**Status:** in progress

**Decisions:** D1 settled: CI builds and starts the image on both
architectures, and publishes nothing. D2 settled: a readiness grace in
`sieved`, off by default.

**Origin:** roadmap 2026-0115, split from 2026-0061, whose
[record](2026-0061-the-service-grown-into-a-proof-of-concept.md) keeps
the decisions behind it (D2, D7)

**Depends on:** 2026-0114

**Started:** 2026-12-15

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

Nothing yet.
