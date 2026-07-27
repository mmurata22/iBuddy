# ---- build ----
FROM golang:1.25-alpine AS builder

WORKDIR /src

# Cache module downloads in their own layer, separate from source changes.
COPY go.mod go.sum ./
RUN go mod download

COPY . .

# CGO disabled + static binary: no libc dependency in the runtime image.
# -trimpath/-ldflags strip local build-machine paths and debug symbols.
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/api ./cmd/api

# ---- runtime ----
FROM alpine:3.20

# ca-certificates is required: the app makes outbound TLS connections to
# TiDB Serverless (tls=true) and Upstash Redis (rediss://), both of which
# need a trusted root store to verify.
RUN apk add --no-cache ca-certificates && \
    addgroup -S app && adduser -S app -G app

COPY --from=builder /out/api /usr/local/bin/api

USER app

# Informational only - the app actually binds to $PORT at runtime (Render
# assigns its own value here), not a value baked into the image.
EXPOSE 8080

HEALTHCHECK --interval=30s --timeout=3s --start-period=5s \
  CMD wget -qO- "http://localhost:${PORT:-8080}/healthz" || exit 1

ENTRYPOINT ["/usr/local/bin/api"]
