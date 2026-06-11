FROM golang:1.24-bookworm AS builder

RUN apt-get update && apt-get install -y libpcap0.8 && rm -rf /var/lib/apt/lists/*

WORKDIR /app
COPY go.mod go.sum ./
COPY libs/ ./libs/
RUN go mod download

COPY . .
RUN go build -o /api ./cmd/api

# ── Runtime ──────────────────────────────────────────────────────────────────
FROM debian:bookworm-slim
RUN apt-get update && apt-get install -y libpcap0.8 ca-certificates && rm -rf /var/lib/apt/lists/*

COPY --from=builder /api /api

WORKDIR /app
ENTRYPOINT ["/api"]