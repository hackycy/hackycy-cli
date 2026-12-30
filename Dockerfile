FROM debian:bookworm-slim

ARG TARGETARCH

COPY docker-assets/ycy-linux-x64 /tmp/ycy-linux-x64
COPY docker-assets/ycy-linux-arm64 /tmp/ycy-linux-arm64

RUN set -eux; \
    install -d /usr/local/bin; \
    case "$TARGETARCH" in \
      amd64) cp /tmp/ycy-linux-x64 /usr/local/bin/ycy ;; \
      arm64) cp /tmp/ycy-linux-arm64 /usr/local/bin/ycy ;; \
      *) echo "unsupported TARGETARCH: $TARGETARCH" >&2; exit 1 ;; \
    esac; \
    chmod 0755 /usr/local/bin/ycy; \
    rm -f /tmp/ycy-linux-*

ENTRYPOINT ["ycy"]
