# config-sidecar with Docker mode, published to ghcr.io/devsecninja/config-sidecar
# by .github/workflows/build.yml.
#
# The binary is not UPX-packed: packing hides the Go build info, so Trivy and
# the SBOM would see no Go modules and the scan gate would pass without
# checking them.

# Runtime base image, declared once for both the runtime FROM and its
# base-image label. Docker Hardened Image static (Alpine 3.23): base layout
# data, CA certificates and time zone data, with no shell or package manager.
# alpine3.23, not 3.24: Trivy 0.77.0 detects no OS in alpine3.24, so the scan
# gate would pass without scanning the base.
ARG RUNTIME_IMAGE=dhi.io/static:20261020-alpine3.23@sha256:c262b6bf548a9adeb9fdc24fc7b845cd52010b8a47d3515abb5dddb4d172184b

FROM docker.io/library/golang:1.26-alpine@sha256:4d2cf55d41880773be5cf6ad35fbdd53d3555d44e476a7892594482eac973bbe AS builder
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd ./cmd
COPY internal ./internal
RUN CGO_ENABLED=0 go build -ldflags "-s -w" -trimpath -o /out/config-sidecar ./cmd/root.go
RUN mkdir /out/config

FROM ${RUNTIME_IMAGE}
ARG RUNTIME_IMAGE
ARG REVISION=unknown
ARG VERSION=dev

LABEL org.opencontainers.image.title="config-sidecar" \
      org.opencontainers.image.description="Gatus endpoint config generator with a Docker mode, on a Docker Hardened static runtime" \
      org.opencontainers.image.source="https://github.com/DevSecNinja/config-sidecar" \
      org.opencontainers.image.revision="${REVISION}" \
      org.opencontainers.image.version="${VERSION}" \
      org.opencontainers.image.licenses="AGPL-3.0-only AND Apache-2.0 AND BSD-3-Clause AND MIT AND MPL-2.0" \
      org.opencontainers.image.base.name="${RUNTIME_IMAGE}"

COPY --from=builder /out/config-sidecar /config-sidecar
# An empty /config owned by the runtime user. Docker copies a mountpoint's
# ownership from the image into a new, empty named volume, so a volume mounted
# here is writable without a root init container or chown.
COPY --from=builder --chown=65532:65532 /out/config /config

USER 65532:65532

# Docker mode only: healthy while the sidecar watches Docker events and its
# last output write succeeded (see the README).
HEALTHCHECK --interval=30s --timeout=5s --start-period=30s --retries=3 \
    CMD ["/config-sidecar", "healthcheck"]

ENTRYPOINT ["/config-sidecar"]
