FROM golang:1.24-bookworm AS builder

# libpcap para gopacket
RUN apt-get update && apt-get install -y libpcap-dev && rm -rf /var/lib/apt/lists/*

WORKDIR /app
COPY go.mod go.sum ./
COPY libs/ ./libs/
RUN go mod download

COPY . .
RUN go build -o /agent ./cmd/agent

# ── Runtime ──────────────────────────────────────────────────────────────────
FROM debian:bookworm-slim
RUN apt-get update && apt-get install -y libpcap0.8 ca-certificates && rm -rf /var/lib/apt/lists/*

COPY --from=builder /agent /agent
COPY data/ /app/data/

WORKDIR /app
ENTRYPOINT ["/agent"]