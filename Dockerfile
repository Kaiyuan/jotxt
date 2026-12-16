# Portable multi-stage build for Synology Container Manager and standard Docker.
# No BuildKit-only frontend or cross-platform syntax is required.

FROM golang:1.27.5-alpine AS build

# Use a China-accessible proxy by default; override with:
#   docker compose build --build-arg GOPROXY=https://proxy.golang.org,direct
ARG GOPROXY=https://goproxy.cn,direct
ARG VERSION=0.0.5
ENV GOTOOLCHAIN=local \
    CGO_ENABLED=0 \
    GOPROXY=${GOPROXY}

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN go build -trimpath \
    -ldflags="-s -w -X jotxt/internal/version.Version=${VERSION}" \
    -o /out/jotxt .

FROM alpine:3.20

ARG VERSION=0.0.5
LABEL org.opencontainers.image.title="JOTXT" \
    org.opencontainers.image.description="Self-hosted multi-user notes workspace" \
    org.opencontainers.image.version="${VERSION}" \
    org.opencontainers.image.source="https://github.com/Kaiyuan/jotxt" \
    org.opencontainers.image.licenses="GPL-3.0-or-later"

RUN apk add --no-cache ca-certificates tzdata \
    && addgroup -S -g 10001 jotxt \
    && adduser -S -D -H -u 10001 -G jotxt -h /data jotxt \
    && mkdir -p /data \
    && chown -R jotxt:jotxt /data

COPY --from=build /out/jotxt /usr/local/bin/jotxt

ENV JOTXT_ADDR=:58680 \
    JOTXT_DATA_DIR=/data \
    JOTXT_DB=/data/jotxt.db \
    JOTXT_NONINTERACTIVE=1

VOLUME ["/data"]
EXPOSE 58680

USER jotxt
WORKDIR /data

HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --retries=3 \
    CMD wget -qO- http://127.0.0.1:58680/api/health >/dev/null 2>&1 || exit 1

ENTRYPOINT ["/usr/local/bin/jotxt"]
