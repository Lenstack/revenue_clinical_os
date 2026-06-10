# ── Build Stage ──────────────────────────────────────────────────
FROM golang:1.26.2-alpine AS builder

RUN apk add --no-cache git ca-certificates

WORKDIR /build

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -ldflags="-w -s -X main.Version=$(git describe --tags --always 2>/dev/null || echo 'dev')" \
    -o /build/bin/agent-runner ./cmd/agent-runner

# ── Runtime Stage ────────────────────────────────────────────────
FROM gcr.io/distroless/static-debian12:nonroot

LABEL maintainer="DentalOS Team <dev@dentalos.app>"
LABEL description="DentalOS Agent Runner"
LABEL component="agent-runner"

COPY --from=builder /build/bin/agent-runner /app/agent-runner
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/

ENTRYPOINT ["/app/agent-runner"]
