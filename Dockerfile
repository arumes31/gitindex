# ---------- build stage ----------
# Runs on the builder's own platform and cross-compiles, so arm64 images are
# never compiled under QEMU emulation.
FROM --platform=$BUILDPLATFORM golang:1.27.5-alpine3.25@sha256:8a75a689dd0c842764e6df05ff6d8a06fd2c2824f3668352f747bef28e6b39fa AS build
WORKDIR /src

# Cache module downloads.
COPY go.mod go.sum ./
RUN go mod download

# Build statically (CGO disabled) so we can use a scratch-like final image.
COPY . .
ARG TARGETOS TARGETARCH
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -ldflags="-s -w" -o /out/gitindex .

# ---------- runtime stage ----------
FROM gcr.io/distroless/static-debian13:nonroot@sha256:8ce6dd87e9823c5b48dcfb2c8604714ccb351ce59607327bcc4957448da279b5
LABEL org.opencontainers.image.source="https://github.com/arumes31/gitindex"
WORKDIR /app
COPY --from=build /out/gitindex /app/gitindex

ENV PORT=6541
EXPOSE 6541
USER nonroot:nonroot

# distroless has no shell or curl, so the binary probes its own /healthz.
HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --retries=3 CMD ["/app/gitindex", "-healthcheck"]

ENTRYPOINT ["/app/gitindex"]
