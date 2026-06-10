# ── Build Stage ──────────────────────────────────────────────────
FROM golang:1.26.2-alpine AS builder

RUN apk add --no-cache git ca-certificates

WORKDIR /build

# Cache dependencies
COPY go.mod go.sum ./
RUN go mod download

# Copy source
COPY . .

# Build with optimizations
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -ldflags="-w -s -X main.Version=$(git describe --tags --always 2>/dev/null || echo 'dev')" \
    -o /build/bin/api ./cmd/api

# ── Runtime Stage ────────────────────────────────────────────────
FROM gcr.io/distroless/static-debian12:nonroot

LABEL maintainer="DentalOS Team <dev@dentalos.app>"
LABEL description="DentalOS API Gateway"
LABEL component="api"

COPY --from=builder /build/bin/api /app/api
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/

EXPOSE 3000

HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --retries=3 \
    CMD ["/app/api", "-health"] || curl -f http://localhost:3000/health || exit 1

ENTRYPOINT ["/app/api"]
