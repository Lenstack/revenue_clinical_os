# ── Build Stage ──────────────────────────────────────────────────
FROM golang:1.26.2-alpine AS builder

RUN apk add --no-cache git ca-certificates

WORKDIR /build

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -ldflags="-w -s -X main.Version=$(git describe --tags --always 2>/dev/null || echo 'dev')" \
    -o /build/bin/worker ./cmd/worker

# ── Runtime Stage ────────────────────────────────────────────────
FROM gcr.io/distroless/static-debian12:nonroot

LABEL maintainer="DentalOS Team <dev@dentalos.app>"
LABEL description="DentalOS Event Worker"
LABEL component="worker"

COPY --from=builder /build/bin/worker /app/worker
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/

ENTRYPOINT ["/app/worker"]
