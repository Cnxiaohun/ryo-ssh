# syntax=docker/dockerfile:1

FROM --platform=$BUILDPLATFORM golang:1.26-alpine AS builder

ARG TARGETOS=linux
ARG TARGETARCH=amd64
ARG TARGETVARIANT=""
ARG VERSION=1.0.19

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY cmd ./cmd
COPY internal ./internal

RUN set -eu; \
    GOARM_VAL=""; \
    if [ "$TARGETARCH" = "arm" ] && [ -n "$TARGETVARIANT" ]; then \
      GOARM_VAL="${TARGETVARIANT#v}"; \
    fi; \
    CGO_ENABLED=0 GOOS="$TARGETOS" GOARCH="$TARGETARCH" GOARM="$GOARM_VAL" \
      go build -trimpath -ldflags="-s -w -X main.appVersion=${VERSION}" -o /out/ryo-ssh ./cmd/ryo-ssh

FROM alpine:3.21

RUN apk add --no-cache ca-certificates tzdata && mkdir -p /data

COPY --from=builder /out/ryo-ssh /usr/local/bin/ryo-ssh

ENV TZ=Asia/Shanghai
VOLUME ["/data"]
EXPOSE 8822

HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
  CMD ["/usr/local/bin/ryo-ssh", "--healthcheck", "http://127.0.0.1:8822/healthz"]

ENTRYPOINT ["/usr/local/bin/ryo-ssh"]
CMD ["--listen", "0.0.0.0:8822", "--data", "/data", "--allow-local-dev"]
