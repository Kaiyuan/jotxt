# syntax=docker/dockerfile:1

# Build on the native builder platform and cross-compile to the target platform.
# BuildKit supplies TARGETOS/TARGETARCH for `docker buildx build --platform ...`.
FROM --platform=$BUILDPLATFORM golang:1.24-alpine AS build

ARG TARGETOS=linux
ARG TARGETARCH

ENV GOTOOLCHAIN=local

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOTOOLCHAIN=local GOOS=${TARGETOS} GOARCH=${TARGETARCH:-$(go env GOARCH)} \
    go build -trimpath -ldflags="-s -w" -o /out/jotxt .

FROM alpine:3.20

RUN apk add --no-cache ca-certificates tzdata \
    && addgroup -S -g 10001 jotxt \
    && adduser -S -D -H -u 10001 -G jotxt -h /data jotxt \
    && mkdir -p /data \
    && chown -R jotxt:jotxt /data

COPY --from=build /out/jotxt /usr/local/bin/jotxt

ENV JOTXT_ADDR=:58680 \
    JOTXT_DATA_DIR=/data \
    JOTXT_DB=/data/jotxt.db

VOLUME ["/data"]
EXPOSE 58680

USER jotxt
WORKDIR /data

HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --retries=3 \
    CMD wget -qO- http://127.0.0.1:58680/api/health >/dev/null 2>&1 || exit 1

ENTRYPOINT ["/usr/local/bin/jotxt"]
