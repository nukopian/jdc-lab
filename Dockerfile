# sieved, the sieve as a service, in one image for amd64 and arm64
# (roadmap 2026-0115). ONNX Runtime is built in; the classifier, the
# learned headings and the places are mounted read-only, and each is
# optional: with none, it places lines by rules alone. compose.yaml
# runs the demo; docs/SETUP.md says how.
#
# ONNX Runtime needs cgo, so each architecture is built on its own
# machine (or under emulation), not cross-compiled.

ARG GO_VERSION=1.26.12

FROM golang:${GO_VERSION}-trixie AS build
WORKDIR /src
# Against the versions go.mod names, not a working copy beside it.
ENV GOWORK=off CGO_ENABLED=1 GOTOOLCHAIN=local
COPY go.mod go.sum ./
RUN go mod download
COPY cmd/sieved cmd/sieved
COPY internal internal
COPY pkg pkg
RUN go build -trimpath -ldflags='-s -w' -o /out/sieved ./cmd/sieved

# ONNX Runtime's release for the image's architecture, checked against
# its SHA-256 as GitHub gives it. A new version changes these with the
# Homebrew formula and the venv's package (docs/MAINTAINING.md).
FROM golang:${GO_VERSION}-trixie AS ort
ARG TARGETARCH
ARG ORT_VERSION=1.31.0
ARG ORT_SHA256_amd64=cc5c72baf5ae5c8238a6841f0897227be2d02826b9cf98eaf02fdefaeeb03a57
ARG ORT_SHA256_arm64=c5b8b3cca31f3d643a3b313b8f42e2d0f16a4fcefd02cda343d97bd5306afaab
RUN set -eu; \
    case "$TARGETARCH" in \
      amd64) arch=x64 sum="$ORT_SHA256_amd64" ;; \
      arm64) arch=aarch64 sum="$ORT_SHA256_arm64" ;; \
      *) echo "no ONNX Runtime for $TARGETARCH" >&2; exit 1 ;; \
    esac; \
    curl -fsSL -o /tmp/ort.tgz "https://github.com/microsoft/onnxruntime/releases/download/v$ORT_VERSION/onnxruntime-linux-$arch-$ORT_VERSION.tgz"; \
    echo "$sum  /tmp/ort.tgz" | sha256sum -c -; \
    mkdir -p /opt/onnxruntime; \
    tar -xzf /tmp/ort.tgz -C /opt/onnxruntime --strip-components=1 --no-same-owner --wildcards \
      '*/lib/libonnxruntime.so*' '*/LICENSE' '*/ThirdPartyNotices.txt'

FROM debian:trixie-slim
COPY --from=ort /opt/onnxruntime /opt/onnxruntime
COPY --from=build /out/sieved /usr/local/bin/sieved

# Mounted read-only by compose.yaml, or by whoever deploys it:
#   /models/NAME         the classifier's folder, with its SHA256SUMS
#   /data/headings.txt   the learned headings
#   /data/places.txt     the places, a name a line
ENV ONNXRUNTIME_LIB=/opt/onnxruntime/lib/libonnxruntime.so \
    SIEVE_LISTEN=0.0.0.0:8080
USER 65532:65532
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/sieved"]
